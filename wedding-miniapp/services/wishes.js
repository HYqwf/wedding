/**
 * 绁濈鏈嶅姟
 */
var request = require('../utils/request');
var wishesService = {
  getWishes: function(activityId, page) { return request.get('/wishes/list', { activityId: activityId, page: page || 1 }); },
  sendWish: function(activityId, content) { return request.post('/wishes/send', { activityId: activityId, content: content }); },
  likeWish: function(wishId) { return request.post('/wishes/like', { wishId: wishId }); },
};
module.exports = wishesService;