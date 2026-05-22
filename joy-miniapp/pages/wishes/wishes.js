/**
 * 祝福墙页面
 * 瀑布流展示 + 发送祝福
 */
const app = getApp();
const { getWishList, sendWish, likeWish } = require('../../services/wishes');
const { checkTextSafe, checkImageSafe } = require('../../utils/content-check');
const { uploadFile } = require('../../utils/request');
const { showToast, timeAgo } = require('../../utils/util');
const roleManager = require('../../utils/role-manager');

const AVATAR_COLORS = [
  '#D4537E', '#185FA5', '#0F6E56', '#C9A96E',
  '#7F77DD', '#E24B4A', '#BA7517', '#3C3489',
];

Page({
  data: {
    allWishes: [],
    leftWishes: [],
    rightWishes: [],
    page: 1,
    pageSize: 10,
    loading: false,
    noMore: false,
    refreshing: false,
    showPanel: false,
    inputContent: '',
    previewImageUrl: '',
    tempImagePath: '',
    submitting: false,
    isVisitor: false,  // 访客模式标记
  },

  onLoad() {
    var isVisitor = !roleManager.canAccess('wishes') || roleManager.getActiveRole() === 'visitor';
    this.setData({ isVisitor: isVisitor });
    this.loadWishes();
  },

  onShow() {
    // 下拉最新
    if (this.data.allWishes.length > 0) {
      this.refreshList();
    }
  },

  onShareAppMessage() {
    return {
      title: '来给新人送上祝福吧',
      path: `/pages/wishes/wishes?activityId=${app.globalData.activityId}`,
    };
  },

  /**
   * 加载祝福列表
   */
  async loadWishes() {
    if (this.data.loading || this.data.noMore) return;
    this.setData({ loading: true });

    try {
      const activityId = app.globalData.activityId;
      const { page, pageSize } = this.data;
      const list = await getWishList(activityId, page, pageSize);

      const newWishes = (list || []).map((item) => ({
        ...item,
        nickName: item.nickName || '来宾',
        avatarColor: AVATAR_COLORS[Math.abs(hashCode(item.nickName || '')) % AVATAR_COLORS.length],
        timeAgo: timeAgo(item.createdAt),
        liked: item.isLiked || false,
      }));

      const allWishes = [...this.data.allWishes, ...newWishes];
      this.setData({
        allWishes,
        leftWishes: allWishes.filter((_, i) => i % 2 === 0),
        rightWishes: allWishes.filter((_, i) => i % 2 === 1),
        loading: false,
        noMore: newWishes.length < pageSize,
      });
    } catch (err) {
      this.setData({ loading: false });

      // Mock 数据
      if (this.data.page === 1) {
        const mockWishes = this.getMockData();
        this.setData({
          allWishes: mockWishes,
          leftWishes: mockWishes.filter((_, i) => i % 2 === 0),
          rightWishes: mockWishes.filter((_, i) => i % 2 === 1),
        });
      }
    }
  },

  /**
   * 下拉刷新
   */
  async onRefresh() {
    this.setData({ refreshing: true, page: 1, noMore: false });
    await this.loadWishes();
    this.setData({ refreshing: false });
  },

  /**
   * 加载更多
   */
  loadMore() {
    this.setData({ page: this.data.page + 1 });
    this.loadWishes();
  },

  /**
   * 刷新列表（静默）
   */
  async refreshList() {
    try {
      const activityId = app.globalData.activityId;
      const list = await getWishList(activityId, 1, 10);
      if (list && list.length > 0) {
        const newWishes = list.map((item) => ({
          ...item,
          nickName: item.nickName || '来宾',
          avatarColor: AVATAR_COLORS[Math.abs(hashCode(item.nickName || '')) % AVATAR_COLORS.length],
          timeAgo: timeAgo(item.createdAt),
          liked: item.isLiked || false,
        }));
        this.setData({
          allWishes: newWishes,
          leftWishes: newWishes.filter((_, i) => i % 2 === 0),
          rightWishes: newWishes.filter((_, i) => i % 2 === 1),
        });
      }
    } catch (err) {
      // 静默处理
    }
  },

  /**
   * 显示发送面板
   */
  showSendPanel() {
    this.setData({ showPanel: true });
  },

  hideSendPanel() {
    this.setData({ showPanel: false });
  },

  onInputChange(e) {
    this.setData({ inputContent: e.detail.value });
  },

  /**
   * 选择图片
   */
  chooseImage() {
    wx.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const tempPath = res.tempFilePaths[0];
        this.setData({
          tempImagePath: tempPath,
          previewImageUrl: tempPath,
        });
      },
    });
  },

  removeImage() {
    this.setData({ previewImageUrl: '', tempImagePath: '' });
  },

  /**
   * 预览图片
   */
  previewImage(e) {
    const { url } = e.currentTarget.dataset;
    wx.previewImage({ urls: [url], current: url });
  },

  /**
   * 提交祝福
   */
  async submitWish() {
    const { inputContent, tempImagePath } = this.data;
    const content = inputContent.trim();

    if (!content) {
      showToast('请输入祝福内容');
      return;
    }

    this.setData({ submitting: true });

    try {
      // 内容安全检测
      const isTextSafe = await checkTextSafe(content);
      if (!isTextSafe) {
        showToast('内容包含敏感词，请修改后重试');
        this.setData({ submitting: false });
        return;
      }

      // 图片安全检测
      let imageId = null;
      if (tempImagePath) {
        const isImgSafe = await checkImageSafe(tempImagePath);
        if (!isImgSafe) {
          showToast('图片内容不合规，请更换后重试');
          this.setData({ submitting: false });
          return;
        }

        // 上传图片
        const uploadRes = await uploadFile(tempImagePath, {
          type: 'wish',
          activityId: app.globalData.activityId,
        });
        imageId = uploadRes.fileId;
      }

      // 发送祝福
      await sendWish({
        activityId: app.globalData.activityId,
        content,
        imageId,
        nickName: app.globalData.userInfo?.nickName || '来宾',
      });

      this.setData({
        showPanel: false,
        inputContent: '',
        previewImageUrl: '',
        tempImagePath: '',
        submitting: false,
      });

      showToast('祝福发送成功', 'success');

      // 刷新列表
      this.refreshList();
    } catch (err) {
      this.setData({ submitting: false });
      showToast(err.message || '发送失败，请重试');
    }
  },

  /**
   * 切换点赞
   */
  async toggleLike(e) {
    const { id } = e.currentTarget.dataset;
    const { allWishes } = this.data;

    // 乐观更新
    const idx = allWishes.findIndex((w) => w.id === id);
    if (idx === -1) return;

    const wish = allWishes[idx];
    const newLiked = !wish.liked;
    const newCount = wish.likeCount + (newLiked ? 1 : -1);

    const key = `allWishes[${idx}]`;
    this.setData({
      [`${key}.liked`]: newLiked,
      [`${key}.likeCount`]: newCount,
    });

    // 更新左右列
    this.setData({
      leftWishes: this.data.allWishes.filter((_, i) => i % 2 === 0),
      rightWishes: this.data.allWishes.filter((_, i) => i % 2 === 1),
    });

    try {
      await likeWish(id);
    } catch (err) {
      // 回滚
      this.setData({
        [`${key}.liked`]: wish.liked,
        [`${key}.likeCount`]: wish.likeCount,
      });
    }
  },

  /**
   * Mock 数据
   */
  getMockData() {
    return [
      { id: 1, nickName: '小雨', content: '祝你们永远幸福快乐！百年好合，早生贵子！', timeAgo: '5分钟前', liked: false, likeCount: 12, imageUrl: '' },
      { id: 2, nickName: '老王', content: '新婚快乐！看着你们一路走来真的很感动，一定要幸福下去！', timeAgo: '8分钟前', liked: true, likeCount: 28, imageUrl: '' },
      { id: 3, nickName: '小芳', content: '终于等到这一天了！作为闺蜜，我比谁都开心！', timeAgo: '10分钟前', liked: false, likeCount: 6, imageUrl: '' },
      { id: 4, nickName: '大卫', content: '从校服到婚纱，愿你们的故事一直写下去', timeAgo: '15分钟前', liked: true, likeCount: 45, imageUrl: '' },
      { id: 5, nickName: '李姐', content: '祝你们白头偕老，永结同心！', timeAgo: '20分钟前', liked: false, likeCount: 8, imageUrl: '' },
      { id: 6, nickName: '阿杰', content: '今天你们是最亮眼的星！一定要永远在一起！', timeAgo: '25分钟前', liked: false, likeCount: 3, imageUrl: '' },
    ].map((item) => ({
      ...item,
      avatarColor: AVATAR_COLORS[Math.abs(hashCode(item.nickName)) % AVATAR_COLORS.length],
    }));
  },
});

/**
 * 简单哈希函数（用于分配头像颜色）
 */
function hashCode(str) {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    hash = ((hash << 5) - hash) + str.charCodeAt(i);
    hash |= 0;
  }
  return hash;
}
