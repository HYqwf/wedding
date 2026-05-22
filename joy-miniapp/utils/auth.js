/**
 * 登录鉴权模块
 * 微信小程序登录流程：wx.login -> 发送 code 到后端 -> 换取 openid + token
 */

const { post } = require('./request');

const TOKEN_KEY = 'access_token';
const REFRESH_TOKEN_KEY = 'refresh_token';
const USER_INFO_KEY = 'user_info';

/**
 * 微信静默登录
 * @returns {Promise<Object>} 用户信息 { openid, nickName, avatarUrl }
 */
const login = () => {
  return new Promise((resolve, reject) => {
    wx.login({
      success: async (loginRes) => {
        if (!loginRes.code) {
          reject({ code: -1, message: '获取微信登录凭证失败' });
          return;
        }

        try {
          const data = await post('/auth/wx-login', {
            code: loginRes.code,
          });

          // 存储 token
          wx.setStorageSync(TOKEN_KEY, data.accessToken);
          wx.setStorageSync(REFRESH_TOKEN_KEY, data.refreshToken);

          // 存储用户信息
          const userInfo = {
            openid: data.openid,
            nickName: data.nickName || '来宾',
            avatarUrl: data.avatarUrl || '',
          };
          wx.setStorageSync(USER_INFO_KEY, userInfo);

          resolve(userInfo);
        } catch (err) {
          reject(err);
        }
      },
      fail: (err) => {
        reject({ code: -1, message: '微信登录接口调用失败', detail: err });
      },
    });
  });
};

/**
 * 检查是否已登录
 * @returns {boolean}
 */
const isLoggedIn = () => {
  return !!wx.getStorageSync(TOKEN_KEY);
};

/**
 * 获取本地存储的 token
 * @returns {string}
 */
const getToken = () => {
  return wx.getStorageSync(TOKEN_KEY);
};

/**
 * 获取本地用户信息
 * @returns {Object|null}
 */
const getUserInfo = () => {
  return wx.getStorageSync(USER_INFO_KEY) || null;
};

/**
 * 保存用户信息到本地存储
 * @param {Object} userInfo - { openid, nickName, avatarUrl }
 */
const saveUserInfo = (userInfo) => {
  wx.setStorageSync(USER_INFO_KEY, userInfo);
  // 同时写入一个 token 标记（mock 模式）
  if (!wx.getStorageSync(TOKEN_KEY)) {
    wx.setStorageSync(TOKEN_KEY, 'mock_token_' + Date.now());
  }
};

/**
 * 检查是否首次使用（未完成授权）
 * @returns {boolean}
 */
const isFirstTimeUser = () => {
  var userInfo = wx.getStorageSync(USER_INFO_KEY);
  return !userInfo || !userInfo.nickName || !userInfo.avatarUrl;
};

/**
 * 退出登录
 */
const logout = () => {
  wx.removeStorageSync(TOKEN_KEY);
  wx.removeStorageSync(REFRESH_TOKEN_KEY);
  wx.removeStorageSync(USER_INFO_KEY);
};

/**
 * 获取来宾信息
 * @param {string} activityId - 活动 ID
 * @returns {Promise<Object>} 来宾信息
 */
const getGuestInfo = (activityId) => {
  return post('/guest/info', { activityId });
};

module.exports = {
  login,
  isLoggedIn,
  getToken,
  getUserInfo,
  saveUserInfo,
  isFirstTimeUser,
  logout,
  getGuestInfo,
};
