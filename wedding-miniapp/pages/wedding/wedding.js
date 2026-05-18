/**
 * 婚礼详情页 - 从活动列表进入后的功能入口
 * 根据 activeRole 显示不同功能模块
 */

var roleManager = require('../../utils/role-manager');

// 婚礼信息 mock（按 weddingId 查）
var MOCK_WEDDINGS = {
  w001: { brideName: '小美', groomName: '小帅', date: '2026年6月18日', time: '11:28', venue: '上海外滩花园酒店 3F 宴会厅', coverUrl: '' },
  w002: { brideName: '小红', groomName: '阿杰', date: '2026年7月20日', time: '10:58', venue: '北京钓鱼台国宾馆', coverUrl: '' },
  w003: { brideName: 'Anna', groomName: 'John', date: '2026年8月15日', time: '16:00', venue: '马尔代夫度假村 海滩', coverUrl: '' },
  w005: { brideName: '莉莉', groomName: '杰克', date: '2026年9月10日', time: '12:18', venue: '深圳华侨城洲际酒店', coverUrl: '' },
};

var DEFAULT_WEDDING = { brideName: '新人', groomName: '新郎', date: '2026年', time: '', venue: '婚礼现场', coverUrl: '' };

Page({
  data: {
    statusBarHeight: 44,
    weddingId: '',
    activeRole: 'guest',
    weddingTitle: '',
    weddingInfo: null,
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
    var weddingId = options.weddingId || '';
    var role = options.role || 'guest';
    var title = options.title ? decodeURIComponent(options.title) : '';

    this.setData({
      statusBarHeight: sysInfo.statusBarHeight || 44,
      weddingId: weddingId,
      activeRole: role,
      weddingTitle: title,
    });

    // 更新全局状态
    var app = getApp();
    app.globalData.activeWeddingId = weddingId;
    app.globalData.activeRole = role;

    this.setupModules();
    this.loadWeddingInfo();
    this.loadStats();
  },

  /**
   * 根据角色配置可用模块
   */
  setupModules: function() {
    var role = this.data.activeRole;
    var guestModules = [
      { id: 'checkin', title: '来宾签到', desc: '扫码签到，查看座位', icon: '\uD83D\uDCCB', color: '#D4537E', bgColor: '#FFF5F7', page: '/pages/checkin/checkin' },
      { id: 'wishes', title: '祝福墙', desc: '送上祝福，传递幸福', icon: '\uD83D\uDC8C', color: '#C9A96E', bgColor: '#FDF8F0', page: '/pages/wishes/wishes' },
      { id: 'photos', title: '照片墙', desc: '随拍随传，记录美好', icon: '\uD83D\uDCF7', color: '#185FA5', bgColor: '#F0F7FF', page: '/pages/photos/photos' },
      { id: 'shake', title: '摇一摇', desc: '互动竞速，赢取好礼', icon: '\uD83C\uDF89', color: '#0F6E56', bgColor: '#F0FBF7', page: '/pages/shake-game/shake-game' },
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
   * 加载婚礼信息
   */
  loadWeddingInfo: function() {
    var info = MOCK_WEDDINGS[this.data.weddingId] || DEFAULT_WEDDING;
    this.setData({ weddingInfo: info });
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
    var stats = mockStats[this.data.weddingId] || { checkedInCount: 0, wishCount: 0, photoCount: 0 };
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

    wx.navigateTo({ url: target.page + '?weddingId=' + this.data.weddingId });
  },

  /**
   * 进入管理后台
   */
  onEnterAdmin: function() {
    wx.navigateTo({
      url: '/subpackages/admin/admin/admin?weddingId=' + this.data.weddingId,
    });
  },

  /**
   * 进入主持面板
   */
  onEnterHostPanel: function() {
    wx.navigateTo({
      url: '/subpackages/admin/host-panel/host-panel?weddingId=' + this.data.weddingId,
    });
  },

  /**
   * 分享婚礼
   */
  onShareAppMessage: function() {
    return {
      title: '邀请您参加 ' + (this.data.weddingInfo ? this.data.weddingInfo.brideName + ' & ' + this.data.weddingInfo.groomName : this.data.weddingTitle) + ' 的婚礼',
      path: '/pages/activities/activities',
    };
  },
});
