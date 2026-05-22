/**
 * 照片管理页面
 * 网格浏览 + 审核 + 精选设置 + 删除 + 全屏预览
 */
const app = getApp();
const { getPhotoList, reviewPhoto, deletePhoto, setPhotoFeatured, unsetPhotoFeatured } = require('../../../services/admin');
const { timeAgo } = require('../../../utils/util');
const { adminGuard } = require('../../../utils/admin-guard');

Page({
  data: {
    loading: true,
    list: [],
    page: 1,
    hasMore: true,
    // 筛选
    activeFilter: 'all',
    // 统计
    stats: { total: 0, pending: 0, featured: 0 },
    // 预览
    previewVisible: false,
    previewCurrent: '',
    previewList: [],
    // 操作菜单
    actionSheetVisible: false,
    actionSheetPhoto: null,
    filterTabs: [
      { key: 'all', label: '全部' },
      { key: 'pending', label: '待审核' },
      { key: 'approved', label: '已通过' },
      { key: 'featured', label: '精选' },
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
    const { activeFilter, page } = this.data;

    try {
      const result = await getPhotoList({
        activityId: app.globalData.activityId,
        status: activeFilter,
        page,
        pageSize: 30,
      });

      const newList = page === 1 ? result.list : [...this.data.list, ...result.list];
      this.setData({
        list: newList.map(item => ({
          ...item,
          timeAgoText: timeAgo(item.createdAt),
        })),
        hasMore: newList.length < result.total,
        stats: {
          total: result.total,
          pending: result.pending || 0,
          featured: result.featured || 0,
        },
        loading: false,
      });
    } catch (err) {
      const mockList = this.getMockList();
      this.setData({
        list: page === 1 ? mockList : [...this.data.list, ...mockList],
        hasMore: false,
        stats: { total: 24, pending: 4, featured: 6 },
        loading: false,
      });
    }
  },

  getMockList() {
    const colors = [
      '#FFB6C1', '#DDA0DD', '#87CEEB', '#98FB98',
      '#F0E68C', '#FFD700', '#FFA07A', '#20B2AA',
      '#9370DB', '#3CB371', '#FF6347', '#4169E1',
    ];
    const names = ['王明', '李华', '赵丽', '刘强', '陈芳', '杨波', '黄敏',
      '周杰', '吴丹', '徐磊', '孙娜', '马超', '朱琳', '胡兵',
      '郭静', '何伟', '高丽', '林峰', '罗敏', '梁军',
      '宋丹', '唐磊', '韩冰', '冯刚', '董楠', '程亮'];

    return names.map((name, i) => ({
      id: `photo_${i + 1}`,
      nickName: name,
      avatar: '',
      imageUrl: `https://picsum.photos/400/400?random=${i + 100}`,
      thumbnailUrl: `https://picsum.photos/200/200?random=${i + 100}`,
      likeCount: Math.floor(Math.random() * 80) + 1,
      createdAt: new Date(Date.now() - i * 900000).toISOString(),
      timeAgoText: `${i * 15}分钟前`,
      status: i < 4 ? 'pending' : 'approved',
      featured: i >= 16 && i < 22,
    }));
  },

  // ========== 交互 ==========

  onFilterChange(e) {
    const { key } = e.currentTarget.dataset;
    if (key === this.data.activeFilter) return;
    this.setData({ activeFilter: key, page: 1, list: [], hasMore: true });
    this.loadList();
  },

  // 预览图片
  onPreviewPhoto(e) {
    const { index } = e.currentTarget.dataset;
    const photo = this.data.list[index];
    const urls = this.data.list
      .filter(item => item.status !== 'rejected')
      .map(item => item.imageUrl);

    wx.previewImage({
      current: photo.imageUrl,
      urls,
    });
  },

  // 长按操作菜单
  onLongPressPhoto(e) {
    const { index } = e.currentTarget.dataset;
    const photo = this.data.list[index];
    const items = ['审核通过', '拒绝', '设为精选', '取消精选', '删除'];

    wx.showActionSheet({
      itemList: items,
      success: (res) => {
        switch (res.tapIndex) {
          case 0: this.doReview(photo, 'approve'); break;
          case 1: this.doReview(photo, 'reject'); break;
          case 2: this.doSetFeatured(photo, true); break;
          case 3: this.doSetFeatured(photo, false); break;
          case 4: this.doDelete(photo); break;
        }
      },
    });
  },

  // 审核
  async doReview(photo, action) {
    const actionText = action === 'approve' ? '通过' : '拒绝';

    const res = await new Promise((resolve) => {
      wx.showModal({
        title: `确认${actionText}`,
        content: `${actionText}该照片？`,
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await reviewPhoto(photo.id, action);
      wx.showToast({ title: `已${actionText}`, icon: 'success' });
      this.updateLocalPhoto(photo.id, { status: action === 'approve' ? 'approved' : 'rejected' });
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  // 设置精选
  async doSetFeatured(photo, featured) {
    try {
      if (featured) {
        await setPhotoFeatured(photo.id);
      } else {
        await unsetPhotoFeatured(photo.id);
      }
      wx.showToast({
        title: featured ? '已设为精选' : '已取消精选',
        icon: 'success',
      });
      this.updateLocalPhoto(photo.id, { featured });
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
    }
  },

  // 删除
  async doDelete(photo) {
    const res = await new Promise((resolve) => {
      wx.showModal({
        title: '确认删除',
        content: '删除后不可恢复，确定删除该照片？',
        confirmColor: '#E24B4A',
        success: resolve,
      });
    });

    if (!res.confirm) return;

    try {
      await deletePhoto(photo.id);
      wx.showToast({ title: '已删除', icon: 'success' });
      this.setData({ list: this.data.list.filter(item => item.id !== photo.id) });
    } catch (err) {
      wx.showToast({ title: err.message || '删除失败', icon: 'none' });
    }
  },

  updateLocalPhoto(photoId, updates) {
    const list = this.data.list.map(item =>
      item.id === photoId ? { ...item, ...updates } : item
    );
    this.setData({ list });
  },
});
