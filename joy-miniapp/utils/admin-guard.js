/**
 * 管理员权限守卫
 * 统一校验管理员身份，保护管理端页面
 */
const { get } = require('./request');

const ADMIN_KEY = 'is_admin';

/**
 * 检查本地缓存的管理员标识
 * @returns {boolean}
 */
const isAdminCached = () => {
  return wx.getStorageSync(ADMIN_KEY) === true;
};

/**
 * 设置管理员标识
 * @param {boolean} val
 */
const setAdminFlag = (val) => {
  wx.setStorageSync(ADMIN_KEY, !!val);
};

/**
 * 向后端验证管理员身份
 * @param {string} activityId
 * @returns {Promise<boolean>}
 */
const verifyAdmin = async (activityId) => {
  try {
    const { isAdmin } = await get('/admin/verify', { activityId });
    setAdminFlag(isAdmin);
    return !!isAdmin;
  } catch (err) {
    return false;
  }
};

/**
 * 管理员权限守卫 — 在 Page.onLoad 中调用
 *
 * 用法：
 *   onLoad(options) {
 *     adminGuard(this).then(() => { ... });
 *   }
 *
 * 行为：
 *  1. 先查本地缓存，命中则立即放行
 *  2. 未命中则向后端 /admin/verify 校验
 *  3. 校验失败 → 显示无权限提示 → 自动返回上一页
 *  4. 校验成功 → 标记缓存 → 返回 true
 *
 * @param {Object} pageInstance - 当前 Page 的 this
 * @param {Object} [options] - 可选配置
 * @param {string} [options.activityId] - 指定 activityId，默认取 app.globalData
 * @param {Function} [options.onGranted] - 权限通过回调
 * @param {Function} [options.onDenied] - 权限拒绝回调（不传则默认弹 Toast + 返回）
 * @returns {Promise<boolean>}
 */
const adminGuard = (pageInstance, options = {}) => {
  const app = getApp();
  const activityId = options.activityId || app.globalData.activityId;

  return new Promise((resolve) => {
    // 快速路径：本地缓存
    if (isAdminCached()) {
      if (options.onGranted) options.onGranted();
      resolve(true);
      return;
    }

    // 慢路径：后端校验
    pageInstance.setData({ loading: true });

    verifyAdmin(activityId).then((granted) => {
      pageInstance.setData({ loading: false });

      if (granted) {
        if (options.onGranted) options.onGranted();
        resolve(true);
      } else {
        if (options.onDenied) {
          options.onDenied();
        } else {
          wx.showToast({ title: '无管理员权限', icon: 'none' });
          setTimeout(() => {
            wx.navigateBack({ delta: 1, fail: () => wx.switchTab({ url: '/pages/home/home' }) });
          }, 1500);
        }
        resolve(false);
      }
    });
  });
};

module.exports = {
  adminGuard,
  isAdminCached,
  verifyAdmin,
  setAdminFlag,
};
