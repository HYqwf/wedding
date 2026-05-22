/**
 * 签到管理页面
 * 签到统计 + 来宾列表 + 搜索筛选 + 手动签到/取消
 */
const app = getApp();
const { getCheckinList, getCheckinDetail, manualCheckin, cancelCheckin } = require('../../../services/admin');
const { debounce, timeAgo } = require('../../../utils/util');
const { adminGuard } = require('../../../utils/admin-guard');

Page({
  data: {
    loading: true,
    // 统计
    stats: {
      total: 0,
      checked: 0,
      unchecked: 0,
    },
    checkinRate: '0%',
    // 筛选
    activeFilter: 'all', // all | checked | unchecked
    keyword: '',
    // 列表
    list: [],
    page: 1,
    hasMore: true,
    // 筛选 tab
    filterTabs: [
      { key: 'all', label: '全部' },
      { key: 'checked', label: '已签到' },
      { key: 'unchecked', label: '未签到' },
    ],
  },

  onLoad() {
    adminGuard(this, {
      onGranted: () => {
        this.loadStats();
        this.loadList();
      },
    });
  },

  onPullDownRefresh() {
    this.setData({ page: 1, list: [], hasMore: true });
    Promise.all([
      this.loadStats(),
      this.loadList(),
    ]).finally(() => wx.stopPullDownRefresh());
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadMore();
    }
  },

  // ========== 加载数据 ==========

  async loadStats() {
    try {
      const stats = await getCheckinDetail(app.globalData.activityId);
      const checkinRate = stats.total > 0
        ? `${Math.round((stats.checked / stats.total) * 100)}%`
        : '0%';
      this.setData({ stats, checkinRate });
    } catch (err) {
      this.setData({
        stats: { total: 120, checked: 86, unchecked: 34 },
        checkinRate: '72%',
      });
    }
  },

  async loadList() {
    this.setData({ loading: true });
    const { activeFilter, keyword, page } = this.data;

    try {
      const result = await getCheckinList({
        activityId: app.globalData.activityId,
        status: activeFilter,
        keyword: keyword || undefined,
        page,
        pageSize: 20,
      });

      const newList = page === 1 ? result.list : [...this.data.list, ...result.list];
      this.setData({
        list: newList.map(item => ({
          ...item,
          checkedInTimeText: item.checkedInAt ? timeAgo(item.checkedInAt) : '',
        })),
        hasMore: newList.length < result.total,
        loading: false,
      });
    } catch (err) {
      // Mock
      const mockList = this.getMockList();
      this.setData({
        list: page === 1 ? mockList : [...this.data.list, ...mockList],
        hasMore: false,
        loading: false,
      });
    }
  },

  async loadMore() {
    this.setData({ page: this.data.page + 1 });
    this.loadList();
  },

  getMockList() {
    const tables = ['主桌', 'A区1桌', 'A区2桌', 'B区1桌', 'B区2桌', 'C区1桌'];
    const names = [
      '王明', '李华', '张伟', '赵丽', '刘强', '陈芳', '杨波', '黄敏',
      '周杰', '吴丹', '徐磊', '孙娜', '马超', '朱琳', '胡兵', '郭静',
    ];
    return names.map((name, i) => ({
      id: `guest_${i + 1}`,
      name,
      phone: `138${String(Math.floor(Math.random() * 100000000)).padStart(8, '0')}`,
      tableName: tables[i % tables.length],
      seat: `${i % 10 + 1}号`,
      group: i < 8 ? '新郎方' : '新娘方',
      checkedIn: i < 10,
      checkedInAt: i < 10 ? new Date(Date.now() - i * 300000).toISOString() : null,
      checkedInTimeText: i < 10 ? `${i * 5}分钟前` : '',
    }));
  },

  // ========== 交互 ==========

  onSearchInput: debounce(function (e) {
    this.setData({ keyword: e.detail.value, page: 1, list: [] });
    this.loadList();
  }, 500),

  onFilterChange(e) {
    const { key } = e.currentTarget.dataset;
    if (key === this.data.activeFilter) return;
    this.setData({ activeFilter: key, page: 1, list: [], hasMore: true });
    this.loadList();
  },

  async onManualCheckin(e) {
    const { id, name } = e.currentTarget.dataset;

    const [err, res] = await new Promise((resolve) => {
      wx.showModal({
        title: '确认签到',
        content: `为 ${name} 进行手动签到？`,
        success: resolve,
        fail: () => resolve([null, null]),
      });
    });

    if (!res || !res.confirm) return;

    try {
      await manualCheckin(id);
      wx.showToast({ title: '签到成功', icon: 'success' });
      this.setData({ page: 1, list: [] });
      this.loadStats();
      this.loadList();
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
      // 乐观更新
      this.updateLocalCheckinStatus(id, true);
    }
  },

  async onCancelCheckin(e) {
    const { id, name } = e.currentTarget.dataset;

    const [err, res] = await new Promise((resolve) => {
      wx.showModal({
        title: '取消签到',
        content: `取消 ${name} 的签到状态？`,
        confirmColor: '#E24B4A',
        success: resolve,
        fail: () => resolve([null, null]),
      });
    });

    if (!res || !res.confirm) return;

    try {
      await cancelCheckin(id);
      wx.showToast({ title: '已取消', icon: 'success' });
      this.setData({ page: 1, list: [] });
      this.loadStats();
      this.loadList();
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
      this.updateLocalCheckinStatus(id, false);
    }
  },

  updateLocalCheckinStatus(guestId, checkedIn) {
    const list = this.data.list.map(item => {
      if (item.id === guestId) {
        return {
          ...item,
          checkedIn,
          checkedInAt: checkedIn ? new Date().toISOString() : null,
          checkedInTimeText: checkedIn ? '刚刚' : '',
        };
      }
      return item;
    });
    this.setData({ list });

    // 更新统计
    const { stats } = this.data;
    if (checkedIn) {
      stats.checked += 1;
      stats.unchecked -= 1;
    } else {
      stats.checked -= 1;
      stats.unchecked += 1;
    }
    const checkinRate = stats.total > 0
      ? `${Math.round((stats.checked / stats.total) * 100)}%`
      : '0%';
    this.setData({ stats, checkinRate });
  },

  onCallGuest(e) {
    const { phone } = e.currentTarget.dataset;
    if (phone) {
      wx.makePhoneCall({ phoneNumber: phone });
    }
  },

  // ========== 操作菜单 ==========

  onGuestAction(e) {
    const { id, name, checked } = e.currentTarget.dataset;
    const items = checked
      ? ['取消签到', '拨打电话']
      : ['手动签到', '拨打电话'];

    wx.showActionSheet({
      itemList: items,
      success: (res) => {
        if (res.tapIndex === 0) {
          if (checked) {
            this.onCancelCheckin({ currentTarget: { dataset: { id, name } } });
          } else {
            this.onManualCheckin({ currentTarget: { dataset: { id, name } } });
          }
        } else if (res.tapIndex === 1) {
          const phone = this.data.list.find(g => g.id === id)?.phone;
          if (phone) wx.makePhoneCall({ phoneNumber: phone });
        }
      },
    });
  },
});
