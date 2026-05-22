/**
 * 摇一摇游戏页
 */
var app = getApp();
var shakeGameService = require('../../services/shake-game');

Page({
  data: { activityId: '', gameId: '', score: 0, isPlaying: false, ranking: [], remainingTime: 0 },
  onLoad: function(options) { var activityId = options.activityId || app.globalData.activityId || ''; this.setData({ activityId: activityId }); },
  onStartGame: function() {
    var that = this;
    shakeGameService.createGame(this.data.activityId, { duration: 30 }).then(function(data) {
      that.setData({ gameId: data.gameId, isPlaying: true, score: 0, remainingTime: 30 }); that.startShakeListener(); that.startTimer();
    }).catch(function() { that.setData({ gameId: 'mock-game', isPlaying: true, score: 0, remainingTime: 30 }); that.startShakeListener(); that.startTimer(); });
  },
  startShakeListener: function() {
    var that = this;
    wx.onAccelerometerChange(function(res) {
      if (that.data.isPlaying) { var force = Math.sqrt(res.x*res.x + res.y*res.y + res.z*res.z); if (force > 1.5) { that.setData({ score: that.data.score + 1 }); } }
    });
  },
  startTimer: function() {
    var that = this;
    this._timer = setInterval(function() { var t = that.data.remainingTime - 1; if (t <= 0) { clearInterval(that._timer); that.endGame(); } that.setData({ remainingTime: t }); }, 1000);
  },
  endGame: function() { this.setData({ isPlaying: false }); wx.stopAccelerometer(); wx.showToast({ title: '游戏结束！得分: ' + this.data.score, icon: 'none' }); this.loadRanking(); },
  loadRanking: function() {
    var that = this;
    shakeGameService.getRanking(this.data.gameId).then(function(data) { that.setData({ ranking: data.list || [] }); }).catch(function() {
      that.setData({ ranking: [{ rank: 1, nickname: '小明', score: 156 }, { rank: 2, nickname: '小红', score: 132 }] });
    });
  },
  onUnload: function() { if (this._timer) { clearInterval(this._timer); } wx.stopAccelerometer(); },
  onShareAppMessage: function() { return { title: '摇一摇竞速 - JoyMoment', path: '/pages/shake-game/shake-game?activityId=' + this.data.activityId }; },
});
