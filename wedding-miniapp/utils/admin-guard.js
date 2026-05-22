/**
 * 绠＄悊鍛樻潈闄愬畧鍗? */
var app = getApp();
function adminGuard(pageCtx, options) {
  var activityId = app.globalData.activityId;
  var activeRole = app.globalData.activeRole;
  if (activeRole === 'admin' || activeRole === 'host') {
    if (options && options.onGranted) { options.onGranted(); }
  } else {
    if (options && options.onDenied) { options.onDenied(); }
    else { wx.showModal({ title: '鏉冮檺涓嶈冻', content: '鎮ㄦ病鏈夌鐞嗘娲诲姩鐨勬潈闄?, showCancel: false, success: function() { wx.navigateBack(); } }); }
  }
}
module.exports = { adminGuard: adminGuard };