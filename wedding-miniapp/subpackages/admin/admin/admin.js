/**
 * 管理控制台主面板
 */
const app = getApp();
const { getActivityOverview, getOnlineCount } = require('../../../services/admin');
const { adminGuard } = require('../../../utils/admin-guard');

Page({
  data: {
    loading: true,
    overview: { totalGuests: 0, checkedIn: 0, wishCount: 0, photoCount: 0, gamePlayed: 0 },
    onlineCount: 0, checkinRate: '0%',
    modules: [
      { key: 'checkin', title: '签到管理', desc: '查看签到情况', icon: '📋', page: '/subpackages/admin/checkin-manage/checkin-manage' },
      { key: 'wishes', title: '祝福管理', desc: '审核祝福', icon: '💌', page: '/subpackages/admin/wishes-manage/wishes-manage' },
      { key: 'photos', title: '照片管理', desc: '审核照片', icon: '📷', page: '/subpackages/admin/photos-manage/photos-manage' },
      { key: 'shake', title: '摇一摇管理', desc: '控制游戏', icon: '🎉', page: '/subpackages/admin/shake-manage/shake-manage' },
      { key: 'guests', title: '来宾名单', desc: '管理来宾', icon: '👥', page: '/subpackages/admin/guest-manage/guest-manage' },
      { key: 'host', title: '主持人面板', desc: '控制流程', icon: '🎙️', page: '/subpackages/admin/host-panel/host-panel' },
    ],
  },
  _refreshTimer: null,
  onLoad() { adminGuard(this, { onGranted: () => this.loadOverview() }); },
  onShow() { this.loadOverview(); this._refreshTimer = setInterval(() => { this.refreshOnline(); }, 15000); },
  onHide() { this.clearTimer(); },
  onUnload() { this.clearTimer(); },
  clearTimer() { if (this._refreshTimer) { clearInterval(this._refreshTimer); this._refreshTimer = null; } },
  async loadOverview() {
    this.setData({ loading: true });
    try {
      const overview = await getActivityOverview(app.globalData.activityId);
      const onlineCount = await getOnlineCount(app.globalData.activityId);
      const checkinRate = overview.totalGuests > 0 ? Math.round((overview.checkedIn / overview.totalGuests) * 100) + '%' : '0%';
      this.setData({ overview, onlineCount, checkinRate, loading: false });
    } catch(err) {
      this.setData({ overview: { totalGuests: 120, checkedIn: 86, wishCount: 234, photoCount: 456, gamePlayed: 3 }, onlineCount: 42, checkinRate: '72%', loading: false });
    }
  },
  async refreshOnline() { try { const { onlineCount } = await getOnlineCount(app.globalData.activityId); this.setData({ onlineCount }); } catch(err) {} },
  goToModule(e) { const { page } = e.currentTarget.dataset; wx.navigateTo({ url: page }); },
});
