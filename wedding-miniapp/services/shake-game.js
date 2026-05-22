/**
 * 鎽囦竴鎽囨父鎴忔湇鍔? */
var request = require('../utils/request');
var shakeGameService = {
  createGame: function(activityId, params) { return request.post('/shake-game/create', { activityId: activityId, duration: params.duration || 30 }); },
  joinGame: function(gameId, userId) { return request.post('/shake-game/join', { gameId: gameId, userId: userId }); },
  reportShake: function(gameId, count) { return request.post('/shake-game/report', { gameId: gameId, count: count }); },
  getRanking: function(gameId) { return request.get('/shake-game/ranking', { gameId: gameId }); },
};
module.exports = shakeGameService;