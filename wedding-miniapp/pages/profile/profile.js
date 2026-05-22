/**
 * 我的页面 - 个人中心
 */
var app = getApp();
var auth = require('../../utils/auth');
var roleManager = require('../../utils/role-manager');
var userService = require('../../services/user-service');

Page({
  data: {
    userInfo: {}, phone: '', hasPhone: false, activeRole: '', roleInfo: {},
    myStats: { wishCount: 0, photoCount: 0, likeCount: 0, bestShakeScore: 0, collectCount: 0 },
    activityList: [], browseList: [], pageLoading: true,
  },
  onLoad: function() { this.refreshData(); },
  onShow: function() { this.refreshData(); },
  refreshData: function() {
    var userInfo = auth.getUserInfo() || {}; var activeRole = roleManager.getActiveRole(); var roleInfo = roleManager.getRoleInfo(activeRole);
    this.setData({ userInfo: userInfo, activeRole: activeRole, roleInfo: roleInfo, pageLoading: true });
    this.loadActivityList();
  },
  loadActivityList: function() {
    var that = this;
    try { userService.getMyActivities().then(function(list) { that.setData({ activityList: list, pageLoading: false }); }).catch(function() { that.loadMockActivities(); }); }
    catch(err) { that.loadMockActivities(); }
  },
  loadMockActivities: function() {
    this.setData({ activityList: [
      { id: 'w001', organizers: '李明 & 王芳', date: '2026-05-20', status: 'upcoming', role: 'guest', cover: '' },
      { id: 'w002', organizers: '张伟 & 刘洋', date: '2025-12-08', status: 'ended', role: 'admin', cover: '' },
    ], pageLoading: false });
  },
  onActivityTap: function(e) {
    var id = e.currentTarget.dataset.id; var role = e.currentTarget.dataset.role;
    if (role === 'visitor') { wx.navigateTo({ url: '/pages/visitor/visitor?activityId=' + id }); }
    else { wx.navigateTo({ url: '/pages/activity/activity?activityId=' + id }); }
  },
  showAbout: function() {
    wx.showModal({ title: '关于 JoyMoment', content: 'JoyMoment — 让每一场活动都充满互动与欢乐\n\n版本 1.1.0', showCancel: false, confirmText: '知道了' });
  },
  onLogout: function() {
    wx.showModal({ title: '确认退出', content: '退出后需要重新授权登录', confirmColor: '#E24B4A', success: function(res) {
      if (res.confirm) { auth.logout(); roleManager.clearActiveContext(); app.globalData.userInfo = null; app.globalData.hasCompletedAuth = false; wx.reLaunch({ url: '/pages/auth/auth' }); }
    }});
  },
});
