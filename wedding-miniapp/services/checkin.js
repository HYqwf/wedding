/**
 * 绛惧埌鏈嶅姟
 */
var request = require('../utils/request');
var checkinService = {
  checkIn: function(activityId, params) { return request.post('/checkin/do', { activityId: activityId, nickname: params.nickname || '', seat: params.seat || '' }); },
  getCheckinStatus: function(activityId, userId) { return request.get('/checkin/status', { activityId: activityId, userId: userId }); },
  getCheckinList: function(activityId, page) { return request.get('/admin/activities/' + activityId + '/checkin-list', { page: page || 1 }); },
};
module.exports = checkinService;