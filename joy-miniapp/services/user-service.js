/**
 * 用户服务 - 个人中心相关API
 * 包含：资料修改、收藏管理、浏览记录、活动记录
 */

var request = require('../utils/request');

/**
 * 更新昵称
 */
var updateNickname = function(nickName) {
  return request.post('/user/update-nickname', { nickName: nickName });
};

/**
 * 同步微信头像（将本地临时路径上传到服务器）
 */
var syncAvatar = function(avatarTempPath) {
  return new Promise(function(resolve, reject) {
    wx.uploadFile({
      url: request.getBaseUrl() + '/user/sync-avatar',
      filePath: avatarTempPath,
      name: 'avatar',
      header: {
        'Authorization': 'Bearer ' + request.getToken(),
      },
      success: function(res) {
        if (res.statusCode === 200) {
          try {
            resolve(JSON.parse(res.data));
          } catch (e) {
            reject(e);
          }
        } else {
          reject({ message: '上传失败', statusCode: res.statusCode });
        }
      },
      fail: function(err) {
        reject(err);
      },
    });
  });
};

/**
 * 绑定/换绑手机号
 */
var bindPhone = function(code, encryptedData, iv) {
  return request.post('/user/bind-phone', {
    code: code,
    encryptedData: encryptedData,
    iv: iv,
  });
};

/**
 * 获取我的收藏列表（照片+祝福）
 */
var getMyCollections = function(page, pageSize) {
  return request.get('/user/collections', {
    page: page || 1,
    pageSize: pageSize || 20,
  });
};

/**
 * 取消收藏
 */
var removeCollection = function(id, type) {
  return request.post('/user/remove-collection', {
    id: id,
    type: type, // 'photo' | 'wish'
  });
};

/**
 * 获取浏览记录
 */
var getBrowseHistory = function(page, pageSize) {
  return request.get('/user/browse-history', {
    page: page || 1,
    pageSize: pageSize || 20,
  });
};

/**
 * 清空浏览记录
 */
var clearBrowseHistory = function() {
  return request.post('/user/clear-browse-history');
};

/**
 * 获取我参与的活动列表
 */
var getMyActivities = function() {
  return request.get('/user/my-activities');
};

/**
 * 获取个人统计数据
 */
var getMyStats = function(activityId) {
  return request.get('/user/my-stats', {
    activityId: activityId,
  });
};

/**
 * 获取用户资料详情（含手机号）
 */
var getUserProfile = function() {
  return request.get('/user/profile');
};

module.exports = {
  updateNickname: updateNickname,
  syncAvatar: syncAvatar,
  bindPhone: bindPhone,
  getMyCollections: getMyCollections,
  removeCollection: removeCollection,
  getBrowseHistory: getBrowseHistory,
  clearBrowseHistory: clearBrowseHistory,
  getMyActivities: getMyActivities,
  getMyStats: getMyStats,
  getUserProfile: getUserProfile,
};
