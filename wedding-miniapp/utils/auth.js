/**
 * 鎺堟潈宸ュ叿
 */
var request = require('./request');
var auth = {
  login: function() {
    return new Promise(function(resolve, reject) {
      wx.login({ success: function(res) {
        if (res.code) { request.post('/auth/login', { code: res.code }).then(function(data) { wx.setStorageSync('token', data.token); wx.setStorageSync('userInfo', data.userInfo); resolve(data); }).catch(reject); }
        else { reject(new Error('寰俊鐧诲綍澶辫触')); }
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