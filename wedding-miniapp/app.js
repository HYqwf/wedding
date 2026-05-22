/**
 * JoyMoment 灏忕▼搴忓叆鍙? */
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