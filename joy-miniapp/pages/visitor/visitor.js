/**
 * 访客浏览页 - 内容社区式信息流
 * 支持照片瀑布流 + 祝福卡片流
 * 访客可浏览、点赞、收藏，不可上传/发送
 */

// Mock 数据
var MOCK_PHOTOS = [
  { id: 'p1', url: 'https://picsum.photos/400/500', nickName: '摄影师小王', likeCount: 23, collectCount: 5, isLiked: false, isCollected: false },
  { id: 'p2', url: 'https://picsum.photos/400/350', nickName: '闺蜜小雨', likeCount: 45, collectCount: 12, isLiked: true, isCollected: false },
  { id: 'p3', url: 'https://picsum.photos/400/480', nickName: '老同学阿杰', likeCount: 18, collectCount: 3, isLiked: false, isCollected: true },
  { id: 'p4', url: 'https://picsum.photos/400/360', nickName: '亲戚李姐', likeCount: 67, collectCount: 20, isLiked: false, isCollected: false },
  { id: 'p5', url: 'https://picsum.photos/400/420', nickName: '好友大卫', likeCount: 34, collectCount: 8, isLiked: false, isCollected: false },
  { id: 'p6', url: 'https://picsum.photos/400/380', nickName: '同事小美', likeCount: 52, collectCount: 15, isLiked: true, isCollected: false },
  { id: 'p7', url: 'https://picsum.photos/400/520', nickName: '伴郎阿飞', likeCount: 29, collectCount: 7, isLiked: false, isCollected: true },
  { id: 'p8', url: 'https://picsum.photos/400/340', nickName: '表妹小月', likeCount: 41, collectCount: 11, isLiked: false, isCollected: false },
];

var MOCK_WISHES = [
  { id: 'w1', nickName: '老同学阿杰', avatarColor: '#D4537E', content: '祝你们白头偕老，永结同心！祝你们的日子越过越甜蜜，永远幸福美满！', timeAgo: '2小时前', likeCount: 15, isLiked: false },
  { id: 'w2', nickName: '闺蜜小雨', avatarColor: '#185FA5', content: '从小到大的好朋友终于结婚了！一定要幸福哦，爱你！', timeAgo: '3小时前', likeCount: 28, isLiked: true },
  { id: 'w3', nickName: '亲戚李姐', avatarColor: '#C9A96E', content: '新婚快乐，百年好合！期待你们的小宝贝早日到来', timeAgo: '5小时前', likeCount: 8, isLiked: false },
  { id: 'w4', nickName: '好友大卫', avatarColor: '#0F6E56', content: 'Marriage is a workshop where the husband works and the wife shops. Just kidding, wish you both the best!', timeAgo: '昨天', likeCount: 12, isLiked: false },
  { id: 'w5', nickName: '同事小美', avatarColor: '#BA7517', content: '郎才女貌，天作之合！祝你们在未来的日子里相互扶持，携手共进', timeAgo: '昨天', likeCount: 20, isLiked: false },
  { id: 'w6', nickName: '伴郎阿飞', avatarColor: '#7B5EA7', content: '兄弟终于脱单了！以后的日子要好好对小美啊，不然我可不答应', timeAgo: '2天前', likeCount: 35, isLiked: true },
];

Page({
  data: {
    activityId: '',
    activityTitle: '',
    activeTab: 'photos',
    // 照片
    photos: [],
    leftPhotos: [],
    rightPhotos: [],
    // 祝福
    wishes: [],
    // 统计
    photoCount: 0,
    wishCount: 0,
    visitorStats: null,
    // 状态
    loading: false,
    isOwner: false,
  },

  onLoad: function(options) {
    var activityId = options.activityId || '';
    var activityTitle = options.title ? decodeURIComponent(options.title) : '活动';
    this.setData({ activityId: activityId, activityTitle: activityTitle });

    // 判断是否所属者视角
    var app = getApp();
    this.setData({ isOwner: app.globalData.activeRole === 'admin' });

    this.loadPhotos();
    this.loadWishes();
    this.loadStats();
  },

  onPullDownRefresh: function() {
    var that = this;
    this.setData({ activeTab: 'photos' });
    this.loadPhotos();
    this.loadWishes();
    this.loadStats();
    setTimeout(function() { wx.stopPullDownRefresh(); }, 500);
  },

  // ========== 加载数据 ==========

  loadPhotos: function() {
    var that = this;
    this.setData({ loading: true });

    setTimeout(function() {
      var photos = MOCK_PHOTOS;
      var left = [];
      var right = [];
      for (var i = 0; i < photos.length; i++) {
        if (i % 2 === 0) {
          left.push(photos[i]);
        } else {
          right.push(photos[i]);
        }
      }

      that.setData({
        photos: photos,
        leftPhotos: left,
        rightPhotos: right,
        photoCount: photos.length,
        loading: false,
      });
    }, 300);
  },

  loadWishes: function() {
    this.setData({ wishes: MOCK_WISHES, wishCount: MOCK_WISHES.length });
  },

  loadStats: function() {
    if (this.data.isOwner) {
      this.setData({
        visitorStats: {
          viewCount: 1256,
          likeCount: 893,
          collectCount: 234,
          wishCount: 167,
        },
      });
    }
  },

  // ========== Tab 切换 ==========

  onTabChange: function(e) {
    var tab = e.currentTarget.dataset.tab;
    if (tab === this.data.activeTab) return;
    this.setData({ activeTab: tab });
  },

  // ========== 照片交互 ==========

  onPhotoTap: function(e) {
    var index = e.currentTarget.dataset.index;
    var allPhotos = this.data.leftPhotos.concat(this.data.rightPhotos);
    var urls = [];
    for (var i = 0; i < allPhotos.length; i++) {
      urls.push(allPhotos[i].url);
    }
    wx.previewImage({ urls: urls, current: allPhotos[index] ? allPhotos[index].url : urls[0] });
  },

  onPhotoLike: function(e) {
    var id = e.currentTarget.dataset.id;
    var photos = this.data.photos;
    for (var i = 0; i < photos.length; i++) {
      if (photos[i].id === id) {
        var key = 'photos[' + i + ']';
        var newLiked = !photos[i].isLiked;
        var newCount = photos[i].likeCount + (newLiked ? 1 : -1);
        this.setData({
          key + '.isLiked': newLiked,
          key + '.likeCount': newCount,
        });
        // 重新分列
        var left = [];
        var right = [];
        for (var j = 0; j < this.data.photos.length; j++) {
          if (j % 2 === 0) { left.push(this.data.photos[j]); }
          else { right.push(this.data.photos[j]); }
        }
        this.setData({ leftPhotos: left, rightPhotos: right });
        break;
      }
    }
  },

  onPhotoCollect: function(e) {
    var id = e.currentTarget.dataset.id;
    var photos = this.data.photos;
    for (var i = 0; i < photos.length; i++) {
      if (photos[i].id === id) {
        var key = 'photos[' + i + ']';
        var newCollected = !photos[i].isCollected;
        var newCount = photos[i].collectCount + (newCollected ? 1 : 0);
        this.setData({
          key + '.isCollected': newCollected,
          key + '.collectCount': newCount,
        });
        var left = [];
        var right = [];
        for (var j = 0; j < this.data.photos.length; j++) {
          if (j % 2 === 0) { left.push(this.data.photos[j]); }
          else { right.push(this.data.photos[j]); }
        }
        this.setData({ leftPhotos: left, rightPhotos: right });
        break;
      }
    }
  },

  // ========== 祝福交互 ==========

  onWishLike: function(e) {
    var id = e.currentTarget.dataset.id;
    var wishes = this.data.wishes;
    for (var i = 0; i < wishes.length; i++) {
      if (wishes[i].id === id) {
        var key = 'wishes[' + i + ']';
        var newLiked = !wishes[i].isLiked;
        var newCount = wishes[i].likeCount + (newLiked ? 1 : -1);
        this.setData({
          key + '.isLiked': newLiked,
          key + '.likeCount': newCount,
        });
        break;
      }
    }
  },

  // ========== 分享 ==========

  onShareAppMessage: function() {
    return {
      title: '来看看这场美好的活动 - ' + this.data.activityTitle,
      path: '/pages/visitor/visitor?activityId=' + this.data.activityId + '&title=' + encodeURIComponent(this.data.activityTitle),
    };
  },
});
