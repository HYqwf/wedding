/**
 * 摇一摇游戏管理页面
 * 游戏状态控制（创建→倒计时→开始→结束）+ 实时排行榜 + 历史记录
 */
const app = getApp();
const {
  getGameManageStatus,
  createGame,
  startCountdown,
  startGame,
  endGame,
  getGameRanking,
  getGameHistory,
} = require('../../../services/admin');
const wsManager = require('../../../utils/websocket');
const { adminGuard } = require('../../../utils/admin-guard');

Page({
  data: {
    loading: true,
    // 当前游戏
    currentGame: null,
    gameStatus: 'idle', // idle | countdown | playing | finished
    statusText: '未开始',
    // 配置
    config: {
      duration: 10,
      maxPlayers: 50,
    },
    // 排行榜
    ranking: [],
    // 历史
    history: [],
    // 参与人数
    playerCount: 0,
    // 倒计时
    countdownNum: 3,
    showCountdownOverlay: false,
    // 游戏进行中计时
    gameTimer: 0,
  },

  _wsSubscriptions: [],
  _timer: null,
  _gameInterval: null,

  onLoad() {
    adminGuard(this, {
      onGranted: () => {
        this.loadStatus();
        this.loadHistory();
        this.connectWebSocket();
      },
    });
  },

  onShow() {
    this.connectWebSocket();
  },

  onHide() {
    this.disconnectWebSocket();
  },

  onUnload() {
    this.disconnectWebSocket();
    this.clearTimers();
  },

  // ========== WebSocket ==========

  connectWebSocket() {
    if (this._wsConnected) return;

    const activityId = app.globalData.activityId;
    wsManager.connect(`/ws/shake-admin?activityId=${activityId}`);

    this._wsSubscriptions = [
      wsManager.on('player-join', (data) => {
        this.setData({ playerCount: data.count });
      }),
      wsManager.on('score-update', (data) => {
        this.loadRanking();
      }),
      wsManager.on('game-ended', () => {
        this.setData({ gameStatus: 'finished', statusText: '已结束' });
        this.loadRanking();
      }),
    ];
    this._wsConnected = true;
  },

  disconnectWebSocket() {
    this._wsSubscriptions.forEach(unsub => unsub && unsub());
    this._wsSubscriptions = [];
    this._wsConnected = false;
  },

  clearTimers() {
    if (this._timer) {
      clearTimeout(this._timer);
      this._timer = null;
    }
    if (this._gameInterval) {
      clearInterval(this._gameInterval);
      this._gameInterval = null;
    }
  },

  // ========== 数据加载 ==========

  async loadStatus() {
    this.setData({ loading: true });

    try {
      const data = await getGameManageStatus(app.globalData.activityId);
      this.setData({
        currentGame: data.currentGame,
        gameStatus: data.currentGame?.status || 'idle',
        statusText: this.getStatusText(data.currentGame?.status || 'idle'),
        ranking: this.enrichRanking(data.currentGame?.ranking || []),
        playerCount: data.currentGame?.playerCount || 0,
        config: data.settings || this.data.config,
        loading: false,
      });
    } catch (err) {
      this.setData({
        gameStatus: 'idle',
        statusText: '未开始',
        loading: false,
      });
    }
  },

  async loadRanking() {
    if (!this.data.currentGame?.id) return;

    try {
      const ranking = await getGameRanking(this.data.currentGame.id);
      this.setData({ ranking: this.enrichRanking(ranking) });
    } catch (err) {
      // 静默
    }
  },

  async loadHistory() {
    try {
      const history = await getGameHistory(app.globalData.activityId);
      this.setData({ history });
    } catch (err) {
      // Mock
      this.setData({
        history: [
          { id: 'game_h1', round: 3, duration: 10, playerCount: 45, winner: '王明', score: 89, createdAt: '2026-05-14T10:30:00Z' },
          { id: 'game_h2', round: 2, duration: 10, playerCount: 52, winner: '赵丽', score: 76, createdAt: '2026-05-14T09:15:00Z' },
          { id: 'game_h3', round: 1, duration: 10, playerCount: 38, winner: '刘强', score: 71, createdAt: '2026-05-14T08:00:00Z' },
        ],
      });
    }
  },

  getStatusText(status) {
    const map = {
      idle: '未开始',
      countdown: '倒计时中',
      playing: '进行中',
      finished: '已结束',
    };
    return map[status] || '未知';
  },

  getMedalColor(rank) {
    if (rank === 1) return '#FFD700';
    if (rank === 2) return '#C0C0C0';
    if (rank === 3) return '#CD7F32';
    return '';
  },

  /**
   * 为排行榜数据预计算 rankColor / medal 字段
   * WXML 不支持内联函数调用，必须在 JS 侧预处理
   * @param {Array} rawList - 排行榜原始数据
   * @returns {Array} 带 rankColor / medal 的列表
   */
  enrichRanking(rawList) {
    const medals = ['🥇', '🥈', '🥉'];
    return (rawList || []).map((item, index) => ({
      ...item,
      rankColor: index < 3 ? this.getMedalColor(index + 1) : '',
      medal: index < 3 ? medals[index] : `${index + 1}`,
    }));
  },

  // ========== 游戏控制 ==========

  async onCreateGame() {
    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '创建新游戏',
        content: `确定创建新一轮摇一摇游戏？\n时长：${this.data.config.duration}秒\n上限：${this.data.config.maxPlayers}人`,
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      const game = await createGame({
        activityId: app.globalData.activityId,
        duration: this.data.config.duration,
        maxPlayers: this.data.config.maxPlayers,
      });
      this.setData({
        currentGame: game,
        gameStatus: 'waiting',
        statusText: '等待加入',
        ranking: [],
        playerCount: 0,
      });
      wx.showToast({ title: '游戏已创建', icon: 'success' });
    } catch (err) {
      wx.showToast({ title: err.message || '创建失败', icon: 'none' });
    }
  },

  async onStartCountdown() {
    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '开始倒计时',
        content: '确定开始倒计时？来宾将无法再加入游戏。',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await startCountdown(this.data.currentGame.id);
      this.setData({
        gameStatus: 'countdown',
        statusText: '倒计时中',
        showCountdownOverlay: true,
      });
      this.runCountdown();
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  runCountdown() {
    let count = 3;
    this.setData({ countdownNum: count });

    this._timer = setInterval(() => {
      count -= 1;
      if (count > 0) {
        this.setData({ countdownNum: count });
      } else {
        clearInterval(this._timer);
        this._timer = null;
        this.setData({ showCountdownOverlay: false });
        this.onGameStart();
      }
    }, 1000);
  },

  async onGameStart() {
    try {
      await startGame(this.data.currentGame.id);
      this.setData({
        gameStatus: 'playing',
        statusText: '进行中',
        gameTimer: 0,
      });

      // 实时计时器
      this._gameInterval = setInterval(() => {
        const gameTimer = this.data.gameTimer + 1;
        this.setData({ gameTimer });
        if (gameTimer >= this.data.config.duration) {
          clearInterval(this._gameInterval);
          this._gameInterval = null;
          this.onGameEnd();
        }
      }, 1000);
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  async onGameEnd() {
    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '结束游戏',
        content: '确定结束本轮游戏？将显示最终排行。',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await endGame(this.data.currentGame.id);
      this.clearTimers();
      this.setData({
        gameStatus: 'finished',
        statusText: '已结束',
      });
      this.loadRanking();
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  // 配置修改
  onDurationChange(e) {
    const val = parseInt(e.detail.value, 10);
    this.setData({ 'config.duration': val });
  },

  onMaxPlayersChange(e) {
    const val = parseInt(e.detail.value, 10);
    this.setData({ 'config.maxPlayers': val });
  },
});
