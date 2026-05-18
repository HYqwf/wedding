/**
 * 活动列表页 - 小程序默认入口
 * 展示用户参与的所有婚礼活动，按身份筛选
 */

var auth = require('../../utils/auth');
var roleManager = require('../../utils/role-manager');

// Mock 活动数据
var MOCK_ACTIVITIES = [
  {
    id: 'w001',
    title: '小美 & 小帅',
    date: '2026-06-18',
    venue: '上海外滩花园酒店',
    coverUrl: '',
    role: 'admin',
    roleLabel: '管理员',
    roleIcon: '\uD83D\uDEE1\uFE0F',
    roleColor: 'rgba(201,169,110,0.95)',
    stats: { wishCount: 234, photoCount: 167, checkinRate: 72 },
  },
  {
    id: 'w002',
    title: '小红 & 阿杰',
    date: '2026-07-20',
    venue: '北京钓鱼台国宾馆',
    coverUrl: '',
    role: 'guest',
    roleLabel: '宾客',
    roleIcon: '\uD83C\uDFAB',
    roleColor: 'rgba(255,255,255,0.95)',
    stats: { wishCount: 156, photoCount: 89, checkinRate: 85 },
  },
  {
    id: 'w003',
    title: 'Anna & John',
    date: '2026-08-15',
    venue: '马尔代夫度假村',
    coverUrl: '',
    role: 'host',
    roleLabel: '主持人',
    roleIcon: '\uD83C\uDFA4',
    roleColor: 'rgba(24,95,165,0.95)',
    stats: { wishCount: 0, photoCount: 0, checkinRate: 0 },
  },
  {
    id: 'w004',
    title: '公开婚礼示例',
    date: '2026-05-01',
    venue: '杭州西湖酒店',
    coverUrl: '',
    role: 'visitor',
    roleLabel: '访客',
    roleIcon: '\uD83D\uDC41\uFE0F',
    roleColor: 'rgba(136,135,128,0.95)',
    isPublic: true,
    stats: { wishCount: 89, photoCount: 45, checkinRate: 0 },
  },
  {
    id: 'w005',
    title: '莉莉 & 杰克',
    date: '2026-09-10',
    venue: '深圳华侨城洲际酒店',
    coverUrl: '',
    role: 'guest',
    roleLabel: '宾客',
    roleIcon: '\uD83C\uDFAB',
    roleColor: 'rgba(255,255,255,0.95)',
    stats: { wishCount: 0, photoCount: 0, checkinRate: 0 },
  },
];

Page({
  data: {
    tabs: [
      { key: 'all', label: '全部' },
      { key: 'guest', label: '宾客' },
      { key: 'admin', label: '管理员' },
      { key: 'host', label: '主持人' },
      { key: 'visitor', label: '访客' },
    ],
    activeTab: 'all',
    activities: [],
    filteredActivities: [],
    loading: false,
    refreshing: false,
  },

  onLoad: function() {
    // 检查登录状态
    if (!auth.isLoggedIn()) {
      wx.redirectTo({ url: '/pages/auth/auth' });
      return;
    }
    this.loadActivities();
  },

  onShow: function() {
    // 从其他页面返回时刷新
    if (this.data.activities.length > 0) {
      this.applyFilter();
    }
  },

  onPullDownRefresh: function() {
    this.setData({ refreshing: true });
    setTimeout(function() {
      wx.stopPullDownRefresh();
    }, 500);
    this.refreshActivities();
  },

  /**
   * 加载活动列表
   */
  loadActivities: function() {
    var that = this;
    this.setData({ loading: true });

    // Mock: 直接使用本地数据（后端对接时替换为 API 调用）
    setTimeout(function() {
      that.setData({
        activities: MOCK_ACTIVITIES,
        loading: false,
        refreshing: false,
      });
      that.applyFilter();
    }, 300);
  },

  /**
   * 刷新活动列表
   */
  refreshActivities: function() {
    this.loadActivities();
  },

  /**
   * 应用 Tab 筛选
   */
  applyFilter: function() {
    var activities = this.data.activities;
    var tab = this.data.activeTab;

    if (tab === 'all') {
      this.setData({ filteredActivities: activities });
    } else {
      var filtered = [];
      for (var i = 0; i < activities.length; i++) {
        if (activities[i].role === tab) {
          filtered.push(activities[i]);
        }
      }
      this.setData({ filteredActivities: filtered });
    }
  },

  /**
   * Tab 切换
   */
  onTabChange: function(e) {
    var key = e.currentTarget.dataset.key;
    this.setData({ activeTab: key });
    this.applyFilter();
  },

  /**
   * 点击活动卡片
   */
  onActivityTap: function(e) {
    var activity = e.detail.activity;
    var app = getApp();

    // 设置当前上下文
    app.globalData.activeWeddingId = activity.id;
    app.globalData.activeRole = activity.role;

    // 根据角色导航
    if (activity.role === 'visitor') {
      wx.navigateTo({
        url: '/pages/visitor/visitor?weddingId=' + activity.id + '&title=' + encodeURIComponent(activity.title),
      });
    } else {
      wx.navigateTo({
        url: '/pages/wedding/wedding?weddingId=' + activity.id + '&role=' + activity.role + '&title=' + encodeURIComponent(activity.title),
      });
    }
  },

  /**
   * 长按活动卡片
   */
  onActivityLongPress: function(e) {
    var activity = e.detail.activity;

    if (activity.role === 'admin') {
      wx.showActionSheet({
        itemList: ['进入管理', '复制邀请码', '分享活动'],
        success: function(res) {
          if (res.tapIndex === 0) {
            wx.navigateTo({ url: '/subpackages/admin/admin/admin?weddingId=' + activity.id });
          } else if (res.tapIndex === 1) {
            wx.setClipboardData({
              data: 'WJ' + activity.id.toUpperCase(),
            });
          } else if (res.tapIndex === 2) {
            // 分享
          }
        },
      });
    } else {
      wx.showActionSheet({
        itemList: ['分享活动', '取消收藏'],
        success: function(res) {
          if (res.tapIndex === 0) {
            // 分享
          }
        },
      });
    }
  },

  /**
   * 管理入口
   */
  onEnterAdmin: function(e) {
    var activity = e.detail.activity;
    var app = getApp();
    app.globalData.activeWeddingId = activity.id;
    app.globalData.activeRole = 'admin';

    wx.navigateTo({
      url: '/subpackages/admin/admin/admin?weddingId=' + activity.id,
    });
  },

  /**
   * 随便逛逛（访客发现入口）
   */
  onBrowseAsVisitor: function() {
    wx.navigateTo({
      url: '/pages/visitor/visitor',
    });
  },

  /**
   * 创建婚礼（占位）
   */
  onCreateWedding: function() {
    wx.showToast({ title: '创建功能开发中', icon: 'none' });
  },
});
