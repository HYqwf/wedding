/**
 * 活动卡片组件
 * 展示活动信息 + 身份标签 + 统计数据
 */

Component({
  properties: {
    activity: {
      type: Object,
      value: {},
    },
  },

  methods: {
    onTap: function() {
      this.triggerEvent('tap', { activity: this.properties.activity });
    },

    onLongPress: function() {
      this.triggerEvent('longpress', { activity: this.properties.activity });
    },

    onAdminTap: function() {
      this.triggerEvent('admin', { activity: this.properties.activity });
    },
  },
});
