/**
 * 活动服务 - 活动列表管理
 */

var request = require('../utils/request');

/**
 * 获取用户的活动列表
 */
var getMyActivities = function(page, pageSize) {
  return request.get('/activity/list', { page: page || 1, pageSize: pageSize || 20 });
};

/**
 * 获取活动基本信息
 */
var getActivityInfo = function(activityId) {
  return request.get('/activity/info', { activityId: activityId });
};

/**
 * 获取来宾在某个活动中的信息
 */
var getGuestInfo = function(activityId) {
  return request.get('/guest/info', { activityId: activityId });
};

/**
 * 获取用户在某个活动中的角色
 */
var getUserRole = function(activityId) {
  return request.get('/activity/role', { activityId: activityId });
};

/**
 * 加入活动（宾客通过邀请码加入）
 */
var joinActivity = function(activityId, inviteCode) {
  return request.post('/activity/join', { activityId: activityId, inviteCode: inviteCode });
};

/**
 * 申请成为管理员
 */
var requestAdmin = function(activityId, reason) {
  return request.post('/activity/request-admin', { activityId: activityId, reason: reason });
};

/**
 * 获取活动统计数据
 */
var getActivityStats = function(activityId) {
  return request.get('/activity/stats', { activityId: activityId });
};

module.exports = {
  getMyActivities: getMyActivities,
  getActivityInfo: getActivityInfo,
  getGuestInfo: getGuestInfo,
  getUserRole: getUserRole,
  joinActivity: joinActivity,
  requestAdmin: requestAdmin,
  getActivityStats: getActivityStats,
};
