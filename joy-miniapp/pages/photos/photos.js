/**
 * 照片墙页面
 */
const app = getApp();
const { getPhotoList, likePhoto, getPhotoStats } = require('../../services/photos');
const { uploadFile } = require('../../utils/request');
const { checkImageSafe } = require('../../utils/content-check');
const { showToast, timeAgo } = require('../../utils/util');
const roleManager = require('../../utils/role-manager');

Page({
  data: {
    photos: [],
    photoCount: 0,
    page: 1,
    pageSize: 18,
    loading: false,
    noMore: false,
    refreshing: false,
    showUpload: false,
    previewUrl: '',
    tempPath: '',
    description: '',
    submitting: false,
    isVisitor: false,  // 访客模式标记
  },

  onLoad() {
    var isVisitor = !roleManager.canAccess('photos') || roleManager.getActiveRole() === 'visitor';
    this.setData({ isVisitor: isVisitor });
    this.loadPhotos();
    this.loadStats();
  },

  onShow() {
    if (this.data.photos.length > 0) {
      this.refreshList();
    }
  },

  onShareAppMessage() {
    return {
      title: '来记录活动的美好瞬间',
      path: `/pages/photos/photos?activityId=${app.globalData.activityId}`,
    };
  },

  /**
   * 加载照片列表
   */
  async loadPhotos() {
    if (this.data.loading || this.data.noMore) return;
    this.setData({ loading: true });

    try {
      const activityId = app.globalData.activityId;
      const { page, pageSize } = this.data;
      const list = await getPhotoList(activityId, page, pageSize);

      const newPhotos = (list || []).map((item) => ({
        ...item,
        liked: item.isLiked || false,
      }));

      this.setData({
        photos: [...this.data.photos, ...newPhotos],
        loading: false,
        noMore: newPhotos.length < pageSize,
      });
    } catch (err) {
      this.setData({ loading: false });
    }
  },

  /**
   * 加载统计
   */
  async loadStats() {
    try {
      const activityId = app.globalData.activityId;
      const stats = await getPhotoStats(activityId);
      this.setData({ photoCount: stats.total });
    } catch (err) {
      this.setData({ photoCount: 0 });
    }
  },

  async onRefresh() {
    this.setData({ refreshing: true, page: 1, noMore: false });
    await this.loadPhotos();
    this.setData({ refreshing: false });
  },

  loadMore() {
    this.setData({ page: this.data.page + 1 });
    this.loadPhotos();
  },

  async refreshList() {
    try {
      const activityId = app.globalData.activityId;
      const list = await getPhotoList(activityId, 1, 18);
      if (list && list.length > 0) {
        this.setData({
          photos: list.map((item) => ({
            ...item,
            liked: item.isLiked || false,
          })),
        });
      }
    } catch (err) {
      // 静默
    }
  },

  /**
   * 预览照片（全屏）
   */
  previewPhoto(e) {
    const { index } = e.currentTarget.dataset;
    const urls = this.data.photos.map((p) => p.url);
    wx.previewImage({ urls, current: urls[index] });
  },

  /**
   * 打开上传面板
   */
  uploadPhoto() {
    this.setData({ showUpload: true });
  },

  closeUpload() {
    this.setData({ showUpload: false, previewUrl: '', tempPath: '', description: '' });
  },

  /**
   * 拍照
   */
  chooseFromCamera() {
    wx.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['camera'],
      success: (res) => {
        this.setData({
          tempPath: res.tempFilePaths[0],
          previewUrl: res.tempFilePaths[0],
        });
      },
    });
  },

  /**
   * 从相册选择
   */
  chooseFromAlbum() {
    wx.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['album'],
      success: (res) => {
        this.setData({
          tempPath: res.tempFilePaths[0],
          previewUrl: res.tempFilePaths[0],
        });
      },
    });
  },

  removePreview() {
    this.setData({ previewUrl: '', tempPath: '' });
  },

  onDescInput(e) {
    this.setData({ description: e.detail.value });
  },

  /**
   * 点赞/取消点赞
   */
  async toggleLike(e) {
    const { id } = e.currentTarget.dataset;
    const photos = this.data.photos;
    const target = photos.find((p) => p.id === id);
    if (!target) return;

    // 乐观更新：先切换本地状态，再发请求
    const liked = !target.liked;
    const likeCount = liked ? target.likeCount + 1 : Math.max(0, target.likeCount - 1);

    // 用路径更新最小 payload
    const index = photos.indexOf(target);
    this.setData({
      [`photos[${index}].liked`]: liked,
      [`photos[${index}].likeCount`]: likeCount,
    });

    try {
      await likePhoto(id);
    } catch (err) {
      // 失败时回滚
      this.setData({
        [`photos[${index}].liked`]: !liked,
        [`photos[${index}].likeCount`]: target.likeCount,
      });
      showToast('操作失败，请重试');
    }
  },

  /**
   * 提交上传
   */
  async submitPhoto() {
    const { tempPath, description } = this.data;
    if (!tempPath) return;

    this.setData({ submitting: true });

    try {
      // 安全检测
      const isSafe = await checkImageSafe(tempPath);
      if (!isSafe) {
        showToast('图片内容不合规，请更换');
        this.setData({ submitting: false });
        return;
      }

      // 上传
      const result = await uploadFile(tempPath, {
        type: 'photo',
        activityId: app.globalData.activityId,
        description,
      });

      this.setData({
        showUpload: false,
        previewUrl: '',
        tempPath: '',
        description: '',
        submitting: false,
      });

      showToast('照片上传成功', 'success');

      // 刷新列表
      this.refreshList();
      this.loadStats();
    } catch (err) {
      this.setData({ submitting: false });
      showToast(err.message || '上传失败，请重试');
    }
  },
});
