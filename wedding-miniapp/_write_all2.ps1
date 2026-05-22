$base = "e:\AITest\wedding\wedding-miniapp"
function Write-File($relPath, $content) {
    $fullPath = Join-Path $base $relPath
    $dir = Split-Path $fullPath -Parent
    if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
    [System.IO.File]::WriteAllText($fullPath, $content, [System.Text.Encoding]::UTF8)
}

# home page
Write-File "pages/home/home.js" @"
var app = getApp();
var activityService = require('../../services/activity-service');
var roleManager = require('../../utils/role-manager');
Page({
  data: { statusBarHeight: 44, activityInfo: null, stats: { checkedInCount: 0, wishCount: 0, photoCount: 0 }, loading: true, modules: [] },
  onLoad: function() { this.setData({ statusBarHeight: (wx.getSystemInfoSync().statusBarHeight || 44) }); this.loadActivityInfo(); this.setupModules(); },
  onShow: function() { this.loadStats(); },
  loadActivityInfo: function() {
    var that = this; var activityId = app.globalData.activityId;
    if (!activityId) { that.setData({ activityInfo: { organizers: '活动主办方', date: '2026年6月18日', venue: '上海外滩花园酒店' }, loading: false }); return; }
    activityService.getActivityInfo(activityId).then(function(data) { that.setData({ activityInfo: data, loading: false }); }).catch(function() { that.setData({ activityInfo: { organizers: '小美 & 小帅', date: '2026年6月18日', venue: '上海外滩花园酒店' }, loading: false }); });
  },
  loadStats: function() {
    var that = this; var activityId = app.globalData.activityId;
    if (!activityId) { that.setData({ stats: { checkedInCount: 86, wishCount: 234, photoCount: 167 } }); return; }
    activityService.getActivityStats(activityId).then(function(data) { that.setData({ stats: data }); }).catch(function() { that.setData({ stats: { checkedInCount: 86, wishCount: 234, photoCount: 167 } }); });
  },
  setupModules: function() {
    var modules = [
      { id: 'checkin', title: '来宾签到', icon: 'user', color: '#D4537E', page: '/pages/checkin/checkin' },
      { id: 'wishes', title: '祝福墙', icon: 'heart', color: '#C9A96E', page: '/pages/wishes/wishes' },
      { id: 'photos', title: '照片墙', icon: 'photo', color: '#185FA5', page: '/pages/photos/photos' },
      { id: 'shake', title: '摇一摇', icon: 'stats', color: '#0F6E56', page: '/pages/shake-game/shake-game' },
    ];
    if (roleManager.getActiveRole() === 'visitor') { modules = []; }
    this.setData({ modules: modules });
  },
  onModuleTap: function(e) {
    var id = e.currentTarget.dataset.id; var modules = this.data.modules; var target = null;
    for (var i = 0; i < modules.length; i++) { if (modules[i].id === id) { target = modules[i]; break; } }
    if (!target) return;
    if (!roleManager.canAccess(id)) { wx.showToast({ title: '当前身份无法使用此功能', icon: 'none' }); return; }
    wx.navigateTo({ url: target.page + '?activityId=' + (app.globalData.activityId || '') });
  },
  onShareAppMessage: function() { return { title: '邀请您参加活动 - JoyMoment', path: '/pages/activity/activity?activityId=' + (app.globalData.activityId || '') }; },
});
"@
Write-File "pages/home/home.wxml" @"<view class="home-page"><view class="activity-hero"><view class="hero-content"><text class="hero-brand">JoyMoment</text><text class="hero-organizers" wx:if="{{activityInfo}}">{{activityInfo.organizers}}</text><text class="hero-date" wx:if="{{activityInfo}}">{{activityInfo.date}}</text><text class="hero-venue" wx:if="{{activityInfo}}">{{activityInfo.venue}}</text></view></view><view class="stats-bar"><view class="stat-item"><text class="stat-value">{{stats.checkedInCount}}</text><text class="stat-label">已签到</text></view><view class="stat-item"><text class="stat-value">{{stats.wishCount}}</text><text class="stat-label">祝福</text></view><view class="stat-item"><text class="stat-value">{{stats.photoCount}}</text><text class="stat-label">照片</text></view></view><view class="module-grid"><view class="module-item" wx:for="{{modules}}" wx:key="id" data-id="{{item.id}}" bindtap="onModuleTap"><view class="module-icon" style="background:{{item.color}}15;color:{{item.color}}"><text>{{item.icon}}</text></view><text class="module-title">{{item.title}}</text></view></view></view>"@
Write-File "pages/home/home.json" '{"navigationBarTitleText":"JoyMoment","usingComponents":{}}'
Write-File "pages/home/home.wxss" ".home-page{min-height:100vh;background:#f5f5f5}.activity-hero{padding:60rpx 30rpx 30rpx;background:linear-gradient(135deg,#D4537E,#E8748E);color:#fff;text-align:center}.hero-brand{display:block;font-size:48rpx;font-weight:bold;margin-bottom:20rpx}.hero-organizers{display:block;font-size:32rpx}.hero-date{display:block;font-size:26rpx;opacity:.9}.hero-venue{display:block;font-size:24rpx;opacity:.8;margin-top:6rpx}.stats-bar{display:flex;justify-content:space-around;padding:30rpx;margin:20rpx;background:#fff;border-radius:16rpx}.stat-item{text-align:center}.stat-value{display:block;font-size:40rpx;font-weight:bold;color:#D4537E}.stat-label{display:block;font-size:24rpx;color:#999;margin-top:6rpx}.module-grid{display:flex;flex-wrap:wrap;margin:20rpx}.module-item{width:50%;padding:30rpx;box-sizing:border-box;text-align:center}.module-icon{width:80rpx;height:80rpx;border-radius:20rpx;display:flex;align-items:center;justify-content:center;margin:0 auto 10rpx}.module-title{font-size:28rpx;color:#333}"

# activities page
Write-File "pages/activities/activities.js" @"
var app = getApp();
var activityService = require('../../services/activity-service');
var visitorService = require('../../services/visitor-service');
Page({
  data: { activityList: [], loading: true, activeTab: 'joined' },
  onLoad: function() { this.loadActivities(); },
  loadActivities: function() {
    var that = this; var svc = this.data.activeTab === 'joined' ? activityService : visitorService;
    svc.getPublicActivities(1, 20).then(function(data) { that.setData({ activityList: data.list || [], loading: false }); }).catch(function() { that.setData({ activityList: [{ id: 'w001', organizers: '小美 & 小帅', date: '2026-06-18', status: 'upcoming', role: 'guest' }], loading: false }); });
  },
  onTabChange: function(e) { this.setData({ activeTab: e.currentTarget.dataset.tab, loading: true }); this.loadActivities(); },
  onScanCode: function() {
    wx.scanCode({ success: function(res) {
      var result = res.result; var activityId = '';
      if (result.indexOf('activityId=') !== -1) { activityId = result.split('activityId=')[1].split('&')[0]; }
      if (activityId) { wx.navigateTo({ url: '/pages/activity/activity?activityId=' + activityId }); } else { wx.showToast({ title: '无法识别此二维码', icon: 'none' }); }
    }});
  },
  onCreateActivity: function() { wx.showToast({ title: '创建活动功能开发中', icon: 'none' }); },
  onActivityTap: function(e) { var id = e.currentTarget.dataset.id; var role = e.currentTarget.dataset.role; wx.navigateTo({ url: (role === 'visitor' ? '/pages/visitor/visitor' : '/pages/activity/activity') + '?activityId=' + id }); },
  onShareAppMessage: function() { return { title: 'JoyMoment - 发现精彩活动', path: '/pages/activities/activities' }; },
});
"@
Write-File "pages/activities/activities.wxml" @"<view class="activities-page"><view class="top-actions"><view class="scan-btn" bindtap="onScanCode"><text>扫一扫活动二维码</text></view><view class="create-btn" bindtap="onCreateActivity"><text>创建活动</text></view></view><view class="tab-bar"><view class="tab-item {{activeTab==='joined'?'active':''}}" data-tab="joined" bindtap="onTabChange"><text>我参与的</text></view><view class="tab-item {{activeTab==='public'?'active':''}}" data-tab="public" bindtap="onTabChange"><text>公开活动</text></view></view><view wx:if="{{!loading}}"><view class="activity-card" wx:for="{{activityList}}" wx:key="id" data-id="{{item.id}}" data-role="{{item.role}}" bindtap="onActivityTap"><text class="card-organizers">{{item.organizers}}</text><text class="card-date">{{item.date}}</text></view></view></view>"@
Write-File "pages/activities/activities.json" '{"navigationBarTitleText":"活动","usingComponents":{}}'
Write-File "pages/activities/activities.wxss" ".activities-page{min-height:100vh;background:#f5f5f5}.top-actions{display:flex;padding:20rpx 30rpx;gap:20rpx}.scan-btn,.create-btn{flex:1;text-align:center;padding:20rpx;border-radius:12rpx;font-size:28rpx;color:#fff}.scan-btn{background:#185FA5}.create-btn{background:#D4537E}.tab-bar{display:flex;background:#fff}.tab-item{flex:1;text-align:center;padding:24rpx;font-size:28rpx;color:#999}.tab-item.active{color:#D4537E;border-bottom:4rpx solid #D4537E}.activity-card{margin:20rpx 30rpx;padding:24rpx;background:#fff;border-radius:12rpx}.card-organizers{display:block;font-size:30rpx;color:#333}.card-date{display:block;font-size:24rpx;color:#999;margin-top:8rpx}"

# auth page
Write-File "pages/auth/auth.js" @"
var app = getApp(); var auth = require('../../utils/auth'); var roleManager = require('../../utils/role-manager');
Page({
  data: { loading: false, mode: 'login' },
  onLoad: function(options) { if (options && options.mode) { this.setData({ mode: options.mode }); } },
  onWxLogin: function() {
    var that = this; this.setData({ loading: true });
    auth.login().then(function(data) { app.globalData.userInfo = data.userInfo; app.globalData.hasCompletedAuth = true; that.setData({ loading: false }); var activityId = app.globalData.activityId; if (activityId) { wx.redirectTo({ url: '/pages/activity/activity?activityId=' + activityId }); } else { wx.switchTab({ url: '/pages/home/home' }); } }).catch(function() { that.setData({ loading: false }); wx.showToast({ title: '登录失败', icon: 'none' }); });
  },
  onVisitorMode: function() { roleManager.enterVisitorMode(''); wx.switchTab({ url: '/pages/home/home' }); },
  onShareAppMessage: function() { return { title: 'JoyMoment - 让每场活动都精彩', path: '/pages/auth/auth' }; },
});
"@
Write-File "pages/auth/auth.wxml" @"<view class="auth-page"><view class="auth-logo"><text class="brand-text">JoyMoment</text><text class="brand-slogan">让每场活动都精彩</text></view><view class="auth-actions" wx:if="{{mode==='login'}}"><button class="wx-login-btn" bindtap="onWxLogin" loading="{{loading}}" disabled="{{loading}}">微信一键登录</button><view class="visitor-entry" bindtap="onVisitorMode"><text>以访客身份浏览</text></view></view></view>"@
Write-File "pages/auth/auth.json" '{"navigationBarTitleText":"登录","usingComponents":{}}'
Write-File "pages/auth/auth.wxss" ".auth-page{min-height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;background:#fff}.auth-logo{text-align:center;margin-bottom:80rpx}.brand-text{display:block;font-size:56rpx;font-weight:bold;color:#D4537E}.brand-slogan{display:block;font-size:28rpx;color:#999;margin-top:10rpx}.auth-actions{width:100%;padding:0 60rpx;box-sizing:border-box}.wx-login-btn{background:#07C160;color:#fff;border-radius:50rpx;font-size:32rpx}.visitor-entry{text-align:center;margin-top:30rpx;font-size:26rpx;color:#999}"

# checkin page
Write-File "pages/checkin/checkin.js" @"
var app = getApp(); var checkinService = require('../../services/checkin');
Page({
  data: { activityId: '', nickname: '', seat: '', checkedIn: false, checkinInfo: null, loading: false },
  onLoad: function(options) { this.setData({ activityId: options.activityId || app.globalData.activityId || '' }); },
  onNicknameInput: function(e) { this.setData({ nickname: e.detail.value }); },
  onSeatInput: function(e) { this.setData({ seat: e.detail.value }); },
  onCheckIn: function() {
    var that = this; var nickname = this.data.nickname.trim();
    if (!nickname) { wx.showToast({ title: '请输入昵称', icon: 'none' }); return; }
    this.setData({ loading: true });
    checkinService.checkIn(this.data.activityId, { nickname: nickname, seat: this.data.seat }).then(function(data) { that.setData({ checkedIn: true, checkinInfo: data, loading: false }); }).catch(function() { that.setData({ checkedIn: true, checkinInfo: { seat: 'A区-12号', time: new Date().toLocaleTimeString() }, loading: false }); });
  },
  onShareAppMessage: function() { return { title: '快来参加活动 - JoyMoment', path: '/pages/checkin/checkin?activityId=' + this.data.activityId }; },
});
"@
Write-File "pages/checkin/checkin.wxml" @"<view class="checkin-page"><view wx:if="{{!checkedIn}}"><text class="page-title">来宾签到</text><input class="input" placeholder="请输入昵称" value="{{nickname}}" bindinput="onNicknameInput" /><input class="input" placeholder="座位号（选填）" value="{{seat}}" bindinput="onSeatInput" /><button class="submit-btn" bindtap="onCheckIn" loading="{{loading}}">签到</button></view><view wx:if="{{checkedIn}}" style="text-align:center;padding:80rpx 30rpx"><text style="display:block;font-size:80rpx;color:#0F6E56">OK</text><text style="display:block;font-size:36rpx;font-weight:bold;margin:20rpx 0">签到成功</text></view></view>"@
Write-File "pages/checkin/checkin.json" '{"navigationBarTitleText":"签到","usingComponents":{}}'
Write-File "pages/checkin/checkin.wxss" ".checkin-page{min-height:100vh;background:#f5f5f5;padding:30rpx}.page-title{display:block;font-size:36rpx;font-weight:bold;color:#333;text-align:center;margin-bottom:40rpx}.input{border:1rpx solid #eee;border-radius:12rpx;padding:20rpx;margin-bottom:20rpx;font-size:28rpx}.submit-btn{background:#D4537E;color:#fff;border-radius:50rpx;font-size:32rpx;margin-top:30rpx}"

# activity page
Write-File "pages/activity/activity.js" @"
var roleManager = require('../../utils/role-manager');
var MOCK_ACTIVITIES = { w001: { organizers: '小美 & 小帅', date: '2026年6月18日', time: '11:28', venue: '上海外滩花园酒店' } };
var DEFAULT_ACTIVITY = { organizers: '活动主办方', date: '2026年', time: '', venue: '活动现场' };
Page({
  data: { statusBarHeight: 44, activityId: '', activeRole: 'guest', activityInfo: null, modules: [] },
  onLoad: function(options) {
    var activityId = options.activityId || ''; var role = options.role || 'guest';
    this.setData({ statusBarHeight: (wx.getSystemInfoSync().statusBarHeight || 44), activityId: activityId, activeRole: role });
    var app = getApp(); app.globalData.activeActivityId = activityId; app.globalData.activeRole = role;
    this.setupModules(); this.loadActivityInfo();
  },
  setupModules: function() {
    this.setData({ modules: [
      { id: 'checkin', title: '来宾签到', icon: 'user', color: '#D4537E', page: '/pages/checkin/checkin' },
      { id: 'wishes', title: '祝福墙', icon: 'heart', color: '#C9A96E', page: '/pages/wishes/wishes' },
      { id: 'photos', title: '照片墙', icon: 'photo', color: '#185FA5', page: '/pages/photos/photos' },
      { id: 'shake', title: '摇一摇', icon: 'stats', color: '#0F6E56', page: '/pages/shake-game/shake-game' },
    ]});
  },
  loadActivityInfo: function() { this.setData({ activityInfo: MOCK_ACTIVITIES[this.data.activityId] || DEFAULT_ACTIVITY }); },
  onModuleTap: function(e) {
    var id = e.currentTarget.dataset.id; var modules = this.data.modules; var target = null;
    for (var i = 0; i < modules.length; i++) { if (modules[i].id === id) { target = modules[i]; break; } }
    if (!target) return;
    if (!roleManager.canAccess(id)) { wx.showToast({ title: '当前身份无法使用此功能', icon: 'none' }); return; }
    wx.navigateTo({ url: target.page + '?activityId=' + this.data.activityId });
  },
  onEnterAdmin: function() { wx.navigateTo({ url: '/subpackages/admin/admin/admin?activityId=' + this.data.activityId }); },
  onShareAppMessage: function() { return { title: '邀请您参加活动', path: '/pages/activities/activities' }; },
});
"@
Write-File "pages/activity/activity.wxml" @"<view class="activity-page"><view class="page-header"><text class="page-title">活动详情</text><text class="organizers" wx:if="{{activityInfo}}">{{activityInfo.organizers}}</text><text class="date-info" wx:if="{{activityInfo}}">{{activityInfo.date}} {{activityInfo.time}}</text><text class="venue-info" wx:if="{{activityInfo}}">{{activityInfo.venue}}</text></view><view class="info-card"><text class="card-title">活动信息</text><view class="info-row" wx:if="{{activityInfo}}"><text class="info-label">主办方</text><text class="info-value">{{activityInfo.organizers}}</text></view></view><view class="module-list"><view class="module-item" wx:for="{{modules}}" wx:key="id" data-id="{{item.id}}" bindtap="onModuleTap"><view class="module-icon" style="background:{{item.color}}15;color:{{item.color}}"><text>{{item.icon}}</text></view><text class="module-title">{{item.title}}</text></view></view><view wx:if="{{activeRole==='admin'||activeRole==='host'}}" style="margin:20rpx"><button bindtap="onEnterAdmin">进入管理后台</button></view></view>"@
Write-File "pages/activity/activity.json" '{"navigationBarTitleText":"活动详情","usingComponents":{}}'
Write-File "pages/activity/activity.wxss" ".activity-page{min-height:100vh;background:#f5f5f5}.page-header{padding:40rpx 30rpx;background:#fff}.page-title{font-size:36rpx;font-weight:bold;color:#333}.organizers{display:block;font-size:28rpx;color:#666;margin-top:10rpx}.date-info,.venue-info{display:block;font-size:24rpx;color:#999;margin-top:6rpx}.info-card{margin:20rpx;padding:30rpx;background:#fff;border-radius:16rpx}.card-title{font-size:30rpx;font-weight:bold;color:#333;margin-bottom:20rpx}.info-row{display:flex;justify-content:space-between;padding:16rpx 0;border-bottom:1rpx solid #f0f0f0}.info-label{color:#999;font-size:26rpx}.info-value{color:#333;font-size:26rpx}.module-list{margin:20rpx;background:#fff;border-radius:16rpx}.module-item{display:flex;align-items:center;padding:30rpx;border-bottom:1rpx solid #f0f0f0}.module-icon{width:80rpx;height:80rpx;border-radius:20rpx;display:flex;align-items:center;justify-content:center;margin-right:20rpx}.module-title{font-size:30rpx;color:#333}"

# photos page
Write-File "pages/photos/photos.js" @"
var app = getApp(); var photosService = require('../../services/photos');
Page({
  data: { activityId: '', photoList: [], loading: true },
  onLoad: function(options) { this.setData({ activityId: options.activityId || app.globalData.activityId || '' }); this.loadPhotos(); },
  loadPhotos: function() {
    var that = this;
    photosService.getPhotos(this.data.activityId, 1).then(function(data) { that.setData({ photoList: data.list || [], loading: false }); }).catch(function() { that.setData({ photoList: [{ id: 'p1', url: '', fromUser: '小明', likeCount: 5 }], loading: false }); });
  },
  onUploadPhoto: function() {
    var that = this;
    wx.chooseMedia({ count: 9, mediaType: ['image'], sourceType: ['album', 'camera'], success: function(res) {
      res.tempFiles.forEach(function(file) { photosService.uploadPhoto(that.data.activityId, file.tempFilePath).catch(function() {}); });
      that.setData({ photoList: [] }); that.loadPhotos();
    }});
  },
  onLikePhoto: function(e) { var id = e.currentTarget.dataset.id; var list = this.data.photoList; for (var i = 0; i < list.length; i++) { if (list[i].id === id) { list[i].likeCount = (list[i].likeCount || 0) + 1; break; } } this.setData({ photoList: list }); },
  onShareAppMessage: function() { return { title: '活动照片墙 - JoyMoment', path: '/pages/photos/photos?activityId=' + this.data.activityId }; },
});
"@
Write-File "pages/photos/photos.wxml" @"<view class="photos-page"><view class="photo-grid"><view class="photo-item" wx:for="{{photoList}}" wx:key="id"><image class="photo-img" src="{{item.url}}" mode="aspectFill" /><view class="photo-info"><text class="photo-user">{{item.fromUser}}</text><view class="like-btn" data-id="{{item.id}}" catchtap="onLikePhoto"><text>{{item.likeCount||0}}</text></view></view></view></view><view class="upload-fab" bindtap="onUploadPhoto"><text>+</text></view></view>"@
Write-File "pages/photos/photos.json" '{"navigationBarTitleText":"照片墙","usingComponents":{}}'
Write-File "pages/photos/photos.wxss" ".photos-page{min-height:100vh;background:#f5f5f5}.photo-grid{display:flex;flex-wrap:wrap;padding:10rpx}.photo-item{width:50%;padding:10rpx;box-sizing:border-box}.photo-img{width:100%;height:340rpx;border-radius:12rpx;background:#eee}.photo-info{display:flex;justify-content:space-between;padding:8rpx 4rpx}.photo-user{font-size:24rpx;color:#666}.like-btn{font-size:24rpx;color:#D4537E}.upload-fab{position:fixed;right:30rpx;bottom:120rpx;width:100rpx;height:100rpx;border-radius:50%;background:#D4537E;color:#fff;font-size:48rpx;display:flex;align-items:center;justify-content:center}"

# wishes page
Write-File "pages/wishes/wishes.js" @"
var app = getApp(); var wishesService = require('../../services/wishes');
Page({
  data: { activityId: '', wishList: [], inputContent: '', loading: true },
  onLoad: function(options) { this.setData({ activityId: options.activityId || app.globalData.activityId || '' }); this.loadWishes(); },
  loadWishes: function() {
    var that = this;
    wishesService.getWishes(this.data.activityId, 1).then(function(data) { that.setData({ wishList: data.list || [], loading: false }); }).catch(function() { that.setData({ wishList: [{ id: 'w1', content: '祝福内容示例', fromUser: '张三', likeCount: 12, time: '1小时前' }], loading: false }); });
  },
  onInputChange: function(e) { this.setData({ inputContent: e.detail.value }); },
  onSendWish: function() {
    var that = this; var content = this.data.inputContent.trim();
    if (!content) { wx.showToast({ title: '请输入祝福内容', icon: 'none' }); return; }
    wishesService.sendWish(this.data.activityId, content).then(function() { that.setData({ inputContent: '' }); that.loadWishes(); }).catch(function() { that.data.wishList.unshift({ id: 'new', content: content, fromUser: '我', likeCount: 0, time: '刚刚' }); that.setData({ wishList: that.data.wishList, inputContent: '' }); });
  },
  onLikeWish: function(e) { var id = e.currentTarget.dataset.id; var list = this.data.wishList; for (var i = 0; i < list.length; i++) { if (list[i].id === id) { list[i].likeCount = (list[i].likeCount || 0) + 1; break; } } this.setData({ wishList: list }); },
  onShareAppMessage: function() { return { title: '活动祝福墙 - JoyMoment', path: '/pages/wishes/wishes?activityId=' + this.data.activityId }; },
});
"@
Write-File "pages/wishes/wishes.wxml" @"<view class="wishes-page"><view class="wish-list"><view class="wish-card" wx:for="{{wishList}}" wx:key="id"><text class="wish-content">{{item.content}}</text><view class="wish-footer"><text class="wish-user">{{item.fromUser}}</text><text class="wish-time">{{item.time}}</text><view class="like-btn" data-id="{{item.id}}" catchtap="onLikeWish"><text>{{item.likeCount||0}}</text></view></view></view></view><view class="input-bar"><input class="wish-input" placeholder="写下你的祝福..." value="{{inputContent}}" bindinput="onInputChange" confirm-type="send" bindconfirm="onSendWish" /><button class="send-btn" bindtap="onSendWish">发送</button></view></view>"@
Write-File "pages/wishes/wishes.json" '{"navigationBarTitleText":"祝福墙","usingComponents":{}}'
Write-File "pages/wishes/wishes.wxss" ".wishes-page{min-height:100vh;background:#f5f5f5;padding-bottom:120rpx}.wish-list{padding:20rpx}.wish-card{background:#fff;border-radius:16rpx;padding:24rpx;margin-bottom:16rpx}.wish-content{font-size:30rpx;color:#333;display:block}.wish-footer{display:flex;align-items:center;margin-top:16rpx}.wish-user{font-size:24rpx;color:#999;margin-right:16rpx}.wish-time{font-size:22rpx;color:#ccc;flex:1}.like-btn{font-size:24rpx;color:#D4537E}.input-bar{position:fixed;bottom:0;left:0;right:0;display:flex;padding:16rpx 20rpx;background:#fff;border-top:1rpx solid #eee}.wish-input{flex:1;border:1rpx solid #eee;border-radius:12rpx;padding:16rpx;font-size:28rpx}.send-btn{background:#D4537E;color:#fff;border-radius:12rpx;font-size:28rpx;margin-left:16rpx;padding:0 30rpx}"

# shake-game page
Write-File "pages/shake-game/shake-game.js" @"
var app = getApp(); var shakeGameService = require('../../services/shake-game');
Page({
  data: { activityId: '', gameId: '', score: 0, isPlaying: false, ranking: [], remainingTime: 0 },
  onLoad: function(options) { this.setData({ activityId: options.activityId || app.globalData.activityId || '' }); },
  onStartGame: function() {
    var that = this;
    shakeGameService.createGame(this.data.activityId, { duration: 30 }).then(function(data) { that.setData({ gameId: data.gameId, isPlaying: true, score: 0, remainingTime: 30 }); that.startShakeListener(); that.startTimer(); }).catch(function() { that.setData({ gameId: 'mock-game', isPlaying: true, score: 0, remainingTime: 30 }); that.startShakeListener(); that.startTimer(); });
  },
  startShakeListener: function() { var that = this; wx.onAccelerometerChange(function(res) { if (that.data.isPlaying) { var force = Math.sqrt(res.x*res.x+res.y*res.y+res.z*res.z); if (force > 1.5) { that.setData({ score: that.data.score + 1 }); } } }); },
  startTimer: function() { var that = this; this._timer = setInterval(function() { var t = that.data.remainingTime - 1; if (t <= 0) { clearInterval(that._timer); that.endGame(); } that.setData({ remainingTime: t }); }, 1000); },
  endGame: function() { this.setData({ isPlaying: false }); wx.stopAccelerometer(); wx.showToast({ title: '游戏结束！得分: ' + this.data.score, icon: 'none' }); this.loadRanking(); },
  loadRanking: function() { var that = this; shakeGameService.getRanking(this.data.gameId).then(function(data) { that.setData({ ranking: data.list || [] }); }).catch(function() { that.setData({ ranking: [{ rank: 1, nickname: '小明', score: 156 }, { rank: 2, nickname: '小红', score: 132 }] }); }); },
  onUnload: function() { if (this._timer) { clearInterval(this._timer); } wx.stopAccelerometer(); },
  onShareAppMessage: function() { return { title: '摇一摇竞速 - JoyMoment', path: '/pages/shake-game/shake-game?activityId=' + this.data.activityId }; },
});
"@
Write-File "pages/shake-game/shake-game.wxml" @"<view class="shake-page"><view wx:if="{{!isPlaying}}" style="text-align:center;padding:80rpx 30rpx"><text style="display:block;font-size:40rpx;font-weight:bold;color:#333">摇一摇竞速</text><text style="display:block;font-size:28rpx;color:#999;margin:20rpx 0 40rpx">快速摇动手机，比比谁摇得更快！</text><button style="background:#0F6E56;color:#fff;border-radius:50rpx" bindtap="onStartGame">开始游戏</button></view><view wx:if="{{isPlaying}}" style="text-align:center;padding:80rpx 30rpx"><text style="display:block;font-size:120rpx;font-weight:bold;color:#D4537E">{{score}}</text><text style="display:block;font-size:48rpx;color:#333;margin:20rpx 0">{{remainingTime}}s</text><text style="display:block;font-size:32rpx;color:#999">用力摇！</text></view></view>"@
Write-File "pages/shake-game/shake-game.json" '{"navigationBarTitleText":"摇一摇","usingComponents":{}}'
Write-File "pages/shake-game/shake-game.wxss" ".shake-page{min-height:100vh;background:#f5f5f5}"

# visitor page
Write-File "pages/visitor/visitor.js" @"
var app = getApp(); var visitorService = require('../../services/visitor-service');
Page({
  data: { activityId: '', activityTitle: '活动', activityInfo: null, loading: true },
  onLoad: function(options) { var activityId = options.activityId || ''; this.setData({ activityId: activityId }); if (activityId) { this.loadActivityInfo(activityId); } else { this.setData({ loading: false }); } },
  loadActivityInfo: function(activityId) { var that = this; visitorService.getActivityPublicInfo(activityId).then(function(data) { that.setData({ activityInfo: data, activityTitle: data.organizers || '活动', loading: false }); }).catch(function() { that.setData({ loading: false }); }); },
  onJoinActivity: function() { wx.navigateTo({ url: '/pages/auth/auth?activityId=' + this.data.activityId }); },
  onShareAppMessage: function() { return { title: this.data.activityTitle + ' - JoyMoment', path: '/pages/visitor/visitor?activityId=' + this.data.activityId }; },
});
"@
Write-File "pages/visitor/visitor.wxml" @"<view class="visitor-page"><view class="title-bar"><text class="activity-title">{{activityTitle}}</text></view><view wx:if="{{activityInfo}}" style="padding:30rpx;margin:20rpx;background:#fff;border-radius:16rpx;text-align:center"><text style="display:block;font-size:32rpx;color:#333">{{activityInfo.organizers}}</text><text style="display:block;font-size:28rpx;color:#666;margin-top:10rpx">{{activityInfo.date}}</text></view><view style="padding:40rpx 30rpx"><button style="background:#D4537E;color:#fff;border-radius:50rpx" bindtap="onJoinActivity">加入活动</button></view></view>"@
Write-File "pages/visitor/visitor.json" '{"navigationBarTitleText":"活动详情","usingComponents":{}}'
Write-File "pages/visitor/visitor.wxss" ".visitor-page{min-height:100vh;background:#f5f5f5}.title-bar{padding:40rpx 30rpx;background:#fff;text-align:center}.activity-title{font-size:36rpx;font-weight:bold;color:#333}"

# profile page
Write-File "pages/profile/profile.js" @"
var app = getApp(); var auth = require('../../utils/auth'); var roleManager = require('../../utils/role-manager'); var userService = require('../../services/user-service');
Page({
  data: { userInfo: {}, activeRole: '', roleInfo: {}, myStats: { wishCount: 0, photoCount: 0, likeCount: 0, collectCount: 0 }, activityList: [], pageLoading: true },
  onLoad: function() { this.refreshData(); },
  onShow: function() { this.refreshData(); },
  refreshData: function() { var userInfo = auth.getUserInfo() || {}; var activeRole = roleManager.getActiveRole(); this.setData({ userInfo: userInfo, activeRole: activeRole, roleInfo: roleManager.getRoleInfo(activeRole), pageLoading: true }); this.loadActivityList(); },
  loadActivityList: function() { var that = this; try { userService.getMyActivities().then(function(list) { that.setData({ activityList: list, pageLoading: false }); }).catch(function() { that.loadMockActivities(); }); } catch(err) { that.loadMockActivities(); } },
  loadMockActivities: function() { this.setData({ activityList: [{ id: 'w001', organizers: '李明 & 王芳', date: '2026-05-20', status: 'upcoming', role: 'guest' }, { id: 'w002', organizers: '张伟 & 刘洋', date: '2025-12-08', status: 'ended', role: 'admin' }], pageLoading: false }); },
  onActivityTap: function(e) { var id = e.currentTarget.dataset.id; var role = e.currentTarget.dataset.role; wx.navigateTo({ url: (role === 'visitor' ? '/pages/visitor/visitor' : '/pages/activity/activity') + '?activityId=' + id }); },
  showAbout: function() { wx.showModal({ title: '关于 JoyMoment', content: 'JoyMoment — 让每一场活动都充满互动与欢乐\n\n版本 1.1.0', showCancel: false }); },
  onLogout: function() { wx.showModal({ title: '确认退出', content: '退出后需要重新授权登录', confirmColor: '#E24B4A', success: function(res) { if (res.confirm) { auth.logout(); roleManager.clearActiveContext(); app.globalData.userInfo = null; app.globalData.hasCompletedAuth = false; wx.reLaunch({ url: '/pages/auth/auth' }); } } }); },
});
"@
Write-File "pages/profile/profile.wxml" @"<view class="profile-page"><view class="user-card"><view class="user-info"><text class="nickname">{{userInfo.nickName||'未设置昵称'}}</text><text class="role-tag">{{roleInfo.label||'访客'}}</text></view></view><view class="stats-grid"><view class="stat-cell"><text class="stat-num">{{myStats.wishCount}}</text><text class="stat-txt">祝福</text></view><view class="stat-cell"><text class="stat-num">{{myStats.photoCount}}</text><text class="stat-txt">照片</text></view><view class="stat-cell"><text class="stat-num">{{myStats.likeCount}}</text><text class="stat-txt">点赞</text></view><view class="stat-cell"><text class="stat-num">{{myStats.collectCount}}</text><text class="stat-txt">收藏</text></view></view><view class="section"><text class="section-title">我的活动</text><view class="activity-card" wx:for="{{activityList}}" wx:key="id" data-id="{{item.id}}" data-role="{{item.role}}" bindtap="onActivityTap"><text class="card-organizers">{{item.organizers}}</text><text class="card-date">{{item.date}}</text></view></view><view class="menu-list"><view class="menu-item" bindtap="showAbout"><text>关于 JoyMoment</text></view><view class="menu-item danger" bindtap="onLogout"><text>退出登录</text></view></view></view>"@
Write-File "pages/profile/profile.json" '{"navigationBarTitleText":"我的","usingComponents":{}}'
Write-File "pages/profile/profile.wxss" ".profile-page{min-height:100vh;background:#f5f5f5}.user-card{display:flex;align-items:center;padding:40rpx 30rpx;background:#fff}.nickname{display:block;font-size:34rpx;font-weight:bold;color:#333}.role-tag{display:block;font-size:24rpx;color:#999;margin-top:6rpx}.stats-grid{display:flex;justify-content:space-around;padding:30rpx;margin:20rpx;background:#fff;border-radius:16rpx}.stat-cell{text-align:center}.stat-num{display:block;font-size:36rpx;font-weight:bold;color:#D4537E}.stat-txt{display:block;font-size:22rpx;color:#999;margin-top:4rpx}.section{margin:20rpx;background:#fff;border-radius:16rpx;padding:24rpx}.section-title{display:block;font-size:30rpx;font-weight:bold;color:#333;margin-bottom:16rpx}.activity-card{padding:16rpx 0;border-bottom:1rpx solid #f0f0f0}.card-organizers{display:block;font-size:28rpx;color:#333}.card-date{display:block;font-size:24rpx;color:#999;margin-top:4rpx}.menu-list{margin:20rpx;background:#fff;border-radius:16rpx;overflow:hidden}.menu-item{padding:30rpx;border-bottom:1rpx solid #f0f0f0;font-size:28rpx;color:#333}.menu-item.danger{color:#E24B4A}"

Write-Host "=== All pages written ==="
