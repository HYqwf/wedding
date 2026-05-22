/**
 * 鐓х墖鏈嶅姟
 */
var request = require('../utils/request');
var photosService = {
  getPhotos: function(activityId, page) { return request.get('/photos/list', { activityId: activityId, page: page || 1 }); },
  uploadPhoto: function(activityId, filePath) { return request.upload('/photos/upload', filePath, { activityId: activityId }); },
  likePhoto: function(photoId) { return request.post('/photos/like', { photoId: photoId }); },
};
module.exports = photosService;