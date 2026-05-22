/**
 * 照片墙服务
 */
const { get, post } = require('../utils/request');
const { uploadFile } = require('../utils/request');

/**
 * 上传照片
 * @param {string} filePath - 本地文件路径
 * @param {Object} params
 * @param {string} params.activityId
 * @param {string} params.description - 描述（可选）
 */
const uploadPhoto = (filePath, params) =>
  uploadFile(filePath, params);

/**
 * 获取照片列表
 * @param {string} activityId
 * @param {number} page
 * @param {number} pageSize
 */
const getPhotoList = (activityId, page = 1, pageSize = 20) =>
  get('/photos', { activityId, page, pageSize });

/**
 * 给照片点赞
 * @param {string} photoId
 */
const likePhoto = (photoId) => post(`/photos/${photoId}/like`);

/**
 * 获取照片统计
 * @param {string} activityId
 */
const getPhotoStats = (activityId) =>
  get('/photos/stats', { activityId });

module.exports = {
  uploadPhoto,
  getPhotoList,
  likePhoto,
  getPhotoStats,
};
