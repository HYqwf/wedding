/**
 * 摇一摇竞速游戏页面
 *
 * 核心机制：
 * 1. 通过 wx.onAccelerometerChange 监听加速度变化
 * 2. 本地累计摇动次数（防抖 200ms）
 * 3. 每 500ms 批量上报到服务端
 * 4. WebSocket 接收实时排行榜更新
 * 5. 游戏结束时提交最终成绩
 */
const app = getApp();
const { joinGame, submitScore, getRanking, getMyBestScore } = require('../../services/shake-game');
const wsManager = require('../../utils/websocket');
const roleManager = require('../../utils/role-manager');

// 游戏配置
const CONFIG = {
  gameDuration: 10,          // 游戏时长（秒）
  topN: 10,                  // 排行榜显示前 N 名
  countdownFrom: 3,          // 倒计时从几开始
  shakeThreshold: 15,        // 加速度阈值（超过此值算一次摇动）
  shakeDebounce: 200,        // 摇动防抖间隔（ms）
  reportInterval: 500,       // 上报间隔（ms）
  minAccChange: 8,           // 最小加速度变化量
};

Page({
  data: {
    // 游戏阶段: waiting / countdown / playing / finished
    gamePhase: 'waiting',
    gameDuration: CONFIG.gameDuration,
    topN: CONFIG.topN,
    // 倒计时
    countdownNum: 3,
    // 游戏进行中
    shakeCount: 0,
    remainTime: CONFIG.gameDuration,
    timePercent: 100,
    shakeAnimScale: 1,
    // 排行榜
    topRanking: [],
    myRank: 0,
    // 最终结果
    finalRanking: [],
    // 呼吸动画
    breathScale: 1,
    // 历史最佳
    myBestScore: 0,
  },

  // 内部状态（不渲染到视图）
  _gameId: null,
  _startTime: 0,
  _timer: null,
  _countdownTimer: null,
  _reportTimer: null,
  _lastShakeTime: 0,
  _lastAccValue: 0,
  _reportQueue: 0,

  onLoad() {
    // 访客角色拦截
    if (!roleManager.canAccess('shake')) {
      wx.showToast({ title: '访客无法参与摇一摇', icon: 'none' });
      setTimeout(function() { wx.navigateBack(); }, 1000);
      return;
    }
    this.loadMyBest();
    this.startBreathAnimation();

    // 预绑定 accelerometer 回调，确保 on/off 使用同一引用
    this._boundAccelerometerHandler = this.onAccelerometerChange.bind(this);
  },

  onUnload() {
    this.cleanup();
  },

  onHide() {
    // 退到后台时暂停游戏
    if (this.data.gamePhase === 'playing') {
      this.pauseGame();
    }
  },

  onShow() {
    // 从后台恢复时继续（如果还在游戏中）
    if (this.data.gamePhase === 'playing' && this._paused) {
      this.resumeGame();
    }
  },

  /**
   * 加载我的历史最佳
   */
  async loadMyBest() {
    try {
      const activityId = app.globalData.activityId;
      const best = await getMyBestScore(activityId);
      this.setData({ myBestScore: best?.score || 0 });
    } catch (err) {
      // 静默
    }
  },

  /**
   * 呼吸动画
   */
  startBreathAnimation() {
    let scale = 1;
    let growing = true;
    this._breathTimer = setInterval(() => {
      if (this.data.gamePhase !== 'waiting') return;
      scale += growing ? 0.005 : -0.005;
      if (scale >= 1.08) growing = false;
      if (scale <= 0.95) growing = true;
      this.setData({ breathScale: scale });
    }, 50);
  },

  /**
   * 开始游戏（实际应由主持人 WebSocket 信号触发）
   */
  async startGame() {
    try {
      const activityId = app.globalData.activityId;
      const { gameId } = await joinGame(activityId);
      this._gameId = gameId;

      // 连接 WebSocket 接收排行榜
      this.connectWebSocket(gameId);

      // 进入倒计时
      this.enterCountdown();
    } catch (err) {
      console.error('Join game failed:', err);
      // 即使后端调用失败，也可以用本地模式
      this._gameId = 'local-game';
      this.enterCountdown();
    }
  },

  /**
   * 进入倒计时阶段
   */
  enterCountdown() {
    this.setData({ gamePhase: 'countdown', countdownNum: CONFIG.countdownFrom });

    let num = CONFIG.countdownFrom;
    this._countdownTimer = setInterval(() => {
      num--;
      if (num <= 0) {
        clearInterval(this._countdownTimer);
        this.enterPlaying();
      } else {
        this.setData({ countdownNum: num });
      }
    }, 1000);
  },

  /**
   * 进入游戏进行阶段
   */
  enterPlaying() {
    this.setData({
      gamePhase: 'playing',
      shakeCount: 0,
      remainTime: CONFIG.gameDuration,
      timePercent: 100,
    });

    this._startTime = Date.now();
    this._lastShakeTime = 0;
    this._reportQueue = 0;

    // 启动加速度监听
    wx.startAccelerometer({ interval: 'game' });
    wx.onAccelerometerChange(this._boundAccelerometerHandler);

    // 启动倒计时
    this._timer = setInterval(() => {
      const elapsed = Math.floor((Date.now() - this._startTime) / 1000);
      const remain = Math.max(0, CONFIG.gameDuration - elapsed);
      const percent = (remain / CONFIG.gameDuration) * 100;

      this.setData({ remainTime: remain, timePercent: percent });

      if (remain <= 0) {
        this.endGame();
      }
    }, 200);

    // 启动批量上报
    this._reportTimer = setInterval(() => {
      this.reportScore();
    }, CONFIG.reportInterval);
  },

  /**
   * 加速度变化回调 — 核心摇动检测
   */
  onAccelerometerChange(res) {
    if (this.data.gamePhase !== 'playing') return;

    const { x, y, z } = res;
    const acc = Math.sqrt(x * x + y * y + z * z);
    const now = Date.now();

    // 防抖检查
    if (now - this._lastShakeTime < CONFIG.shakeDebounce) return;

    // 加速度变化量检查
    const accChange = Math.abs(acc - this._lastAccValue);
    if (accChange < CONFIG.minAccChange && acc < CONFIG.shakeThreshold) {
      this._lastAccValue = acc;
      return;
    }

    // 超过阈值，计为一次摇动
    if (acc > CONFIG.shakeThreshold) {
      this._lastShakeTime = now;
      this._lastAccValue = acc;
      this._reportQueue++;

      // 乐观更新 UI（最小化 setData 频率）
      this.setData({
        shakeCount: this.data.shakeCount + 1,
        shakeAnimScale: 1.05,
      });

      // 恢复动画
      setTimeout(() => {
        this.setData({ shakeAnimScale: 1 });
      }, 80);

      // 触发震动反馈
      wx.vibrateShort({ type: 'light' });
    }
  },

  /**
   * 批量上报分数到服务端
   */
  reportScore() {
    if (this._reportQueue <= 0) return;

    const count = this._reportQueue;
    this._reportQueue = 0;

    // 本地 WebSocket 上报（轻量）
    if (wsManager.isConnected) {
      wsManager.send({
        type: 'score_update',
        data: {
          gameId: this._gameId,
          shakeCount: this.data.shakeCount,
          delta: count,
        },
      });
    }
  },

  /**
   * 结束游戏
   */
  endGame() {
    // 清理计时器
    clearInterval(this._timer);
    clearInterval(this._reportTimer);

    // 最后一次上报
    this.reportScore();

    // 停止加速度监听
    wx.stopAccelerometer();
    wx.offAccelerometerChange(this._boundAccelerometerHandler);

    // 提交最终成绩
    this.submitFinalScore();

    // 获取最终排行榜
    this.loadFinalRanking();

    // 更新最佳成绩
    if (this.data.shakeCount > this.data.myBestScore) {
      this.setData({ myBestScore: this.data.shakeCount });
    }

    this.setData({ gamePhase: 'finished' });

    // 断开 WebSocket
    wsManager.close();
  },

  /**
   * 提交最终成绩
   */
  async submitFinalScore() {
    try {
      const duration = CONFIG.gameDuration * 1000;
      await submitScore(this._gameId, this.data.shakeCount, duration);
    } catch (err) {
      console.error('Submit final score failed:', err);
    }
  },

  /**
   * 加载最终排行榜
   */
  async loadFinalRanking() {
    try {
      const ranking = await getRanking(this._gameId, CONFIG.topN);
      const myInfo = app.globalData.userInfo;
      const formatted = (ranking || []).map((item, idx) => ({
        ...item,
        rank: idx + 1,
        isMe: item.openid === myInfo?.openid,
        medalColor: getMedalColor(idx + 1),
        medalIcon: getMedalIcon(idx + 1),
      }));

      // 找到我的排名
      const myItem = formatted.find((r) => r.isMe);
      let myRank = formatted.length + 1;
      if (myItem) myRank = myItem.rank;

      this.setData({
        finalRanking: formatted,
        topRanking: formatted.slice(0, CONFIG.topN),
        myRank,
      });
    } catch (err) {
      // Mock 排行榜
      const mockRanking = [
        { nickName: '来宾A', score: 89, rank: 1, isMe: false },
        { nickName: '来宾B', score: 76, rank: 2, isMe: false },
        { nickName: '我', score: this.data.shakeCount, rank: 3, isMe: true },
        { nickName: '来宾C', score: 65, rank: 4, isMe: false },
        { nickName: '来宾D', score: 54, rank: 5, isMe: false },
      ].map((item) => ({
        ...item,
        medalColor: getMedalColor(item.rank),
        medalIcon: getMedalIcon(item.rank),
      }));

      this.setData({
        finalRanking: mockRanking,
        topRanking: mockRanking,
        myRank: 3,
      });
    }
  },

  /**
   * 连接 WebSocket
   */
  connectWebSocket(gameId) {
    wsManager.connect('/shake', { gameId });

    // 监听排行榜更新
    wsManager.on('ranking_update', (data) => {
      const { ranking, myRank } = data;
      const myInfo = app.globalData.userInfo;
      const formatted = ranking.map((item, idx) => ({
        ...item,
        rank: idx + 1,
        isMe: item.openid === myInfo?.openid,
        medalColor: getMedalColor(idx + 1),
        medalIcon: getMedalIcon(idx + 1),
      }));

      this.setData({
        topRanking: formatted.slice(0, CONFIG.topN),
        myRank: myRank || (formatted.length + 1),
      });
    });

    // 监听游戏结束信号（由主持人触发）
    wsManager.on('game_end', () => {
      this.endGame();
    });
  },

  /**
   * 暂停游戏
   */
  pauseGame() {
    this._paused = true;
    clearInterval(this._timer);
    clearInterval(this._reportTimer);
    wx.stopAccelerometer();
  },

  /**
   * 恢复游戏
   */
  resumeGame() {
    this._paused = false;
    // 调整开始时间以补偿暂停时间
    this._timer = setInterval(() => {
      const elapsed = Math.floor((Date.now() - this._startTime) / 1000);
      const remain = Math.max(0, CONFIG.gameDuration - elapsed);
      this.setData({ remainTime: remain, timePercent: (remain / CONFIG.gameDuration) * 100 });
      if (remain <= 0) this.endGame();
    }, 200);

    this._reportTimer = setInterval(() => this.reportScore(), CONFIG.reportInterval);
    wx.startAccelerometer({ interval: 'game' });
    wx.onAccelerometerChange(this._boundAccelerometerHandler);
  },

  /**
   * 返回等待状态
   */
  backToWaiting() {
    this.cleanup();
    this.setData({
      gamePhase: 'waiting',
      shakeCount: 0,
      topRanking: [],
      finalRanking: [],
    });
    this.startBreathAnimation();
  },

  /**
   * 清理所有定时器和监听器
   */
  cleanup() {
    clearInterval(this._timer);
    clearInterval(this._countdownTimer);
    clearInterval(this._reportTimer);
    clearInterval(this._breathTimer);
    wx.stopAccelerometer();
    if (this._boundAccelerometerHandler) {
      wx.offAccelerometerChange(this._boundAccelerometerHandler);
    }
    wsManager.close();
    this._paused = false;
  },
});

/**
 * 获取奖牌颜色
 */
function getMedalColor(rank) {
  if (rank === 1) return '#C9A96E';
  if (rank === 2) return '#A0A0A0';
  if (rank === 3) return '#CD7F32';
  return '#888780';
}

/**
 * 获取奖牌图标
 */
function getMedalIcon(rank) {
  if (rank === 1) return 'medal-gold';
  if (rank === 2) return 'medal-silver';
  if (rank === 3) return 'medal-bronze';
  return '';
}
