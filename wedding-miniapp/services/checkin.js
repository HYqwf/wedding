/**
 * 签到服务
 */
const { get, post } = require('../utils/request');

/**
 * 来宾签到
 * @param {Object} params
 * @param {string} params.weddingId - 婚礼 ID
 * @param {string} params.name - 来宾姓名
 * @param {string} params.phone - 手机号（可选）
 */
const checkIn = (params) => post('/checkin', params);

/**
 * 搜索来宾（模糊匹配）
 * @param {string} weddingId - 婚礼 ID
 * @param {string} keyword - 搜索关键词
 */
const searchGuest = (weddingId, keyword) =>
  get('/guest/search', { weddingId, keyword });

/**
 * 获取签到统计
 * @param {string} weddingId
 */
const getCheckinStats = (weddingId) =>
  get('/checkin/stats', { weddingId });

/**
 * 获取已签到来宾列表
 * @param {string} weddingId
 * @param {number} page
 * @param {number} pageSize
 */
const getCheckedInList = (weddingId, page = 1, pageSize = 20) =>
  get('/checkin/list', { weddingId, page, pageSize });

module.exports = {
  checkIn,
  searchGuest,
  getCheckinStats,
  getCheckedInList,
};
