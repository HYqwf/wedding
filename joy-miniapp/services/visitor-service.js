/**
 * 访客服务 - 访客浏览 + 数据留痕
 */

var request = require('../utils/request');

// ========== 数据留痕 ==========

/**
 * 记录访问（每次进入活动页面调用）
 */
var trackVisit = function(activityId) {
  return request.post('/visitor/track-visit', { activityId: activityId });
};

/**
 * 记录点赞行为
 */
var trackLike = function(targetId, targetType) {
  return request.post('/visitor/track-like', {
    targetId: targetId,
    targetType: targetType || 'photo',
  });
};

/**
 * 记录收藏行为
 */
var trackCollect = function(targetId) {
  return request.post('/visitor/track-collect', { targetId: targetId });
};

// ========== 访客内容获取 ==========

/**
 * 获取访客可见的照片列表
 */
var getVisitorPhotos = function(activityId, page, pageSize) {
  return request.get('/visitor/photos', {
    activityId: activityId,
    page: page || 1,
    pageSize: pageSize || 20,
  });
};

/**
 * 获取访客可见的祝福列表
 */
var getVisitorWishes = function(activityId, page, pageSize) {
  return request.get('/visitor/wishes', {
    activityId: activityId,
    page: page || 1,
    pageSize: pageSize || 20,
  });
};

/**
 * 访客点赞照片
 */
var likePhoto = function(photoId, isLike) {
  return request.post('/visitor/photos/' + photoId + '/like', { isLike: isLike });
};

/**
 * 访客收藏照片
 */
var collectPhoto = function(photoId, isCollect) {
  return request.post('/visitor/photos/' + photoId + '/collect', { isCollect: isCollect });
};

/**
 * 访客点赞祝福
 */
var likeWish = function(wishId, isLike) {
  return request.post('/visitor/wishes/' + wishId + '/like', { isLike: isLike });
};

// ========== 所属者统计 ==========

/**
 * 获取访客统计数据（所属者视角）
 */
var getVisitorStats = function(activityId) {
  return request.get('/visitor/stats', { activityId: activityId });
};

/**
 * 获取公开活动列表（发现页）
 */
var getPublicActivities = function(page, pageSize) {
  return request.get('/visitor/public-activities', {
    page: page || 1,
    pageSize: pageSize || 20,
  });
};

module.exports = {
  trackVisit: trackVisit,
  trackLike: trackLike,
  trackCollect: trackCollect,
  getVisitorPhotos: getVisitorPhotos,
  getVisitorWishes: getVisitorWishes,
  likePhoto: likePhoto,
  collectPhoto: collectPhoto,
  likeWish: likeWish,
  getVisitorStats: getVisitorStats,
  getPublicActivities: getPublicActivities,
};
