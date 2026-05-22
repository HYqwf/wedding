$base = "e:\AITest\wedding\wedding-miniapp"
$ErrorActionPreference = "Continue"

# Helper function to write file with directory creation
function Write-File($relPath, $content) {
    $fullPath = Join-Path $base $relPath
    $dir = Split-Path $fullPath -Parent
    if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
    [System.IO.File]::WriteAllText($fullPath, $content, [System.Text.Encoding]::UTF8)
    Write-Host "  OK: $relPath"
}

Write-Host "=== Writing all project files ==="

# app.js
Write-File "app.js" @"
/**
 * JoyMoment 小程序入口
 */
App({
  globalData: {
    userInfo: null,
    hasCompletedAuth: false,
    activityId: '',
    activeActivityId: '',
    activeRole: '',
    brandName: 'JoyMoment',
  },
  onLaunch: function() {
    var token = wx.getStorageSync('token');
    if (token) { this.globalData.hasCompletedAuth = true; }
    var launchOptions = wx.getLaunchOptionsSync && wx.getLaunchOptionsSync();
    if (launchOptions && launchOptions.query && launchOptions.query.activityId) {
      this.globalData.activityId = launchOptions.query.activityId;
    }
  },
  getActivityId: function() { return this.globalData.activeActivityId || this.globalData.activityId || ''; },
  setActivityId: function(id) { this.globalData.activityId = id; this.globalData.activeActivityId = id; },
});
"@

# app.json
Write-File "app.json" @"
{
  "pages": [
    "pages/home/home",
    "pages/activities/activities",
    "pages/activity/activity",
    "pages/auth/auth",
    "pages/checkin/checkin",
    "pages/photos/photos",
    "pages/wishes/wishes",
    "pages/shake-game/shake-game",
    "pages/visitor/visitor",
    "pages/profile/profile"
  ],
  "subpackages": [
    {
      "root": "subpackages/admin",
      "name": "admin",
      "pages": [
        "admin/admin",
        "checkin-manage/checkin-manage",
        "guest-manage/guest-manage",
        "host-panel/host-panel",
        "photos-manage/photos-manage",
        "shake-manage/shake-manage",
        "wishes-manage/wishes-manage"
      ]
    }
  ],
  "window": {
    "navigationBarTitleText": "JoyMoment",
    "navigationBarBackgroundColor": "#ffffff",
    "navigationBarTextStyle": "black",
    "backgroundColor": "#f5f5f5"
  },
  "tabBar": {
    "color": "#999999",
    "selectedColor": "#D4537E",
    "backgroundColor": "#ffffff",
    "list": [
      { "pagePath": "pages/home/home", "text": "首页" },
      { "pagePath": "pages/activities/activities", "text": "活动" },
      { "pagePath": "pages/profile/profile", "text": "我的" }
    ]
  }
}
"@

# Services
Write-File "services/activity-service.js" @"
/**
 * 活动服务
 */
var request = require('../utils/request');
var activityService = {
  getActivityInfo: function(activityId) { return request.get('/activity/info', { activityId: activityId }); },
  joinActivity: function(activityId, params) { return request.post('/activity/join', { activityId: activityId, nickname: params.nickname || '', phone: params.phone || '' }); },
  getActivityStats: function(activityId) { return request.get('/activity/stats', { activityId: activityId }); },
  getPublicActivities: function(page, pageSize) { return request.get('/activity/public-list', { page: page || 1, pageSize: pageSize || 10 }); },
};
module.exports = activityService;
"@

Write-File "services/admin.js" @"
/**
 * 管理员服务
 */
var request = require('../utils/request');
var adminService = {
  getActivityOverview: function(activityId) { return request.get('/admin/activities/' + activityId + '/overview'); },
  getOnlineCount: function(activityId) { return request.get('/admin/activities/' + activityId + '/online'); },
  updateActivity: function(activityId, data) { return request.put('/admin/activities/' + activityId, data); },
  getActivityStatus: function(activityId) { return request.get('/admin/activities/' + activityId + '/status'); },
  switchPhase: function(activityId, phase) { return request.post('/admin/activities/' + activityId + '/switch-phase', { phase: phase }); },
};
module.exports = adminService;
"@

Write-File "services/checkin.js" @"
/**
 * 签到服务
 */
var request = require('../utils/request');
var checkinService = {
  checkIn: function(activityId, params) { return request.post('/checkin/do', { activityId: activityId, nickname: params.nickname || '', seat: params.seat || '' }); },
  getCheckinStatus: function(activityId, userId) { return request.get('/checkin/status', { activityId: activityId, userId: userId }); },
  getCheckinList: function(activityId, page) { return request.get('/admin/activities/' + activityId + '/checkin-list', { page: page || 1 }); },
};
module.exports = checkinService;
"@

Write-File "services/photos.js" @"
/**
 * 照片服务
 */
var request = require('../utils/request');
var photosService = {
  getPhotos: function(activityId, page) { return request.get('/photos/list', { activityId: activityId, page: page || 1 }); },
  uploadPhoto: function(activityId, filePath) { return request.upload('/photos/upload', filePath, { activityId: activityId }); },
  likePhoto: function(photoId) { return request.post('/photos/like', { photoId: photoId }); },
};
module.exports = photosService;
"@

Write-File "services/shake-game.js" @"
/**
 * 摇一摇游戏服务
 */
var request = require('../utils/request');
var shakeGameService = {
  createGame: function(activityId, params) { return request.post('/shake-game/create', { activityId: activityId, duration: params.duration || 30 }); },
  joinGame: function(gameId, userId) { return request.post('/shake-game/join', { gameId: gameId, userId: userId }); },
  reportShake: function(gameId, count) { return request.post('/shake-game/report', { gameId: gameId, count: count }); },
  getRanking: function(gameId) { return request.get('/shake-game/ranking', { gameId: gameId }); },
};
module.exports = shakeGameService;
"@

Write-File "services/user-service.js" @"
/**
 * 用户服务
 */
var request = require('../utils/request');
var userService = {
  getUserProfile: function() { return request.get('/user/profile'); },
  updateNickname: function(nickname) { return request.post('/user/update-nickname', { nickname: nickname }); },
  syncAvatar: function(avatarPath) { return request.upload('/user/sync-avatar', avatarPath, {}); },
  bindPhone: function(code, encryptedData, iv) { return request.post('/user/bind-phone', { code: code, encryptedData: encryptedData, iv: iv }); },
  getMyActivities: function() { return request.get('/user/my-activities'); },
  getMyStats: function(activityId) { return request.get('/user/my-stats', { activityId: activityId }); },
  getMyCollections: function(page, pageSize) { return request.get('/user/collections', { page: page || 1, pageSize: pageSize || 10 }); },
  removeCollection: function(id, type) { return request.post('/user/remove-collection', { id: id, type: type }); },
  getBrowseHistory: function(page, pageSize) { return request.get('/user/browse-history', { page: page || 1, pageSize: pageSize || 10 }); },
  clearBrowseHistory: function() { return request.post('/user/clear-browse-history'); },
};
module.exports = userService;
"@

Write-File "services/visitor-service.js" @"
/**
 * 访客服务
 */
var request = require('../utils/request');
var visitorService = {
  getPublicActivities: function(page, pageSize) { return request.get('/visitor/public-activities', { page: page || 1, pageSize: pageSize || 10 }); },
  getActivityPublicInfo: function(activityId) { return request.get('/visitor/activity-info', { activityId: activityId }); },
};
module.exports = visitorService;
"@

Write-File "services/wishes.js" @"
/**
 * 祝福服务
 */
var request = require('../utils/request');
var wishesService = {
  getWishes: function(activityId, page) { return request.get('/wishes/list', { activityId: activityId, page: page || 1 }); },
  sendWish: function(activityId, content) { return request.post('/wishes/send', { activityId: activityId, content: content }); },
  likeWish: function(wishId) { return request.post('/wishes/like', { wishId: wishId }); },
};
module.exports = wishesService;
"@

# Utils
Write-File "utils/request.js" @"
/**
 * 网络请求封装
 */
var app = getApp();
var request = {
  getBaseUrl: function() { return app.globalData.baseUrl || 'https://api.joymoment.com'; },
  getHeaders: function() { var token = wx.getStorageSync('token') || ''; return { 'Content-Type': 'application/json', 'Authorization': token ? ('Bearer ' + token) : '' }; },
  get: function(url, data) { return this.request('GET', url, data); },
  post: function(url, data) { return this.request('POST', url, data); },
  put: function(url, data) { return this.request('PUT', url, data); },
  request: function(method, url, data) {
    var that = this;
    return new Promise(function(resolve, reject) {
      wx.request({ url: that.getBaseUrl() + url, method: method, data: data || {}, header: that.getHeaders(),
        success: function(res) { if (res.statusCode >= 200 && res.statusCode < 300) { resolve(res.data); } else if (res.statusCode === 401) { wx.removeStorageSync('token'); wx.reLaunch({ url: '/pages/auth/auth' }); reject(new Error('未授权')); } else { reject(new Error(res.data.message || '请求失败')); } },
        fail: function(err) { reject(err); },
      });
    });
  },
  upload: function(url, filePath, formData) {
    var that = this;
    return new Promise(function(resolve, reject) {
      var token = wx.getStorageSync('token') || '';
      wx.uploadFile({ url: that.getBaseUrl() + url, filePath: filePath, name: 'file', formData: formData || {}, header: { 'Authorization': token ? ('Bearer ' + token) : '' },
        success: function(res) { try { resolve(JSON.parse(res.data)); } catch(e) { resolve(res.data); } },
        fail: function(err) { reject(err); },
      });
    });
  },
};
module.exports = request;
"@

Write-File "utils/admin-guard.js" @"
/**
 * 管理员权限守卫
 */
var app = getApp();
function adminGuard(pageCtx, options) {
  var activityId = app.globalData.activityId;
  var activeRole = app.globalData.activeRole;
  if (activeRole === 'admin' || activeRole === 'host') {
    if (options && options.onGranted) { options.onGranted(); }
  } else {
    if (options && options.onDenied) { options.onDenied(); }
    else { wx.showModal({ title: '权限不足', content: '您没有管理此活动的权限', showCancel: false, success: function() { wx.navigateBack(); } }); }
  }
}
module.exports = { adminGuard: adminGuard };
"@

Write-File "utils/auth.js" @"
/**
 * 授权工具
 */
var request = require('./request');
var auth = {
  login: function() {
    return new Promise(function(resolve, reject) {
      wx.login({ success: function(res) {
        if (res.code) { request.post('/auth/login', { code: res.code }).then(function(data) { wx.setStorageSync('token', data.token); wx.setStorageSync('userInfo', data.userInfo); resolve(data); }).catch(reject); }
        else { reject(new Error('微信登录失败')); }
      }, fail: reject });
    });
  },
  getGuestInfo: function(activityId) { return request.get('/auth/guest-info', { activityId: activityId }); },
  getUserInfo: function() { try { return wx.getStorageSync('userInfo') || null; } catch(e) { return null; } },
  saveUserInfo: function(userInfo) { try { wx.setStorageSync('userInfo', userInfo); } catch(e) {} },
  isLoggedIn: function() { return !!wx.getStorageSync('token'); },
  logout: function() { wx.removeStorageSync('token'); wx.removeStorageSync('userInfo'); },
};
module.exports = auth;
"@

Write-File "utils/role-manager.js" @"
/**
 * 角色管理器
 */
var app = getApp();
var roleManager = {
  setActiveActivity: function(activityId, role) { app.globalData.activeActivityId = activityId; app.globalData.activeRole = role; },
  getActiveRole: function() { return app.globalData.activeRole || 'visitor'; },
  getActiveActivityId: function() { return app.globalData.activeActivityId || ''; },
  getRoleInfo: function(role) {
    var roleMap = { guest: { label: '来宾', color: '#D4537E' }, admin: { label: '管理员', color: '#185FA5' }, host: { label: '主持人', color: '#0F6E56' }, visitor: { label: '访客', color: '#999' } };
    return roleMap[role] || roleMap.visitor;
  },
  enterVisitorMode: function(activityId) { this.setActiveActivity(activityId, 'visitor'); },
  enterGuestMode: function(activityId) { this.setActiveActivity(activityId, 'guest'); },
  enterAdminMode: function(activityId) { this.setActiveActivity(activityId, 'admin'); },
  clearActiveContext: function() { app.globalData.activeActivityId = ''; app.globalData.activeRole = ''; },
  canAccess: function(moduleId) { return this.getActiveRole() !== 'visitor'; },
};
module.exports = roleManager;
"@

Write-Host "=== Core files (app + services + utils) written ==="
Write-Host "=== Script part 1 complete. Run _write_all2.ps1 for pages. ==="
