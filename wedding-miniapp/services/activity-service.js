/**
 * 娲诲姩鏈嶅姟
 */
var request = require('../utils/request');
var activityService = {
  getActivityInfo: function(activityId) { return request.get('/activity/info', { activityId: activityId }); },
  joinActivity: function(activityId, params) { return request.post('/activity/join', { activityId: activityId, nickname: params.nickname || '', phone: params.phone || '' }); },
  getActivityStats: function(activityId) { return request.get('/activity/stats', { activityId: activityId }); },
  getPublicActivities: function(page, pageSize) { return request.get('/activity/public-list', { page: page || 1, pageSize: pageSize || 10 }); },
};
module.exports = activityService;