/**
 * 后台管理服务
 * 所有管理端 API 接口封装
 */
const { get, post, put, del } = require('../../utils/request');

/* ========== 婚礼概览 ========== */

/**
 * 获取婚礼概览统计
 * @param {string} weddingId
 * @returns {Promise<Object>} { totalGuests, checkedIn, wishCount, photoCount, gamePlayed }
 */
const getWeddingOverview = (weddingId) =>
  get('/admin/overview', { weddingId });

/**
 * 获取实时在线人数
 * @param {string} weddingId
 */
const getOnlineCount = (weddingId) =>
  get('/admin/online-count', { weddingId });

/**
 * 更新婚礼信息
 * @param {string} weddingId
 * @param {Object} data - 婚礼信息
 */
const updateWedding = (weddingId, data) =>
  put(`/admin/weddings/${weddingId}`, data);

/* ========== 签到管理 ========== */

/**
 * 获取签到列表（管理端，含分页和筛选）
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {number} params.page
 * @param {number} params.pageSize
 * @param {string} params.keyword - 搜索关键词（可选）
 * @param {string} params.status - 筛选状态: all/checked/unchecked（可选）
 */
const getCheckinList = (params) =>
  get('/admin/checkin/list', params);

/**
 * 获取签到详细统计
 * @param {string} weddingId
 * @returns {Promise<Object>} { total, checked, unchecked, byTable, timeline }
 */
const getCheckinDetail = (weddingId) =>
  get('/admin/checkin/detail', { weddingId });

/**
 * 手动签到（管理员操作）
 * @param {string} guestId
 */
const manualCheckin = (guestId) =>
  post(`/admin/checkin/manual`, { guestId });

/**
 * 取消签到
 * @param {string} guestId
 */
const cancelCheckin = (guestId) =>
  post(`/admin/checkin/cancel`, { guestId });

/**
 * 导出签到列表
 * @param {string} weddingId
 */
const exportCheckin = (weddingId) =>
  get('/admin/checkin/export', { weddingId });

/* ========== 祝福管理 ========== */

/**
 * 获取祝福列表（管理端）
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {number} params.page
 * @param {number} params.pageSize
 * @param {string} params.keyword - 搜索关键词
 * @param {string} params.status - all/pending/approved/rejected
 */
const getWishList = (params) =>
  get('/admin/wishes/list', params);

/**
 * 审核祝福
 * @param {string} wishId
 * @param {string} action - 'approve' | 'reject'
 * @param {string} reason - 拒绝原因（可选）
 */
const reviewWish = (wishId, action, reason) =>
  post(`/admin/wishes/${wishId}/review`, { action, reason });

/**
 * 删除祝福
 * @param {string} wishId
 */
const deleteWish = (wishId) =>
  del(`/admin/wishes/${wishId}`);

/**
 * 批量审核祝福
 * @param {string[]} wishIds
 * @param {string} action - 'approve' | 'reject'
 */
const batchReviewWishes = (wishIds, action) =>
  post('/admin/wishes/batch-review', { wishIds, action });

/* ========== 照片管理 ========== */

/**
 * 获取照片列表（管理端）
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {number} params.page
 * @param {number} params.pageSize
 * @param {string} params.status - all/pending/approved/rejected
 */
const getPhotoList = (params) =>
  get('/admin/photos/list', params);

/**
 * 审核照片
 * @param {string} photoId
 * @param {string} action - 'approve' | 'reject'
 */
const reviewPhoto = (photoId, action) =>
  post(`/admin/photos/${photoId}/review`, { action });

/**
 * 删除照片
 * @param {string} photoId
 */
const deletePhoto = (photoId) =>
  del(`/admin/photos/${photoId}`);

/**
 * 设置照片为精选
 * @param {string} photoId
 */
const setPhotoFeatured = (photoId) =>
  post(`/admin/photos/${photoId}/featured`);

/**
 * 取消照片精选
 * @param {string} photoId
 */
const unsetPhotoFeatured = (photoId) =>
  post(`/admin/photos/${photoId}/unfeatured`);

/* ========== 摇一摇游戏管理 ========== */

/**
 * 获取游戏状态（管理端）
 * @param {string} weddingId
 * @returns {Promise<Object>} { status, currentGame, history, settings }
 */
const getGameManageStatus = (weddingId) =>
  get('/admin/shake/status', { weddingId });

/**
 * 创建新游戏
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {number} params.duration - 游戏时长（秒）
 * @param {number} params.maxPlayers - 最大参与人数
 */
const createGame = (params) =>
  post('/admin/shake/create', params);

/**
 * 开始倒计时
 * @param {string} gameId
 */
const startCountdown = (gameId) =>
  post(`/admin/shake/${gameId}/countdown`);

/**
 * 开始游戏
 * @param {string} gameId
 */
const startGame = (gameId) =>
  post(`/admin/shake/${gameId}/start`);

/**
 * 结束游戏
 * @param {string} gameId
 */
const endGame = (gameId) =>
  post(`/admin/shake/${gameId}/end`);

/**
 * 获取游戏排行榜（管理端）
 * @param {string} gameId
 */
const getGameRanking = (gameId) =>
  get(`/admin/shake/${gameId}/ranking`);

/**
 * 获取游戏历史记录
 * @param {string} weddingId
 */
const getGameHistory = (weddingId) =>
  get('/admin/shake/history', { weddingId });

/**
 * 更新游戏配置
 * @param {string} weddingId
 * @param {Object} config - 游戏配置
 */
const updateGameConfig = (weddingId, config) =>
  put(`/admin/shake/config`, { weddingId, ...config });

/* ========== 来宾名单管理 ========== */

/**
 * 获取来宾名单（管理端）
 * @param {Object} params
 * @param {string} params.weddingId
 * @param {number} params.page
 * @param {number} params.pageSize
 * @param {string} params.keyword - 搜索关键词（姓名/手机号）
 * @param {string} params.group - 按分组筛选（可选）
 */
const getGuestList = (params) =>
  get('/admin/guests/list', params);

/**
 * 获取来宾分组列表
 * @param {string} weddingId
 * @returns {Promise<Array>} [{ id, name, count }]
 */
const getGuestGroups = (weddingId) =>
  get('/admin/guests/groups', { weddingId });

/**
 * 添加来宾
 * @param {Object} data
 * @param {string} data.weddingId
 * @param {string} data.name
 * @param {string} data.phone
 * @param {string} data.tableName
 * @param {string} data.group
 */
const addGuest = (data) =>
  post('/admin/guests/add', data);

/**
 * 编辑来宾信息
 * @param {string} guestId
 * @param {Object} data
 */
const editGuest = (guestId, data) =>
  put(`/admin/guests/${guestId}`, data);

/**
 * 删除来宾
 * @param {string} guestId
 */
const deleteGuest = (guestId) =>
  del(`/admin/guests/${guestId}`);

/**
 * 批量导入来宾
 * @param {string} weddingId
 * @param {Array} guests - 来宾列表
 */
const importGuests = (weddingId, guests) =>
  post('/admin/guests/import', { weddingId, guests });

/* ========== 主持人控制 ========== */

/**
 * 获取婚礼流程状态
 * @param {string} weddingId
 * @returns {Promise<Object>} { status, currentPhase, timeline }
 */
const getWeddingStatus = (weddingId) =>
  get('/admin/host/status', { weddingId });

/**
 * 切换婚礼阶段
 * @param {string} weddingId
 * @param {string} phase - preparing | ceremony | banquet | ended
 */
const switchPhase = (weddingId, phase) =>
  post('/admin/host/switch-phase', { weddingId, phase });

/**
 * 推送祝福到大屏（弹幕模式）
 * @param {string} weddingId
 * @param {string} mode - waterfall | marquee | spotlight
 */
const setWishDisplay = (weddingId, mode) =>
  post('/admin/host/wish-display', { weddingId, mode });

/**
 * 推送照片到大屏
 * @param {string} weddingId
 * @param {string} photoId - 指定照片 ID，不传则自动轮播
 */
const pushPhotoToScreen = (weddingId, photoId) =>
  post('/admin/host/photo-push', { weddingId, photoId });

/**
 * 获取实时看板数据
 * @param {string} weddingId
 * @returns {Promise<Object>} { onlineCount, checkedIn, checkinRate, recentActivities }
 */
const getLiveDashboard = (weddingId) =>
  get('/admin/host/dashboard', { weddingId });

module.exports = {
  // 概览
  getWeddingOverview,
  getOnlineCount,
  updateWedding,
  // 签到
  getCheckinList,
  getCheckinDetail,
  manualCheckin,
  cancelCheckin,
  exportCheckin,
  // 祝福
  getWishList,
  reviewWish,
  deleteWish,
  batchReviewWishes,
  // 照片
  getPhotoList,
  reviewPhoto,
  deletePhoto,
  setPhotoFeatured,
  unsetPhotoFeatured,
  // 游戏
  getGameManageStatus,
  createGame,
  startCountdown,
  startGame,
  endGame,
  getGameRanking,
  getGameHistory,
  updateGameConfig,
  // 来宾
  getGuestList,
  getGuestGroups,
  addGuest,
  editGuest,
  deleteGuest,
  importGuests,
  // 主持人
  getWeddingStatus,
  switchPhase,
  setWishDisplay,
  pushPhotoToScreen,
  getLiveDashboard,
};
