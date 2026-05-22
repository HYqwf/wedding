/**
 * 祝福管理页面
 * 审核祝福列表 + 搜索 + 批量操作 + 删除
 */
const app = getApp();
const { getWishList, reviewWish, deleteWish, batchReviewWishes } = require('../../../services/admin');
const { debounce, timeAgo } = require('../../../utils/util');
const { adminGuard } = require('../../../utils/admin-guard');

Page({
  data: {
    loading: true,
    list: [],
    page: 1,
    hasMore: true,
    // 筛选
    activeFilter: 'all',
    keyword: '',
    // 统计
    stats: { total: 0, pending: 0 },
    // 批量操作 — 用普通对象 {id: true} 替代 Set（Set 无法被 setData 序列化）
    selectedIdsMap: {},   // { [id]: true }
    selectedCount: 0,
    batchMode: false,
    // 筛选 tab
    filterTabs: [
      { key: 'all', label: '全部' },
      { key: 'pending', label: '待审核' },
      { key: 'approved', label: '已通过' },
      { key: 'rejected', label: '已拒绝' },
    ],
  },

  onLoad() {
    adminGuard(this, {
      onGranted: () => this.loadList(),
    });
  },

  onPullDownRefresh() {
    this.setData({ page: 1, list: [], hasMore: true });
    this.loadList().finally(() => wx.stopPullDownRefresh());
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.setData({ page: this.data.page + 1 });
      this.loadList();
    }
  },

  // ========== 数据加载 ==========

  async loadList() {
    this.setData({ loading: true });
    const { activeFilter, keyword, page } = this.data;

    try {
      const result = await getWishList({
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
          timeAgoText: timeAgo(item.createdAt),
        })),
        hasMore: newList.length < result.total,
        stats: { total: result.total, pending: result.pending || 0 },
        loading: false,
      });
    } catch (err) {
      // Mock
      const mockList = this.getMockList();
      this.setData({
        list: page === 1 ? mockList : [...this.data.list, ...mockList],
        hasMore: false,
        stats: { total: 12, pending: 3 },
        loading: false,
      });
    }
  },

  getMockList() {
    const contents = [
      '祝你们新婚快乐，百年好合！永远幸福甜蜜！',
      '愿你们的爱情如美酒，越陈越香。新婚快乐！',
      '恭喜步入婚姻殿堂，愿你们携手共度每一个美好日子。',
      '天生一对，地设一双。祝新婚大喜！',
      '愿你们永远保持恋爱时的甜蜜与浪漫，新婚快乐！',
      '百年修得同船渡，千年修得共枕眠。祝福你们！',
      '相爱是缘，相守是分。愿你们珍惜彼此，白头偕老！',
      '活动太美了！新郎新娘好般配！幸福久久！',
      '感谢邀请我见证你们的幸福时刻，祝永远幸福！',
      '一生一世一双人，三餐四季共黄昏。新婚快乐！',
      '愿你们的未来充满阳光与欢笑，幸福永远！',
      '恭喜恭喜！希望你们的小家庭温暖幸福！',
    ];
    const names = ['王明', '李华', '赵丽', '刘强', '陈芳', '杨波', '黄敏', '周杰',
      '吴丹', '徐磊', '孙娜', '马超'];
    const statuses = ['approved', 'approved', 'approved', 'approved', 'approved', 'approved',
      'approved', 'approved', 'approved', 'pending', 'pending', 'pending'];

    return contents.map((content, i) => ({
      id: `wish_${i + 1}`,
      content,
      nickName: names[i],
      avatar: '',
      likeCount: Math.floor(Math.random() * 50) + 1,
      createdAt: new Date(Date.now() - i * 600000).toISOString(),
      timeAgoText: `${i * 10}分钟前`,
      status: statuses[i],
      hasImage: i % 4 === 0,
      imageUrl: '',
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

  // 单条审核
  async onReview(e) {
    const { id, action } = e.currentTarget.dataset;
    const actionText = action === 'approve' ? '通过' : '拒绝';

    const res = await new Promise((resolve) => {
      wx.showModal({
        title: `确认${actionText}`,
        content: `确定${actionText}该条祝福？`,
        confirmColor: action === 'approve' ? '#D4537E' : '#E24B4A',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await reviewWish(id, action);
      wx.showToast({ title: `已${actionText}`, icon: 'success' });
      this.updateLocalStatus(id, action === 'approve' ? 'approved' : 'rejected');
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  // 删除祝福
  async onDelete(e) {
    const { id } = e.currentTarget.dataset;

    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '确认删除',
        content: '删除后不可恢复，确定删除该条祝福？',
        confirmColor: '#E24B4A',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await deleteWish(id);
      wx.showToast({ title: '已删除', icon: 'success' });
      this.removeLocalItem(id);
    } catch (err) {
      wx.showToast({ title: err.message || '删除失败', icon: 'none' });
    }
  },

  // 批量模式
  toggleBatchMode() {
    const batchMode = !this.data.batchMode;
    this.setData({ batchMode, selectedIdsMap: {}, selectedCount: 0 });
  },

  onSelectItem(e) {
    const { id } = e.currentTarget.dataset;
    const map = { ...this.data.selectedIdsMap };
    if (map[id]) {
      delete map[id];
    } else {
      map[id] = true;
    }
    this.setData({ selectedIdsMap: map, selectedCount: Object.keys(map).length });
  },

  async onBatchAction(e) {
    const { action } = e.currentTarget.dataset;
    const ids = Object.keys(this.data.selectedIdsMap);
    if (ids.length === 0) {
      wx.showToast({ title: '请先选择祝福', icon: 'none' });
      return;
    }

    const actionText = action === 'approve' ? '批量通过' : '批量拒绝';

    const res = await new Promise((resolve) => {
      wx.showModal({
        title: actionText,
        content: `确定${actionText} ${ids.length} 条祝福？`,
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await batchReviewWishes(ids, action);
      wx.showToast({ title: `${actionText}成功`, icon: 'success' });
      this.setData({ batchMode: false, selectedIdsMap: {}, selectedCount: 0, page: 1, list: [] });
      this.loadList();
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  // 预览图片
  onPreviewImage(e) {
    const { url } = e.currentTarget.dataset;
    if (url) {
      wx.previewImage({ urls: [url], current: url });
    }
  },

  // 本地状态更新
  updateLocalStatus(id, newStatus) {
    const list = this.data.list.map(item =>
      item.id === id ? { ...item, status: newStatus } : item
    );
    this.setData({ list });
  },

  removeLocalItem(id) {
    this.setData({ list: this.data.list.filter(item => item.id !== id) });
  },
});
