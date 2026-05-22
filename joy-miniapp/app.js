/**
 * JoyMoment - 活动互动小程序 MVP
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
    activeActivityId: '',     // 当前活跃的活动 ID
    activeRole: '',           // 当前角色: guest | admin | host | visitor
    isVisitorMode: false,     // 是否处于访客模式

    // 兼容旧字段
    activityId: '',           // 当前活动 ID（兼容）
    guestInfo: null,          // 来宾信息（兼容）
    checkedIn: false,         // 是否已签到（兼容）
  },

  onLaunch: function(options) {
    var that = this;
    var query = options.query || {};
    var scene = options.scene;

    // 从启动参数获取活动 ID
    var activityId = query.activityId || '';
    if (scene === 1011 && query.scene) {
      activityId = decodeURIComponent(query.scene);
    }
    this.globalData.activityId = activityId;
    this.globalData.activeActivityId = activityId;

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

  // 获取活动 ID（兼容）
  getActivityId: function() {
    return this.globalData.activeActivityId || this.globalData.activityId;
  },

  // 设置来宾信息（兼容）
  setGuestInfo: function(guestInfo) {
    this.globalData.guestInfo = guestInfo;
    this.globalData.checkedIn = !!guestInfo.checkedIn;
  },
});
