/**
 * 鐢ㄦ埛鏈嶅姟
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