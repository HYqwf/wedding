/**
 * 活动详情页 - 从活动列表进入后的功能入口
 * 根据 activeRole 显示不同功能模块
 */

var roleManager = require('../../utils/role-manager');

// 活动信息 mock（按 activityId 查）
var MOCK_ACTIVITIES = {
  w001: { organizers: [{name:'小美',role:'主办人'},{name:'小帅',role:'主办人'}], date: '2026年6月18日', time: '11:28', venue: '上海外滩花园酒店 3F 宴会厅', coverUrl: '' },
  w002: { organizers: [{name:'小红',role:'主办人'},{name:'阿杰',role:'主办人'}], date: '2026年7月20日', time: '10:58', venue: '北京钓鱼台国宾馆', coverUrl: '' },
  w003: { organizers: [{name:'Anna',role:'主办人'},{name:'John',role:'主办人'}], date: '2026年8月15日', time: '16:00', venue: '马尔代夫度假村 海滩', coverUrl: '' },
  w005: { organizers: [{name:'莉莉',role:'主办人'},{name:'杰克',role:'主办人'}], date: '2026年9月10日', time: '12:18', venue: '深圳华侨城洲际酒店', coverUrl: '' },
};

var DEFAULT_ACTIVITY = { organizers: [{name:'主办方',role:'主办人'}], date: '2026年', time: '', venue: '活动现场', coverUrl: '' };

Page({
  data: {
    statusBarHeight: 44,
    activityId: '',
    activeRole: 'guest',
    activityTitle: '',
    activityInfo: null,
    guestInfo: null,
    checkedIn: false,
    stats: { checkedInCount: 0, wishCount: 0, photoCount: 0 },
    // 功能模块
    modules: [],
    // 管理员功能
    adminModules: [],
  },

  onLoad: function(options) {
    var sysInfo = wx.getSystemInfoSync();
    var activityId = options.activityId || '';
    var role = options.role || 'guest';
    var title = options.title ? decodeURIComponent(options.title) : '';

    this.setData({
      statusBarHeight: sysInfo.statusBarHeight || 44,
      activityId: activityId,
      activeRole: role,
      activityTitle: title,
    });

    // 更新全局状态
    var app = getApp();
    app.globalData.activeActivityId = activityId;
    app.globalData.activeRole = role;

    this.setupModules();
    this.loadActivityInfo();
    this.loadStats();
  },

  /**
   * 根据角色配置可用模块
   */
  setupModules: function() {
    var role = this.data.activeRole;
    var guestModules = [
      { id: 'checkin', title: '来宾签到', desc: '扫码签到，查看座位', icon: 'user', color: '#D4537E', bgColor: '#FFF5F7', page: '/pages/checkin/checkin' },
      { id: 'wishes', title: '祝福墙', desc: '送上祝福，传递幸福', icon: 'heart', color: '#C9A96E', bgColor: '#FFF8F0', page: '/pages/wishes/wishes' },
      { id: 'photos', title: '照片墙', desc: '随拍随传，记录美好', icon: 'photo', color: '#185FA5', bgColor: '#F0F7FF', page: '/pages/photos/photos' },
      { id: 'shake', title: '摇一摇', desc: '互动竞速，赢取好礼', icon: 'stats', color: '#0F6E56', bgColor: '#F0FBF7', page: '/pages/shake-game/shake-game' },
    ];

    if (role === 'guest' || role === 'admin') {
      this.setData({ modules: guestModules });
    } else if (role === 'host') {
      this.setData({ modules: guestModules.slice(1) });
    } else {
      this.setData({ modules: [] });
    }
  },

  /**
   * 加载活动信息
   */
  loadActivityInfo: function() {
    var info = MOCK_ACTIVITIES[this.data.activityId] || DEFAULT_ACTIVITY;
    this.setData({ activityInfo: info });
  },

  /**
   * 加载统计数据
   */
  loadStats: function() {
    var mockStats = {
      w001: { checkedInCount: 86, wishCount: 234, photoCount: 167 },
      w002: { checkedInCount: 120, wishCount: 156, photoCount: 89 },
      w003: { checkedInCount: 0, wishCount: 0, photoCount: 0 },
      w005: { checkedInCount: 0, wishCount: 0, photoCount: 0 },
    };
    var stats = mockStats[this.data.activityId] || { checkedInCount: 0, wishCount: 0, photoCount: 0 };
    this.setData({ stats: stats });
  },

  /**
   * 返回活动列表
   */
  onBack: function() {
    wx.navigateBack();
  },

  /**
   * 功能模块点击
   */
  onModuleTap: function(e) {
    var id = e.currentTarget.dataset.id;
    var modules = this.data.modules;
    var target = null;

    for (var i = 0; i < modules.length; i++) {
      if (modules[i].id === id) {
        target = modules[i];
        break;
      }
    }

    if (!target) return;

    // 访客权限检查
    if (!roleManager.canAccess(id)) {
      wx.showToast({ title: '当前身份无法使用此功能', icon: 'none' });
      return;
    }

    wx.navigateTo({ url: target.page + '?activityId=' + this.data.activityId });
  },

  /**
   * 进入管理后台
   */
  onEnterAdmin: function() {
    wx.navigateTo({
      url: '/subpackages/admin/admin/admin?activityId=' + this.data.activityId,
    });
  },

  /**
   * 进入主持面板
   */
  onEnterHostPanel: function() {
    wx.navigateTo({
      url: '/subpackages/admin/host-panel/host-panel?activityId=' + this.data.activityId,
    });
  },

  /**
   * 分享活动
   */
  onShareAppMessage: function() {
    var organizers = this.data.activityInfo ? this.data.activityInfo.organizers : [];
    var organizerNames = organizers.map(function(o) { return o.name; }).join(' & ');
    return {
      title: '邀请您参加 ' + (organizerNames || this.data.activityTitle) + ' 的活动',
      path: '/pages/activities/activities',
    };
  },
});
