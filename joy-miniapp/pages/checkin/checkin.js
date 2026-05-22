/**
 * 来宾签到页面
 */
const app = getApp();
const { checkIn, searchGuest, getCheckinStats, getCheckedInList } = require('../../services/checkin');
const { showToast, debounce } = require('../../utils/util');
const roleManager = require('../../utils/role-manager');

const AVATAR_COLORS = [
  '#D4537E', '#185FA5', '#0F6E56', '#C9A96E',
  '#7F77DD', '#E24B4A', '#BA7517', '#3C3489',
];

Page({
  data: {
    checkedIn: false,
    guestInfo: null,
    searchKeyword: '',
    searchResults: [],
    searched: false,
    selectedGuest: null,
    autoFocus: true,
    submitting: false,
    checkedInCount: 0,
    totalGuests: 0,
    progressPercent: 0,
    recentCheckedList: [],
  },

  onLoad() {
    // 访客角色拦截
    if (!roleManager.canAccess('checkin')) {
      wx.showToast({ title: '访客无法使用签到功能', icon: 'none' });
      setTimeout(function() { wx.navigateBack(); }, 1000);
      return;
    }
    this.refreshStatus();
    this.loadStats();
    this.loadRecentCheckedIn();
  },

  onShow() {
    this.refreshStatus();
  },

  /**
   * 刷新签到状态
   */
  refreshStatus() {
    const guestInfo = app.globalData.guestInfo;
    if (app.globalData.checkedIn && guestInfo) {
      this.setData({
        checkedIn: true,
        guestInfo,
      });
    }
  },

  /**
   * 加载签到统计
   */
  async loadStats() {
    try {
      const activityId = app.globalData.activityId;
      const stats = await getCheckinStats(activityId);
      this.setData({
        checkedInCount: stats.checkedInCount,
        totalGuests: stats.totalGuests,
        progressPercent: stats.totalGuests > 0
          ? Math.round((stats.checkedInCount / stats.totalGuests) * 100)
          : 0,
      });
    } catch (err) {
      // Mock 数据用于开发
      this.setData({
        checkedInCount: 86,
        totalGuests: 120,
        progressPercent: 72,
      });
    }
  },

  /**
   * 加载最近签到来宾
   */
  async loadRecentCheckedIn() {
    try {
      const activityId = app.globalData.activityId;
      const list = await getCheckedInList(activityId, 1, 10);
      const formatted = (list || []).map((item, idx) => ({
        ...item,
        color: AVATAR_COLORS[idx % AVATAR_COLORS.length],
        time: formatCheckinTime(item.checkedInAt),
      }));
      this.setData({ recentCheckedList: formatted });
    } catch (err) {
      // Mock
      this.setData({
        recentCheckedList: [
          { id: 1, name: '张三', color: AVATAR_COLORS[0], time: '12:05' },
          { id: 2, name: '李四', color: AVATAR_COLORS[1], time: '12:03' },
          { id: 3, name: '王五', color: AVATAR_COLORS[2], time: '12:01' },
        ],
      });
    }
  },

  /**
   * 搜索输入
   */
  onSearchInput(e) {
    this.setData({ searchKeyword: e.detail.value });
    this.doSearch = debounce(this._search, 500);
    this.doSearch();
  },

  /**
   * 触发搜索
   */
  async onSearch() {
    await this._search();
  },

  /**
   * 执行搜索
   */
  async _search() {
    const { searchKeyword } = this.data;
    if (!searchKeyword.trim()) {
      this.setData({ searchResults: [], searched: false });
      return;
    }

    try {
      const activityId = app.globalData.activityId;
      const results = await searchGuest(activityId, searchKeyword.trim());
      this.setData({ searchResults: results || [], searched: true });
    } catch (err) {
      // Mock 搜索结果
      this.setData({
        searched: true,
        searchResults: [
          { id: '1', name: '张三', group: '新郎同事', tableName: 'A-3' },
          { id: '2', name: '张四', group: '新娘同学', tableName: 'B-5' },
        ],
      });
    }
  },

  /**
   * 选择来宾
   */
  onSelectGuest(e) {
    const { guest } = e.currentTarget.dataset;
    this.setData({ selectedGuest: guest });
  },

  /**
   * 执行签到
   */
  async doCheckin() {
    const { selectedGuest } = this.data;
    if (!selectedGuest) return;

    this.setData({ submitting: true });

    try {
      const activityId = app.globalData.activityId;
      const result = await checkIn({
        activityId,
        name: selectedGuest.name,
        guestId: selectedGuest.id,
      });

      // 更新全局状态
      app.setGuestInfo({
        ...selectedGuest,
        checkedIn: true,
        checkedInAt: result.checkedInAt,
      });

      this.setData({
        checkedIn: true,
        guestInfo: { ...selectedGuest, checkedInAt: result.checkedInAt },
        submitting: false,
      });

      showToast('签到成功！', 'success');
      this.loadStats();
      this.loadRecentCheckedIn();
    } catch (err) {
      this.setData({ submitting: false });
      showToast(err.message || '签到失败，请重试');
    }
  },

  /**
   * 返回首页
   */
  goHome() {
    wx.switchTab({ url: '/pages/home/home' });
  },
});

/**
 * 格式化签到时间
 */
function formatCheckinTime(dateStr) {
  if (!dateStr) return '';
  const d = new Date(dateStr);
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
}
