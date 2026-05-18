/**
 * 祝福墙服务
 */
const { get, post } = require('../utils/request');

/**
 * 发送祝福
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {string} params.content - 祝福文字
 * @param {string} params.imageId - 图片ID（可选）
 * @param {string} params.nickName - 昵称
 */
const sendWish = (params) => post('/wishes', params);

/**
 * 获取祝福列表
 * @param {string} weddingId
 * @param {number} page
 * @param {number} pageSize
 */
const getWishList = (weddingId, page = 1, pageSize = 20) =>
  get('/wishes', { weddingId, page, pageSize });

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
