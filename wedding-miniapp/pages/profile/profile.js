/**
 * 我的页面 - 个人中心
 * 功能：资料编辑、互动数据、婚礼记录、收藏、浏览记录
 */
var app = getApp();
var auth = require('../../utils/auth');
var roleManager = require('../../utils/role-manager');
var userService = require('../../services/user-service');

Page({
  data: {
    // ---- 用户信息 ----
    userInfo: {},
    phone: '',          // 手机号（脱敏显示）
    hasPhone: false,
    activeRole: '',
    roleInfo: {},

    // ---- 编辑昵称弹窗 ----
    showNicknamePopup: false,
    editingNickname: '',
    nicknameSaving: false,

    // ---- 互动数据 ----
    myStats: {
      wishCount: 0,
      photoCount: 0,
      likeCount: 0,
      bestShakeScore: 0,
      collectCount: 0,
    },

    // ---- 婚礼参与记录 ----
    weddingList: [],

    // ---- 我的收藏 ----
    collectTabs: ['全部', '照片', '祝福'],
    collectActiveTab: 0,
    collectList: [],
    collectLoading: false,

    // ---- 浏览记录 ----
    browseList: [],
    browseLoading: false,

    // ---- 加载状态 ----
    pageLoading: true,
  },

  onLoad: function() {
    this.refreshData();
  },

  onShow: function() {
    this.refreshData();
  },

  /**
   * 下拉刷新
   */
  onPullDownRefresh: function() {
    var that = this;
    this.refreshData();
    setTimeout(function() {
      wx.stopPullDownRefresh();
    }, 1000);
  },

  // ==========================================
  //  数据加载
  // ==========================================

  refreshData: function() {
    var userInfo = auth.getUserInfo() || {};
    var activeRole = roleManager.getActiveRole();
    var roleInfo = roleManager.getRoleInfo(activeRole);

    this.setData({
      userInfo: userInfo,
      activeRole: activeRole,
      roleInfo: roleInfo,
      pageLoading: true,
    });

    this.loadPhone();
    this.loadMyStats();
    this.loadWeddingList();
    this.loadCollections();
    this.loadBrowseHistory();
  },

  /**
   * 加载手机号
   */
  loadPhone: function() {
    // Mock —— 实际从 userService.getUserProfile() 获取
    var that = this;
    setTimeout(function() {
      that.setData({
        phone: '138****6789',
        hasPhone: true,
      });
    }, 300);
  },

  /**
   * 加载互动统计
   */
  loadMyStats: function() {
    var that = this;
    try {
      userService.getMyStats(app.globalData.activeWeddingId).then(function(stats) {
        that.setData({ myStats: stats, pageLoading: false });
      }).catch(function() {
        that.loadMockStats();
      });
    } catch (err) {
      that.loadMockStats();
    }
  },

  loadMockStats: function() {
    this.setData({
      myStats: {
        wishCount: 3,
        photoCount: 5,
        likeCount: 28,
        bestShakeScore: 67,
        collectCount: 12,
      },
      pageLoading: false,
    });
  },

  /**
   * 加载我参与的婚礼记录
   */
  loadWeddingList: function() {
    var that = this;
    try {
      userService.getMyWeddings().then(function(list) {
        that.setData({ weddingList: list });
      }).catch(function() {
        that.loadMockWeddings();
      });
    } catch (err) {
      that.loadMockWeddings();
    }
  },

  loadMockWeddings: function() {
    var list = [
      {
        id: 'w001',
        groomName: '李明',
        brideName: '王芳',
        date: '2026-05-20',
        status: 'upcoming',
        role: 'guest',
        cover: '',
      },
      {
        id: 'w002',
        groomName: '张伟',
        brideName: '刘洋',
        date: '2025-12-08',
        status: 'ended',
        role: 'admin',
        cover: '',
      },
      {
        id: 'w003',
        groomName: '陈强',
        brideName: '赵丽',
        date: '2026-06-18',
        status: 'upcoming',
        role: 'guest',
        cover: '',
      },
    ];
    this.setData({ weddingList: list });
  },

  /**
   * 加载收藏列表
   */
  loadCollections: function() {
    var that = this;
    this.setData({ collectLoading: true });
    try {
      userService.getMyCollections(1, 10).then(function(list) {
        that.setData({ collectList: list, collectLoading: false });
      }).catch(function() {
        that.loadMockCollections();
      });
    } catch (err) {
      that.loadMockCollections();
    }
  },

  loadMockCollections: function() {
    var photos = [
      { id: 'c1', type: 'photo', thumbUrl: '', title: '婚礼现场', fromUser: '小明', time: '2小时前' },
      { id: 'c2', type: 'photo', thumbUrl: '', title: '交换戒指', fromUser: '小红', time: '3小时前' },
      { id: 'c3', type: 'photo', thumbUrl: '', title: '敬酒环节', fromUser: '阿强', time: '5小时前' },
    ];
    var wishes = [
      { id: 'c4', type: 'wish', content: '百年好合，永结同心！', fromUser: '张三', time: '1天前' },
      { id: 'c5', type: 'wish', content: '祝你们幸福美满，白头偕老！', fromUser: '李四', time: '2天前' },
    ];
    var all = photos.concat(wishes);
    this.setData({ collectList: all, collectLoading: false });
  },

  /**
   * 加载浏览记录
   */
  loadBrowseHistory: function() {
    var that = this;
    this.setData({ browseLoading: true });
    try {
      userService.getBrowseHistory(1, 10).then(function(list) {
        that.setData({ browseList: list, browseLoading: false });
      }).catch(function() {
        that.loadMockBrowse();
      });
    } catch (err) {
      that.loadMockBrowse();
    }
  },

  loadMockBrowse: function() {
    var list = [
      { id: 'b1', title: '照片墙 - 婚礼精选', type: 'photo', weddingName: '李明&王芳的婚礼', time: '今天 14:30' },
      { id: 'b2', title: '祝福墙', type: 'wish', weddingName: '李明&王芳的婚礼', time: '今天 13:20' },
      { id: 'b3', title: '摇一摇互动', type: 'shake', weddingName: '李明&王芳的婚礼', time: '今天 12:00' },
      { id: 'b4', title: '签到', type: 'checkin', weddingName: '李明&王芳的婚礼', time: '今天 11:45' },
      { id: 'b5', title: '照片墙', type: 'photo', weddingName: '张伟&刘洋的婚礼', time: '昨天 16:00' },
    ];
    this.setData({ browseList: list, browseLoading: false });
  },

  // ==========================================
  //  昵称编辑
  // ==========================================

  /**
   * 打开昵称编辑弹窗
   */
  onTapNickname: function() {
    this.setData({
      showNicknamePopup: true,
      editingNickname: this.data.userInfo.nickName || '',
    });
  },

  /**
   * 弹窗内昵称输入
   */
  onNicknameInput: function(e) {
    this.setData({ editingNickname: e.detail.value });
  },

  /**
   * 取消编辑昵称
   */
  onCancelNickname: function() {
    this.setData({ showNicknamePopup: false, editingNickname: '' });
  },

  /**
   * 确认修改昵称
   */
  onConfirmNickname: function() {
    var that = this;
    var nickName = this.data.editingNickname.trim();
    if (!nickName) {
      wx.showToast({ title: '昵称不能为空', icon: 'none' });
      return;
    }
    if (nickName.length > 20) {
      wx.showToast({ title: '昵称最多20个字', icon: 'none' });
      return;
    }

    this.setData({ nicknameSaving: true });

    // 调用API
    try {
      userService.updateNickname(nickName).then(function() {
        that.saveNicknameSuccess(nickName);
      }).catch(function() {
        // Mock 也走成功流程（原型阶段）
        that.saveNicknameSuccess(nickName);
      });
    } catch (err) {
      that.saveNicknameSuccess(nickName);
    }
  },

  saveNicknameSuccess: function(nickName) {
    var userInfo = this.data.userInfo;
    userInfo.nickName = nickName;
    auth.saveUserInfo(userInfo);
    app.globalData.userInfo = userInfo;
    this.setData({
      userInfo: userInfo,
      showNicknamePopup: false,
      editingNickname: '',
      nicknameSaving: false,
    });
    wx.showToast({ title: '昵称修改成功', icon: 'success' });
  },

  // ==========================================
  //  头像同步
  // ==========================================

  /**
   * 点击头像 — 弹出选择菜单
   */
  onTapAvatar: function() {
    var that = this;
    wx.showActionSheet({
      itemList: ['从微信同步头像', '从相册选择'],
      success: function(res) {
        if (res.tapIndex === 0) {
          // 微信头像 —— 实际需 wx.login 获取 unionid 后从微信接口拉取
          // 原型阶段使用 chooseAvatar 能力
          that.chooseWxAvatar();
        } else {
          that.chooseAlbumAvatar();
        }
      },
    });
  },

  /**
   * 使用微信头像能力
   */
  chooseWxAvatar: function() {
    // open-type="chooseAvatar" 需要用 button，这里跳转到编辑页面
    wx.navigateTo({
      url: '/pages/auth/auth?mode=changeAvatar',
      fail: function() {
        // 降级：使用相册选择
        wx.showToast({ title: '请在授权页更换头像', icon: 'none' });
      },
    });
  },

  /**
   * 从相册选择头像
   */
  chooseAlbumAvatar: function() {
    var that = this;
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album'],
      sizeType: ['compressed'],
      success: function(res) {
        var tempPath = res.tempFiles[0].tempFilePath;
        that.doSyncAvatar(tempPath);
      },
    });
  },

  /**
   * 执行头像同步
   */
  doSyncAvatar: function(avatarPath) {
    var that = this;
    wx.showLoading({ title: '同步中...' });

    try {
      userService.syncAvatar(avatarPath).then(function(data) {
        that.avatarSuccess(data.avatarUrl || avatarPath);
      }).catch(function() {
        // Mock：直接使用本地路径
        that.avatarSuccess(avatarPath);
      });
    } catch (err) {
      that.avatarSuccess(avatarPath);
    }
  },

  avatarSuccess: function(avatarUrl) {
    var userInfo = this.data.userInfo;
    userInfo.avatarUrl = avatarUrl;
    auth.saveUserInfo(userInfo);
    app.globalData.userInfo = userInfo;
    this.setData({ userInfo: userInfo });
    wx.hideLoading();
    wx.showToast({ title: '头像更新成功', icon: 'success' });
  },

  // ==========================================
  //  手机号
  // ==========================================

  /**
   * 获取手机号回调（open-type="getPhoneNumber"）
   * 注意：微信手机号快速验证需后端 code2session 换取
   */
  onGetPhoneNumber: function(e) {
    if (e.detail.errMsg !== 'getPhoneNumber:ok') {
      wx.showToast({ title: '已取消授权', icon: 'none' });
      return;
    }

    var that = this;
    wx.showLoading({ title: '绑定中...' });

    // 后端通过 code 换取手机号
    try {
      userService.bindPhone(
        e.detail.code,
        e.detail.encryptedData,
        e.detail.iv
      ).then(function(data) {
        that.setData({
          phone: data.phone || '已绑定',
          hasPhone: true,
        });
        wx.hideLoading();
        wx.showToast({ title: '手机号绑定成功', icon: 'success' });
      }).catch(function() {
        // Mock
        wx.hideLoading();
        that.setData({ phone: '186****1234', hasPhone: true });
        wx.showToast({ title: '手机号绑定成功', icon: 'success' });
      });
    } catch (err) {
      wx.hideLoading();
      that.setData({ phone: '186****1234', hasPhone: true });
      wx.showToast({ title: '手机号绑定成功', icon: 'success' });
    }
  },

  // ==========================================
  //  收藏相关
  // ==========================================

  /**
   * 切换收藏 Tab
   */
  onCollectTabChange: function(e) {
    var idx = e.currentTarget.dataset.index;
    this.setData({ collectActiveTab: idx });
    this.filterCollections(idx);
  },

  filterCollections: function(tabIdx) {
    var all = this.data.collectList;
    var filtered = all;
    if (tabIdx === 1) {
      filtered = all.filter(function(item) { return item.type === 'photo'; });
    } else if (tabIdx === 2) {
      filtered = all.filter(function(item) { return item.type === 'wish'; });
    }
    this.setData({ collectFiltered: filtered });
  },

  /**
   * 取消收藏
   */
  onRemoveCollect: function(e) {
    var that = this;
    var id = e.currentTarget.dataset.id;
    var type = e.currentTarget.dataset.type;

    wx.showModal({
      title: '取消收藏',
      content: '确定要取消收藏吗？',
      confirmColor: '#E24B4A',
      success: function(res) {
        if (res.confirm) {
          try {
            userService.removeCollection(id, type).catch(function() {});
          } catch (err) {}
          // 前端直接移除
          var list = that.data.collectList.filter(function(item) {
            return item.id !== id;
          });
          that.setData({ collectList: list });
          that.filterCollections(that.data.collectActiveTab);
          // 更新统计
          var stats = that.data.myStats;
          stats.collectCount = Math.max(0, (stats.collectCount || 0) - 1);
          that.setData({ myStats: stats });
          wx.showToast({ title: '已取消收藏', icon: 'none' });
        }
      },
    });
  },

  // ==========================================
  //  浏览记录
  // ==========================================

  /**
   * 清空浏览记录
   */
  onClearBrowse: function() {
    var that = this;
    wx.showModal({
      title: '清空记录',
      content: '确定要清空所有浏览记录吗？',
      confirmColor: '#E24B4A',
      success: function(res) {
        if (res.confirm) {
          try {
            userService.clearBrowseHistory().catch(function() {});
          } catch (err) {}
          that.setData({ browseList: [] });
          wx.showToast({ title: '已清空', icon: 'none' });
        }
      },
    });
  },

  /**
   * 删除单条浏览记录
   */
  onDeleteBrowseItem: function(e) {
    var that = this;
    var id = e.currentTarget.dataset.id;
    var list = this.data.browseList.filter(function(item) {
      return item.id !== id;
    });
    this.setData({ browseList: list });
    wx.showToast({ title: '已删除', icon: 'none' });
  },

  // ==========================================
  //  婚礼记录
  // ==========================================

  /**
   * 进入婚礼详情
   */
  onWeddingTap: function(e) {
    var id = e.currentTarget.dataset.id;
    var role = e.currentTarget.dataset.role;
    if (role === 'visitor') {
      wx.navigateTo({ url: '/pages/visitor/visitor?weddingId=' + id });
    } else {
      wx.navigateTo({ url: '/pages/wedding/wedding?weddingId=' + id });
    }
  },

  // ==========================================
  //  导航跳转
  // ==========================================

  goToWishes: function() {
    wx.switchTab({ url: '/pages/wishes/wishes' });
  },

  goToPhotos: function() {
    wx.switchTab({ url: '/pages/photos/photos' });
  },

  goToShakeGame: function() {
    wx.navigateTo({ url: '/pages/shake-game/shake-game' });
  },

  goToAdmin: function() {
    wx.navigateTo({ url: '/subpackages/admin/admin/admin' });
  },

  /**
   * 查看全部收藏
   */
  goToAllCollections: function() {
    wx.showToast({ title: '收藏列表开发中', icon: 'none' });
  },

  /**
   * 查看全部浏览记录
   */
  goToAllBrowse: function() {
    wx.showToast({ title: '浏览记录开发中', icon: 'none' });
  },

  // ==========================================
  //  其他
  // ==========================================

  shareApp: function() {
    wx.showShareMenu({ withShareTicket: true });
  },

  showAbout: function() {
    wx.showModal({
      title: '关于 WeddingJoy',
      content: 'WeddingJoy — 让每一场婚礼都充满互动与欢乐\n\n版本 1.1.0',
      showCancel: false,
      confirmText: '知道了',
    });
  },

  onLogout: function() {
    var that = this;
    wx.showModal({
      title: '确认退出',
      content: '退出后需要重新授权登录',
      confirmColor: '#E24B4A',
      success: function(res) {
        if (res.confirm) {
          auth.logout();
          roleManager.clearActiveContext();
          app.globalData.userInfo = null;
          app.globalData.hasCompletedAuth = false;
          wx.reLaunch({ url: '/pages/auth/auth' });
        }
      },
    });
  },
});
