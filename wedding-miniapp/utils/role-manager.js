/**
 * 瑙掕壊绠＄悊鍣? */
var app = getApp();
var roleManager = {
  setActiveActivity: function(activityId, role) { app.globalData.activeActivityId = activityId; app.globalData.activeRole = role; },
  getActiveRole: function() { return app.globalData.activeRole || 'visitor'; },
  getActiveActivityId: function() { return app.globalData.activeActivityId || ''; },
  getRoleInfo: function(role) {
    var roleMap = { guest: { label: '鏉ュ', color: '#D4537E' }, admin: { label: '绠＄悊鍛?, color: '#185FA5' }, host: { label: '涓绘寔浜?, color: '#0F6E56' }, visitor: { label: '璁垮', color: '#999' } };
    return roleMap[role] || roleMap.visitor;
  },
  enterVisitorMode: function(activityId) { this.setActiveActivity(activityId, 'visitor'); },
  enterGuestMode: function(activityId) { this.setActiveActivity(activityId, 'guest'); },
  enterAdminMode: function(activityId) { this.setActiveActivity(activityId, 'admin'); },
  clearActiveContext: function() { app.globalData.activeActivityId = ''; app.globalData.activeRole = ''; },
  canAccess: function(moduleId) { return this.getActiveRole() !== 'visitor'; },
};
module.exports = roleManager;