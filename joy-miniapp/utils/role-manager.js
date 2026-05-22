/**
 * 多身份角色管理器
 * 管理当前活跃的活动上下文和用户身份
 */

const ROLE_TYPES = {
  GUEST: 'guest',       // 宾客 - 全部功能
  ADMIN: 'admin',       // 管理员 - 管理子包 + 宾客功能
  HOST: 'host',         // 主持人 - 主持面板
  VISITOR: 'visitor',   // 访客 - 仅浏览
};

/**
 * 各角色可访问的功能列表
 */
const ROLE_PERMISSIONS = {
  guest: ['checkin', 'wishes', 'photos', 'shake'],
  admin: ['checkin', 'wishes', 'photos', 'shake', 'admin'],
  host: ['host', 'wishes', 'photos'],
  visitor: ['browse', 'like', 'collect'],
};

/**
 * 设置当前活跃的活动 ID
 */
const setActiveActivity = (activityId) => {
  const app = getApp();
  app.globalData.activeActivityId = activityId;
};

/**
 * 设置当前活跃的角色
 */
const setActiveRole = (role) => {
  const app = getApp();
  app.globalData.activeRole = role;
};

/**
 * 获取当前活跃的活动 ID
 */
const getActiveActivityId = () => {
  try {
    return getApp().globalData.activeActivityId || '';
  } catch (e) {
    return '';
  }
};

/**
 * 获取当前活跃的角色
 */
const getActiveRole = () => {
  try {
    return getApp().globalData.activeRole || '';
  } catch (e) {
    return '';
  }
};

/**
 * 检查当前角色是否可以访问某功能
 * @param {string} feature - 功能名称 (checkin/wishes/photos/shake/admin/host/browse/like/collect)
 * @returns {boolean}
 */
const canAccess = (feature) => {
  const role = getActiveRole();
  return (ROLE_PERMISSIONS[role] || []).includes(feature);
};

/**
 * 获取角色中文名和图标
 */
const getRoleInfo = (role) => {
  var map = {
    guest: { label: '宾客', icon: '🎫', color: '#D4537E' },
    admin: { label: '管理员', icon: '🛡️', color: '#C9A96E' },
    host: { label: '主持人', icon: '🎙️', color: '#185FA5' },
    visitor: { label: '访客', icon: '👁️', color: '#888780' },
  };
  return map[role] || { label: '未知', icon: '❓', color: '#888780' };
};

/**
 * 清除当前活跃上下文（退出或切换时）
 */
const clearActiveContext = () => {
  const app = getApp();
  app.globalData.activeActivityId = '';
  app.globalData.activeRole = '';
  app.globalData.isVisitorMode = false;
};

/**
 * 进入访客模式
 */
const enterVisitorMode = (activityId) => {
  var app = getApp();
  app.globalData.activeActivityId = activityId || '';
  app.globalData.activeRole = 'visitor';
  app.globalData.isVisitorMode = true;
};

/**
 * 进入宾客模式
 */
const enterGuestMode = (activityId) => {
  var app = getApp();
  app.globalData.activeActivityId = activityId;
  app.globalData.activeRole = 'guest';
  app.globalData.isVisitorMode = false;
};

/**
 * 进入管理员模式
 */
const enterAdminMode = (activityId) => {
  var app = getApp();
  app.globalData.activeActivityId = activityId;
  app.globalData.activeRole = 'admin';
  app.globalData.isVisitorMode = false;
};

module.exports = {
  ROLE_TYPES,
  ROLE_PERMISSIONS,
  setActiveActivity,
  setActiveRole,
  getActiveActivityId,
  getActiveRole,
  canAccess,
  getRoleInfo,
  clearActiveContext,
  enterVisitorMode,
  enterGuestMode,
  enterAdminMode,
};
