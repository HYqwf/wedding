/**
 * 统一网络请求封装
 * - 自动携带 token
 * - 统一错误处理
 * - 401 自动刷新 token
 * - 请求重试
 */

const BASE_URL = 'https://api.weddingjoy.com/v1';
const TOKEN_KEY = 'access_token';
const REFRESH_TOKEN_KEY = 'refresh_token';

/**
 * 发起请求
 * @param {Object} options - 请求配置
 * @param {string} options.url - 接口路径（不含域名）
 * @param {string} options.method - 请求方法
 * @param {Object} options.data - 请求数据
 * @param {Object} options.header - 额外请求头
 * @param {boolean} options.auth - 是否需要鉴权（默认 true）
 * @param {number} options.timeout - 超时时间（默认 15000ms）
 * @param {number} options.retry - 重试次数（默认 0）
 * @returns {Promise<Object>} 响应数据
 */
const request = (options) => {
  return new Promise((resolve, reject) => {
    const token = wx.getStorageSync(TOKEN_KEY);
    const {
      url,
      method = 'GET',
      data = {},
      header = {},
      auth = true,
      timeout = 15000,
      retry = 0,
    } = options;

    const headers = {
      'Content-Type': 'application/json',
      ...header,
    };

    if (auth && token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    wx.request({
      url: `${BASE_URL}${url}`,
      method,
      data,
      header: headers,
      timeout,
      success: (res) => {
        // 业务状态码判断
        if (res.statusCode === 200) {
          const { code, data, message } = res.data;
          if (code === 0) {
            resolve(data);
          } else if (code === 401) {
            // Token 过期，尝试刷新
            refreshTokenAndRetry(options).then(resolve).catch(reject);
          } else {
            reject({ code, message: message || '请求失败' });
          }
        } else if (res.statusCode === 401) {
          refreshTokenAndRetry(options).then(resolve).catch(reject);
        } else if (res.statusCode === 429) {
          wx.showToast({ title: '操作太频繁，请稍后再试', icon: 'none' });
          reject({ code: 429, message: '请求过于频繁' });
        } else {
          reject({
            code: res.statusCode,
            message: res.data?.message || `请求失败 (${res.statusCode})`,
          });
        }
      },
      fail: (err) => {
        if (retry > 0) {
          setTimeout(() => {
            request({ ...options, retry: retry - 1 }).then(resolve).catch(reject);
          }, 1000);
        } else {
          reject({ code: -1, message: '网络连接失败，请检查网络', detail: err });
        }
      },
    });
  });
};

/**
 * 刷新 token 并重试请求
 */
const refreshTokenAndRetry = async (originalOptions) => {
  const refreshToken = wx.getStorageSync(REFRESH_TOKEN_KEY);
  if (!refreshToken) {
    // 无 refresh token，跳转登录
    throw { code: 401, message: '请重新登录' };
  }

  try {
    const res = await rawRequest({
      url: '/auth/refresh',
      method: 'POST',
      data: { refreshToken },
      auth: false,
    });

    wx.setStorageSync(TOKEN_KEY, res.accessToken);
    wx.setStorageSync(REFRESH_TOKEN_KEY, res.refreshToken);

    // 用新 token 重试原请求
    return request(originalOptions);
  } catch (err) {
    // 刷新失败，清除登录态
    wx.removeStorageSync(TOKEN_KEY);
    wx.removeStorageSync(REFRESH_TOKEN_KEY);
    throw { code: 401, message: '登录已过期，请重新进入' };
  }
};

/**
 * 不经过拦截器的原始请求（用于 token 刷新等场景）
 */
const rawRequest = (options) => {
  return new Promise((resolve, reject) => {
    wx.request({
      url: `${BASE_URL}${options.url}`,
      method: options.method || 'GET',
      data: options.data || {},
      header: {
        'Content-Type': 'application/json',
        ...options.header,
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.code === 0) {
          resolve(res.data.data);
        } else {
          reject(res.data);
        }
      },
      fail: reject,
    });
  });
};

/**
 * 上传文件（图片）
 * @param {string} filePath - 本地文件路径
 * @param {Object} formData - 额外表单数据
 * @returns {Promise<Object>} 上传结果
 */
const uploadFile = (filePath, formData = {}) => {
  return new Promise((resolve, reject) => {
    const token = wx.getStorageSync(TOKEN_KEY);
    wx.uploadFile({
      url: `${BASE_URL}/upload/image`,
      filePath,
      name: 'file',
      formData,
      header: {
        'Authorization': token ? `Bearer ${token}` : '',
      },
      success: (res) => {
        try {
          const data = JSON.parse(res.data);
          if (data.code === 0) {
            resolve(data.data);
          } else {
            reject({ code: data.code, message: data.message });
          }
        } catch (e) {
          reject({ code: -1, message: '上传结果解析失败' });
        }
      },
      fail: (err) => {
        reject({ code: -1, message: '图片上传失败', detail: err });
      },
    });
  });
};

// ========== 便捷方法 ==========

const get = (url, data, options = {}) =>
  request({ url, method: 'GET', data, ...options });

const post = (url, data, options = {}) =>
  request({ url, method: 'POST', data, ...options });

const put = (url, data, options = {}) =>
  request({ url, method: 'PUT', data, ...options });

const del = (url, data, options = {}) =>
  request({ url, method: 'DELETE', data, ...options });

module.exports = {
  request,
  uploadFile,
  get,
  post,
  put,
  del,
};
