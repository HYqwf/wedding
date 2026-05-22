/**
 * 缃戠粶璇锋眰灏佽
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
        success: function(res) { if (res.statusCode >= 200 && res.statusCode < 300) { resolve(res.data); } else if (res.statusCode === 401) { wx.removeStorageSync('token'); wx.reLaunch({ url: '/pages/auth/auth' }); reject(new Error('鏈巿鏉?)); } else { reject(new Error(res.data.message || '璇锋眰澶辫触')); } },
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