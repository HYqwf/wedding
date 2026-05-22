/**
 * 祝福墙服务
 */
const { get, post } = require('../utils/request');

/**
 * 发送祝福
 * @param {Object} params
 * @param {string} params.activityId
 * @param {string} params.content - 祝福文字
 * @param {string} params.imageId - 图片ID（可选）
 * @param {string} params.nickName - 昵称
 */
const sendWish = (params) => post('/wishes', params);

/**
 * 获取祝福列表
 * @param {string} activityId
 * @param {number} page
 * @param {number} pageSize
 */
const getWishList = (activityId, page = 1, pageSize = 20) =>
  get('/wishes', { activityId, page, pageSize });

/**
 * 给祝福点赞
 * @param {string} wishId - 祝福 ID
 */
const likeWish = (wishId) => post(`/wishes/${wishId}/like`);

module.exports = {
  sendWish,
  getWishList,
  likeWish,
};
