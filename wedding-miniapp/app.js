/**
 * WeddingJoy - 婚礼互动小程序 MVP
 * App 入口 - 全局生命周期管理
 */

var auth = require('./utils/auth');

App({
  globalData: {
    // 基础用户信息
    userInfo: null,           // { openid, nickName, avatarUrl }
    hasCompletedAuth: false,  // 是否完成头像昵称授权
    systemInfo: null,         // 系统信息

    // 活动上下文
    activities: [],           // 用户的活动列表
    activeWeddingId: '',      // 当前活跃的婚礼 ID
    activeRole: '',           // 当前角色: guest | admin | host | visitor
    isVisitorMode: false,     // 是否处于访客模式

    // 兼容旧字段
    weddingId: '',            // 当前婚礼 ID（兼容）
    guestInfo: null,          // 来宾信息（兼容）
    checkedIn: false,         // 是否已签到（兼容）
  },

  onLaunch: function(options) {
    var that = this;
    var query = options.query || {};
    var scene = options.scene;

    // 从启动参数获取婚礼 ID
    var weddingId = query.weddingId || '';
    if (scene === 1011 && query.scene) {
      weddingId = decodeURIComponent(query.scene);
    }
    this.globalData.weddingId = weddingId;
    this.globalData.activeWeddingId = weddingId;

    // 获取系统信息
    this.globalData.systemInfo = wx.getSystemInfoSync();

    // 检查是否已授权
    var userInfo = auth.getUserInfo();
    if (userInfo && userInfo.nickName) {
      this.globalData.userInfo = userInfo;
      this.globalData.hasCompletedAuth = true;
    }

    // 监听小程序切到前台
    wx.onAppShow(function() {
      that.reconnectWebSocket();
    });
  },

  // WebSocket 重连
  reconnectWebSocket: function() {
    var pages = getCurrentPages();
    var currentPage = pages[pages.length - 1];
    if (currentPage && currentPage.reconnectWS) {
      currentPage.reconnectWS();
    }
  },

  // 获取婚礼 ID（兼容）
  getWeddingId: function() {
    return this.globalData.activeWeddingId || this.globalData.weddingId;
  },

  // 设置来宾信息（兼容）
  setGuestInfo: function(guestInfo) {
    this.globalData.guestInfo = guestInfo;
    this.globalData.checkedIn = !!guestInfo.checkedIn;
  },
});
