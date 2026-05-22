/**
 * 绠＄悊鍛樻湇鍔? */
var request = require('../utils/request');
var adminService = {
  getActivityOverview: function(activityId) { return request.get('/admin/activities/' + activityId + '/overview'); },
  getOnlineCount: function(activityId) { return request.get('/admin/activities/' + activityId + '/online'); },
  updateActivity: function(activityId, data) { return request.put('/admin/activities/' + activityId, data); },
  getActivityStatus: function(activityId) { return request.get('/admin/activities/' + activityId + '/status'); },
  switchPhase: function(activityId, phase) { return request.post('/admin/activities/' + activityId + '/switch-phase', { phase: phase }); },
};
module.exports = adminService;