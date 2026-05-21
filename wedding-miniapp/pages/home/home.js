/**
 * 首页 - 婚礼互动大厅
 * 核心导航 + 婚礼信息展示 + 实时统计
 */
const app = getApp();
const { get } = require('../../utils/request');
const wsManager = require('../../utils/websocket');

Page({
  data: {
    weddingInfo: null,
    guestInfo: null,
    checkedIn: false,
    stats: {
      checkedInCount: 0,
      totalGuests: 0,
      wishCount: 0,
      photoCount: 0,
    },
    statusBarHeight: 0,
    navBarHeight: 44,
    modules: [
      {
        id: 'checkin',
        title: '来宾签到',
        desc: '扫码签到，查看座位',
        icon: 'user',
        color: '#D4537E',
        bgColor: '#FFF5F7',
        page: '/pages/checkin/checkin',
      },
      {
        id: 'wishes',
        title: '祝福上墙',
        desc: '送上祝福，传递幸福',
        icon: 'heart',
        color: '#C9A96E',
        bgColor: '#FFF8F0',
        page: '/pages/wishes/wishes',
      },
      {
        id: 'photos',
        title: '照片墙',
        desc: '随拍随传，记录美好',
        icon: 'photo',
        color: '#185FA5',
        bgColor: '#F0F7FF',
        page: '/pages/photos/photos',
      },
      {
        id: 'shake',
        title: '摇一摇',
        desc: '互动竞速，赢取好礼',
        icon: 'stats',
        color: '#0F6E56',
        bgColor: '#F0FBF7',
        page: '/pages/shake-game/shake-game',
      },
    ],
  },

  _wsSubscriptions: [],
  _wsConnected: false,

  onLoad() {
    const { statusBarHeight } = app.globalData.systemInfo || wx.getSystemInfoSync();
    this.setData({
      statusBarHeight,
      navBarHeight: statusBarHeight + 44,
    });
    this.loadWeddingInfo();
  },

  onShow() {
    // 每次回到首页刷新状态
    this.refreshGuestStatus();
    this.loadStats();
    this.connectStatsWS();
  },

  onHide() {
    this.disconnectStatsWS();
  },

  onUnload() {
    this.disconnectStatsWS();
  },

  /**
   * 加载婚礼基本信息
   */
  async loadWeddingInfo() {
    try {
      // Mock 数据 - 实际从后端获取
      this.setData({
        weddingInfo: {
          brideName: '小美',
          groomName: '小帅',
          date: '2026-06-18',
          time: '11:28',
          venue: '上海外滩花园酒店 宴会厅A',
          coverUrl: '',
        },
        stats: {
          checkedInCount: 86,
          totalGuests: 120,
          wishCount: 234,
          photoCount: 167,
        },
      });
    } catch (err) {
      console.error('Load wedding info failed:', err);
    }
  },

  /**
   * 刷新来宾状态
   */
  refreshGuestStatus() {
    const app = getApp();
    this.setData({
      guestInfo: app.globalData.guestInfo,
      checkedIn: app.globalData.checkedIn,
    });
  },

  /**
   * 加载实时统计（HTTP 初始拉取）
   */
  async loadStats() {
    const weddingId = app.globalData.weddingId;
    if (!weddingId) return;

    try {
      const stats = await get('/wedding/stats', { weddingId });
      this.setData({
        'stats.checkedInCount': stats.checkedInCount || 0,
        'stats.totalGuests': stats.totalGuests || 0,
        'stats.wishCount': stats.wishCount || 0,
        'stats.photoCount': stats.photoCount || 0,
      });
    } catch (err) {
      // 静默处理，保持现有数据
    }
  },

  // ========== WebSocket 实时统计 ==========

  /**
   * 连接 WebSocket 实时统计通道
   */
  connectStatsWS() {
    if (this._wsConnected) return;
    const weddingId = app.globalData.weddingId;
    if (!weddingId) return;

    wsManager.connect('/ws/stats', { weddingId });

    this._wsSubscriptions = [
      wsManager.on('stats-update', (data) => {
        this.setData({
          'stats.checkedInCount': data.checkedInCount ?? this.data.stats.checkedInCount,
          'stats.totalGuests': data.totalGuests ?? this.data.stats.totalGuests,
          'stats.wishCount': data.wishCount ?? this.data.stats.wishCount,
          'stats.photoCount': data.photoCount ?? this.data.stats.photoCount,
        });
      }),
      wsManager.on('checkin-update', (data) => {
        this.setData({
          'stats.checkedInCount': data.count ?? this.data.stats.checkedInCount,
        });
      }),
      wsManager.on('wish-update', (data) => {
        this.setData({
          'stats.wishCount': data.count ?? this.data.stats.wishCount,
        });
      }),
      wsManager.on('photo-update', (data) => {
        this.setData({
          'stats.photoCount': data.count ?? this.data.stats.photoCount,
        });
      }),
    ];
    this._wsConnected = true;
  },

  /**
   * 断开 WebSocket 统计通道
   */
  disconnectStatsWS() {
    this._wsSubscriptions.forEach((unsub) => unsub && unsub());
    this._wsSubscriptions = [];
    this._wsConnected = false;
  },

  /**
   * 点击功能模块
   */
  onModuleTap(e) {
    const { page } = e.currentTarget.dataset;
    wx.navigateTo({ url: page });
  },

  /**
   * 分享婚礼小程序
   */
  onShareAppMessage() {
    const { weddingInfo } = this.data;
    return {
      title: weddingInfo
        ? `${weddingInfo.groomName} & ${weddingInfo.brideName} 邀请你参加婚礼`
        : 'WeddingJoy 婚礼互动',
      path: `/pages/home/home?weddingId=${app.globalData.weddingId}`,
      imageUrl: '/static/images/share-cover.png',
    };
  },

  /**
   * 分享到朋友圈
   */
  onShareTimeline() {
    const { weddingInfo } = this.data;
    return {
      title: weddingInfo
        ? `${weddingInfo.groomName} & ${weddingInfo.brideName} 的婚礼`
        : 'WeddingJoy 婚礼互动',
      query: `weddingId=${app.globalData.weddingId}`,
    };
  },
});
