/**
 * 摇一摇游戏服务
 * 竞速 + 排行榜
 */
const { get, post } = require('../utils/request');
const wsManager = require('../utils/websocket');

/**
 * 加入摇一摇游戏
 * @param {string} activityId
 * @returns {Promise<Object>} { roomId, gameId }
 */
const joinGame = (activityId) =>
  post('/shake/join', { activityId });

/**
 * 提交摇动次数（批量上报）
 * @param {string} gameId - 游戏 ID
 * @param {number} shakeCount - 累计摇动次数
 * @param {number} duration - 已用时间(ms)
 */
const submitScore = (gameId, shakeCount, duration) =>
  post(`/shake/${gameId}/score`, { shakeCount, duration });

/**
 * 获取排行榜
 * @param {string} gameId
 * @param {number} topN - 前N名
 */
const getRanking = (gameId, topN = 10) =>
  get(`/shake/${gameId}/ranking`, { topN });

/**
 * 获取游戏状态
 * @param {string} activityId
 */
const getGameStatus = (activityId) =>
  get('/shake/status', { activityId });

/**
 * 获取我的历史最佳成绩
 * @param {string} activityId
 */
const getMyBestScore = (activityId) =>
  get('/shake/my-best', { activityId });

module.exports = {
  joinGame,
  submitScore,
  getRanking,
  getGameStatus,
  getMyBestScore,
};
