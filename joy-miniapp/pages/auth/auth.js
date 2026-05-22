/**
 * 登录授权页
 * 微信静默登录 + 头像昵称授权
 */

var auth = require('../../utils/auth');

Page({
  data: {
    statusBarHeight: 44,
    avatarUrl: '',
    nickName: '',
    loading: false,
    authorized: false,
    step: 'avatar', // 'avatar' -> 'nickname' -> 'done'
  },

  onLoad: function() {
    var sysInfo = wx.getSystemInfoSync();
    this.setData({ statusBarHeight: sysInfo.statusBarHeight || 44 });

    // 已授权用户直接跳转
    var userInfo = auth.getUserInfo();
    if (userInfo && userInfo.nickName && userInfo.avatarUrl) {
      this.setData({ authorized: true, step: 'done' });
      this.navigateToActivities();
    }
  },

  /**
   * 选择头像回调（open-type="chooseAvatar"）
   */
  onChooseAvatar: function(e) {
    var avatarUrl = e.detail.avatarUrl;
    if (avatarUrl) {
      this.setData({
        avatarUrl: avatarUrl,
        step: 'nickname',
      });
    }
  },

  /**
   * 昵称输入
   */
  onNicknameInput: function(e) {
    this.setData({ nickName: e.detail.value });
  },

  /**
   * 昵称失焦（微信 type="nickname" 会在失焦时返回真实昵称）
   */
  onNicknameConfirm: function(e) {
    if (e.detail.value) {
      this.setData({ nickName: e.detail.value });
    }
  },

  /**
   * 完成授权
   */
  onConfirmAuth: function() {
    var that = this;
    var avatarUrl = this.data.avatarUrl;
    var nickName = this.data.nickName;

    if (!avatarUrl) {
      wx.showToast({ title: '请先选择头像', icon: 'none' });
      return;
    }

    if (!nickName || nickName.trim().length === 0) {
      wx.showToast({ title: '请输入昵称', icon: 'none' });
      return;
    }

    this.setData({ loading: true });

    // 模拟授权完成（后端对接时替换为 wx.login + API 调用）
    setTimeout(function() {
      var userInfo = {
        openid: 'mock_openid_' + Date.now(),
        nickName: nickName.trim(),
        avatarUrl: avatarUrl,
      };

      // 保存用户信息
      auth.saveUserInfo(userInfo);

      // 更新全局状态
      var app = getApp();
      app.globalData.userInfo = userInfo;
      app.globalData.hasCompletedAuth = true;

      that.setData({ loading: false, step: 'done' });

      wx.showToast({ title: '授权成功', icon: 'success' });

      setTimeout(function() {
        that.navigateToActivities();
      }, 600);
    }, 800);
  },

  /**
   * 跳过（已授权用户的快速通道）
   */
  onSkip: function() {
    this.navigateToActivities();
  },

  /**
   * 导航到活动列表
   */
  navigateToActivities: function() {
    wx.reLaunch({ url: '/pages/activities/activities' });
  },
});
