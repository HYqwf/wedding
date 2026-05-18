/**
 * 活动服务 - 活动/婚礼列表管理
 */

var request = require('../utils/request');

/**
 * 获取用户的活动列表
 */
var getMyActivities = function(page, pageSize) {
  return request.get('/activity/list', { page: page || 1, pageSize: pageSize || 20 });
};

/**
 * 获取婚礼基本信息
 */
var getWeddingInfo = function(weddingId) {
  return request.get('/wedding/info', { weddingId: weddingId });
};

/**
 * 获取来宾在某个婚礼中的信息
 */
var getGuestInfo = function(weddingId) {
  return request.get('/guest/info', { weddingId: weddingId });
};

/**
 * 获取用户在某个婚礼中的角色
 */
var getUserRole = function(weddingId) {
  return request.get('/activity/role', { weddingId: weddingId });
};

/**
 * 加入婚礼（宾客通过邀请码加入）
 */
var joinWedding = function(weddingId, inviteCode) {
  return request.post('/activity/join', { weddingId: weddingId, inviteCode: inviteCode });
};

/**
 * 申请成为管理员
 */
var requestAdmin = function(weddingId, reason) {
  return request.post('/activity/request-admin', { weddingId: weddingId, reason: reason });
};

/**
 * 获取婚礼统计数据
 */
var getWeddingStats = function(weddingId) {
  return request.get('/wedding/stats', { weddingId: weddingId });
};

module.exports = {
  getMyActivities: getMyActivities,
  getWeddingInfo: getWeddingInfo,
  getGuestInfo: getGuestInfo,
  getUserRole: getUserRole,
  joinWedding: joinWedding,
  requestAdmin: requestAdmin,
  getWeddingStats: getWeddingStats,
};
