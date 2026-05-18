/**
 * 通用工具函数
 */

/**
 * 防抖函数
 * @param {Function} fn - 要防抖的函数
 * @param {number} delay - 延迟时间(ms)
 * @returns {Function}
 */
const debounce = (fn, delay = 300) => {
  let timer = null;
  return function (...args) {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => fn.apply(this, args), delay);
  };
};

/**
 * 节流函数
 * @param {Function} fn - 要节流的函数
 * @param {number} interval - 间隔时间(ms)
 * @returns {Function}
 */
const throttle = (fn, interval = 200) => {
  let lastTime = 0;
  return function (...args) {
    const now = Date.now();
    if (now - lastTime >= interval) {
      lastTime = now;
      fn.apply(this, args);
    }
  };
};

/**
 * 格式化时间
 * @param {Date|string|number} date - 日期
 * @param {string} format - 格式模板（如 'YYYY-MM-DD HH:mm'）
 * @returns {string}
 */
const formatTime = (date, format = 'YYYY-MM-DD HH:mm') => {
  const d = new Date(date);
  const pad = (n) => String(n).padStart(2, '0');

  const tokens = {
    'YYYY': d.getFullYear(),
    'MM': pad(d.getMonth() + 1),
    'DD': pad(d.getDate()),
    'HH': pad(d.getHours()),
    'mm': pad(d.getMinutes()),
    'ss': pad(d.getSeconds()),
  };

  return format.replace(/YYYY|MM|DD|HH|mm|ss/g, (match) => tokens[match]);
};

/**
 * 相对时间（如 "3分钟前"）
 * @param {Date|string|number} date - 日期
 * @returns {string}
 */
const timeAgo = (date) => {
  const now = Date.now();
  const past = new Date(date).getTime();
  const diff = now - past;

  if (diff < 60000) return '刚刚';
  if (diff < 3600000) return `${Math.floor(diff / 60000)}分钟前`;
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}小时前`;
  if (diff < 604800000) return `${Math.floor(diff / 86400000)}天前`;
  return formatTime(date, 'MM-DD HH:mm');
};

/**
 * 显示 Toast 提示
 * @param {string} title - 提示文字
 * @param {string} icon - 图标类型
 */
const showToast = (title, icon = 'none') => {
  wx.showToast({ title, icon, duration: 2000 });
};

/**
 * 显示 loading
 * @param {string} title - 提示文字
 */
const showLoading = (title = '加载中...') => {
  wx.showLoading({ title, mask: true });
};

const hideLoading = () => wx.hideLoading();

/**
 * 生成唯一 ID
 * @returns {string}
 */
const genId = () => {
  return `${Date.now()}_${Math.random().toString(36).slice(2, 8)}`;
};

/**
 * 手机号脱敏
 * @param {string} phone - 手机号
 * @returns {string}
 */
const maskPhone = (phone) => {
  if (!phone || phone.length !== 11) return phone;
  return `${phone.slice(0, 3)}****${phone.slice(7)}`;
};

module.exports = {
  debounce,
  throttle,
  formatTime,
  timeAgo,
  showToast,
  showLoading,
  hideLoading,
  genId,
  maskPhone,
};
