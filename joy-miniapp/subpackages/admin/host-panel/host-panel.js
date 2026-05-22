/**
 * 主持人控制台
 * 活动流程控制 + 大屏互动 + 实时看板
 */
const app = getApp();
const {
  getActivityStatus,
  switchPhase,
  setWishDisplay,
  pushPhotoToScreen,
  getLiveDashboard,
  getGameManageStatus,
  createGame,
  startCountdown,
  endGame,
} = require('../../../services/admin');
const { adminGuard } = require('../../../utils/admin-guard');
const wsManager = require('../../../utils/websocket');

const PHASES = [
  { key: 'preparing', label: '筹备中', color: '#B4B2A9' },
  { key: 'ceremony', label: '仪式进行', color: '#D4537E' },
  { key: 'banquet', label: '宴席互动', color: '#C9A96E' },
  { key: 'ended', label: '已结束', color: '#888780' },
];

const WISH_MODES = [
  { key: 'waterfall', label: '瀑布流', desc: '祝福自动上墙' },
  { key: 'marquee', label: '跑马灯', desc: '横向滚动弹幕' },
  { key: 'spotlight', label: '聚光灯', desc: '主持人手动推送' },
];

Page({
  data: {
    statusBarHeight: 0,
    loading: true,
    // 流程
    currentPhase: 'preparing',
    currentPhaseLabel: '筹备中',
    phases: PHASES,
    // 大屏
    wishMode: 'waterfall',
    wishModes: WISH_MODES,
    showScreenCtrl: false,
    // 实时数据
    onlineCount: 0,
    checkedIn: 0,
    totalGuests: 0,
    checkinRate: '0%',
    // 摇一摇快捷
    shakeStatus: 'idle',
    shakeGameId: null,
    // 最近动态
    recentActivities: [],
  },

  _wsSubscriptions: [],
  _wsConnected: false,
  _refreshTimer: null,

  onLoad() {
    const sysInfo = app.globalData.systemInfo || wx.getSystemInfoSync();
    this.setData({ statusBarHeight: sysInfo.statusBarHeight || 0 });

    adminGuard(this, {
      onGranted: () => {
        this.loadStatus();
        this.loadDashboard();
        this.connectWS();
      },
    });
  },

  onShow() {
    if (!this.data.loading) {
      this.loadDashboard();
      this.connectWS();
    }
    // 定时刷新看板
    this._refreshTimer = setInterval(() => this.loadDashboard(), 10000);
  },

  onHide() {
    this.disconnectWS();
    this.clearTimer();
  },

  onUnload() {
    this.disconnectWS();
    this.clearTimer();
  },

  clearTimer() {
    if (this._refreshTimer) {
      clearInterval(this._refreshTimer);
      this._refreshTimer = null;
    }
  },

  // ========== 数据加载 ==========

  async loadStatus() {
    this.setData({ loading: true });
    try {
      const status = await getActivityStatus(app.globalData.activityId);
      const phase = status.currentPhase || 'preparing';
      const phaseInfo = PHASES.find((p) => p.key === phase);
      this.setData({
        currentPhase: phase,
        currentPhaseLabel: phaseInfo?.label || '筹备中',
        wishMode: status.wishDisplay || 'waterfall',
        loading: false,
      });
    } catch (err) {
      this.setData({ loading: false });
    }
  },

  async loadDashboard() {
    try {
      const data = await getLiveDashboard(app.globalData.activityId);
      this.setData({
        onlineCount: data.onlineCount || 0,
        checkedIn: data.checkedIn || 0,
        totalGuests: data.totalGuests || 0,
        checkinRate: data.checkinRate || '0%',
        recentActivities: data.recentActivities || [],
      });
    } catch (err) {
      // Mock
      this.setData({
        onlineCount: 42,
        checkedIn: 86,
        totalGuests: 120,
        checkinRate: '72%',
        recentActivities: [
          { type: 'checkin', text: '王明 签到成功', time: '1分钟前' },
          { type: 'wish', text: '赵丽 发送了祝福', time: '2分钟前' },
          { type: 'photo', text: '刘强 上传了照片', time: '3分钟前' },
        ],
      });
    }
  },

  // ========== WebSocket ==========

  connectWS() {
    if (this._wsConnected) return;
    const activityId = app.globalData.activityId;
    if (!activityId) return;

    wsManager.connect('/ws/host', { activityId });

    this._wsSubscriptions = [
      wsManager.on('online-update', (data) => {
        this.setData({ onlineCount: data.count || 0 });
      }),
      wsManager.on('checkin-update', (data) => {
        this.setData({
          checkedIn: data.count || this.data.checkedIn,
          checkinRate: data.rate || this.data.checkinRate,
        });
      }),
      wsManager.on('activity', (data) => {
        const activities = [data, ...this.data.recentActivities].slice(0, 20);
        this.setData({ recentActivities: activities });
      }),
    ];
    this._wsConnected = true;
  },

  disconnectWS() {
    this._wsSubscriptions.forEach((unsub) => unsub && unsub());
    this._wsSubscriptions = [];
    this._wsConnected = false;
  },

  // ========== 流程控制 ==========

  async onSwitchPhase(e) {
    const { phase } = e.currentTarget.dataset;
    const phaseInfo = PHASES.find((p) => p.key === phase);
    if (!phaseInfo) return;

    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '切换活动阶段',
        content: `确定切换到「${phaseInfo.label}」？\n此操作将实时同步到大屏。`,
        confirmColor: '#D4537E',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await switchPhase(app.globalData.activityId, phase);
      this.setData({
        currentPhase: phase,
        currentPhaseLabel: phaseInfo.label,
      });
      wx.showToast({ title: '已切换', icon: 'success' });
    } catch (err) {
      wx.showToast({ title: err.message || '切换失败', icon: 'none' });
    }
  },

  // ========== 大屏控制 ==========

  toggleScreenCtrl() {
    this.setData({ showScreenCtrl: !this.data.showScreenCtrl });
  },

  async onSetWishMode(e) {
    const { mode } = e.currentTarget.dataset;
    try {
      await setWishDisplay(app.globalData.activityId, mode);
      this.setData({ wishMode: mode });
      wx.showToast({ title: '大屏模式已切换', icon: 'success' });
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  async onPushPhoto() {
    try {
      await pushPhotoToScreen(app.globalData.activityId);
      wx.showToast({ title: '已推送照片到大屏', icon: 'success' });
    } catch (err) {
      wx.showToast({ title: err.message || '推送失败', icon: 'none' });
    }
  },

  // ========== 摇一摇快捷操作 ==========

  async onQuickShake() {
    if (this.data.shakeStatus === 'idle') {
      // 快速创建游戏
      try {
        const game = await createGame({
          activityId: app.globalData.activityId,
          duration: 10,
          maxPlayers: 200,
        });
        this.setData({ shakeGameId: game.id, shakeStatus: 'waiting' });
        wx.showToast({ title: '游戏已创建，来宾可加入', icon: 'success' });
      } catch (err) {
        wx.showToast({ title: err.message || '创建失败', icon: 'none' });
      }
    } else if (this.data.shakeStatus === 'waiting') {
      // 开始倒计时
      try {
        await startCountdown(this.data.shakeGameId);
        this.setData({ shakeStatus: 'playing' });
        wx.showToast({ title: '游戏开始！', icon: 'success' });
      } catch (err) {
        wx.showToast({ title: err.message || '操作失败', icon: 'none' });
      }
    } else if (this.data.shakeStatus === 'playing') {
      // 结束游戏
      const res = await new Promise((resolve) => {
        wx.showModal({
          title: '结束摇一摇',
          content: '确定结束本轮游戏？',
          confirmColor: '#E24B4A',
          success: resolve,
        });
      });
      if (!res.confirm) return;
      try {
        await endGame(this.data.shakeGameId);
        this.setData({ shakeStatus: 'finished' });
        wx.showToast({ title: '游戏结束', icon: 'success' });
        // 3秒后重置
        setTimeout(() => {
          this.setData({ shakeStatus: 'idle', shakeGameId: null });
        }, 3000);
      } catch (err) {
        wx.showToast({ title: err.message || '操作失败', icon: 'none' });
      }
    } else {
      // finished -> 重新开始
      this.setData({ shakeStatus: 'idle', shakeGameId: null });
    }
  },

  // 导航到详细管理页
  goToShakeManage() {
    wx.navigateTo({ url: '/subpackages/admin/shake-manage/shake-manage' });
  },
});
