/**
 * 璁垮鏈嶅姟
 */
var request = require('../utils/request');
var visitorService = {
  getPublicActivities: function(page, pageSize) { return request.get('/visitor/public-activities', { page: page || 1, pageSize: pageSize || 10 }); },
  getActivityPublicInfo: function(activityId) { return request.get('/visitor/activity-info', { activityId: activityId }); },
};
module.exports = visitorService;