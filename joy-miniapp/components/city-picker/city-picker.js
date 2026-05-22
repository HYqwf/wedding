/**
 * 城市选择组件
 * 使用方式：
 *   <city-picker show="{{showCityPicker}}" bind:select="onCitySelect" bind:close="onCityClose" />
 */
Component({
  properties: {
    show: { type: Boolean, value: false },
  },

  data: {
    keyword: '',
    cities: [],
    loading: false,
  },

  methods: {
    onShow() {
      this.setData({ keyword: '', cities: [] });
    },

    onInput(e) {
      var kw = e.detail.value;
      this.setData({ keyword: kw });
      if (kw.length < 1) {
        this.setData({ cities: [] });
        return;
      }
      this.search(kw);
    },

    search(keyword) {
      var that = this;
      that.setData({ loading: true });
      wx.request({
        url: getApp().globalData.apiBase + '/v1/weather/cities?name=' + encodeURIComponent(keyword),
        method: 'GET',
        header: { 'Authorization': 'Bearer ' + (wx.getStorageSync('token') || '') },
        success: function (res) {
          if (res.statusCode === 200 && res.data.code === 0) {
            that.setData({ cities: res.data.data || [] });
          }
        },
        complete: function () {
          that.setData({ loading: false });
        },
      });
    },

    onSelect(e) {
      var item = e.currentTarget.dataset.item;
      this.triggerEvent('select', { name: item.name, code: item.code });
      this.close();
    },

    close() {
      this.triggerEvent('close');
    },

    onMaskTap() {
      this.close();
    },

    onPreventTap() {
      // 阻止冒泡
    },

    onClear() {
      this.setData({ keyword: '', cities: [] });
    },
  },
});
