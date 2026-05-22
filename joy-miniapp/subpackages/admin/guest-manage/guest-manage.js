/**
 * 来宾名单管理页面
 * 来宾列表 + 搜索 + 分组筛选 + 新增/编辑/删除 + 批量导入
 */
const app = getApp();
const {
  getGuestList,
  getGuestGroups,
  addGuest,
  editGuest,
  deleteGuest,
} = require('../../../services/admin');
const { adminGuard } = require('../../../utils/admin-guard');
const { debounce } = require('../../../utils/util');

Page({
  data: {
    loading: true,
    list: [],
    page: 1,
    pageSize: 20,
    hasMore: true,
    keyword: '',
    currentGroup: '',       // 当前分组筛选
    groups: [],              // 分组列表
    // 弹窗
    showEditModal: false,
    editMode: 'add',        // add | edit
    editingGuest: null,
    form: {
      name: '',
      phone: '',
      tableName: '',
      group: '',
    },
    submitting: false,
  },

  _searchTimer: null,

  onLoad() {
    adminGuard(this, {
      onGranted: () => {
        this.loadGroups();
        this.loadList();
      },
    });
  },

  onPullDownRefresh() {
    this.setData({ page: 1, list: [], hasMore: true });
    this.loadList().finally(() => wx.stopPullDownRefresh());
  },

  onReachBottom() {
    if (this.data.hasMore) {
      this.loadList();
    }
  },

  // ========== 数据加载 ==========

  async loadGroups() {
    try {
      const groups = await getGuestGroups(app.globalData.activityId);
      this.setData({ groups: groups || [] });
    } catch (err) {
      // Mock 分组
      this.setData({
        groups: [
          { id: 'g1', name: '新郎方', count: 58 },
          { id: 'g2', name: '新娘方', count: 52 },
          { id: 'g3', name: '同事', count: 10 },
        ],
      });
    }
  },

  async loadList() {
    if (this.data.loading && this.data.page > 1) return;

    const { page, pageSize, keyword, currentGroup } = this.data;
    this.setData({ loading: true });

    try {
      const list = await getGuestList({
        activityId: app.globalData.activityId,
        page,
        pageSize,
        keyword,
        group: currentGroup,
      });

      const newList = list || [];
      this.setData({
        list: page === 1 ? newList : [...this.data.list, ...newList],
        hasMore: newList.length >= pageSize,
        loading: false,
      });
    } catch (err) {
      // Mock 数据
      if (page === 1) {
        const mockList = this._getMockList();
        this.setData({ list: mockList, hasMore: false, loading: false });
      } else {
        this.setData({ loading: false });
      }
    }
  },

  _getMockList() {
    const names = ['王明', '赵丽', '刘强', '陈晓', '杨洋', '张涛', '李娜', '黄磊', '周杰', '吴婷'];
    const groups = ['新郎方', '新娘方', '同事'];
    return names.map((name, i) => ({
      id: `guest_${i + 1}`,
      name,
      phone: `138${String(10000000 + i * 1234567).slice(0, 8)}`,
      tableName: `${Math.floor(i / 4) + 1}号桌`,
      group: groups[i % 3],
      checkedIn: i < 6,
      remark: '',
    }));
  },

  // ========== 搜索与筛选 ==========

  onSearchInput: debounce(function (e) {
    const keyword = e.detail.value.trim();
    this.setData({ keyword, page: 1, list: [], hasMore: true });
    this.loadList();
  }, 500),

  onClearSearch() {
    this.setData({ keyword: '', page: 1, list: [], hasMore: true });
    this.loadList();
  },

  onGroupFilter(e) {
    const { group } = e.currentTarget.dataset;
    this.setData({
      currentGroup: group,
      page: 1,
      list: [],
      hasMore: true,
    });
    this.loadList();
  },

  // ========== 新增/编辑来宾 ==========

  showAddGuest() {
    this.setData({
      showEditModal: true,
      editMode: 'add',
      editingGuest: null,
      form: { name: '', phone: '', tableName: '', group: '' },
    });
  },

  showEditGuest(e) {
    const { index } = e.currentTarget.dataset;
    const guest = this.data.list[index];
    if (!guest) return;

    this.setData({
      showEditModal: true,
      editMode: 'edit',
      editingGuest: guest,
      form: {
        name: guest.name,
        phone: guest.phone,
        tableName: guest.tableName,
        group: guest.group,
      },
    });
  },

  closeEditModal() {
    this.setData({ showEditModal: false, submitting: false });
  },

  onFormInput(e) {
    const { field } = e.currentTarget.dataset;
    this.setData({ [`form.${field}`]: e.detail.value });
  },

  async submitForm() {
    const { form, editMode, editingGuest } = this.data;

    if (!form.name.trim()) {
      wx.showToast({ title: '请输入来宾姓名', icon: 'none' });
      return;
    }

    this.setData({ submitting: true });

    try {
      if (editMode === 'add') {
        await addGuest({
          activityId: app.globalData.activityId,
          ...form,
        });
        wx.showToast({ title: '添加成功', icon: 'success' });
      } else {
        await editGuest(editingGuest.id, form);
        wx.showToast({ title: '修改成功', icon: 'success' });
      }

      this.closeEditModal();
      this.setData({ page: 1, list: [], hasMore: true });
      this.loadList();
      this.loadGroups();  // 刷新分组计数
    } catch (err) {
      wx.showToast({ title: err.message || '操作失败', icon: 'none' });
      this.setData({ submitting: false });
    }
  },

  // ========== 删除来宾 ==========

  onDeleteGuest(e) {
    const { index } = e.currentTarget.dataset;
    const guest = this.data.list[index];
    if (!guest) return;

    wx.showModal({
      title: '确认删除',
      content: `确定删除来宾「${guest.name}」？此操作不可恢复。`,
      confirmColor: '#E24B4A',
      success: async (res) => {
        if (!res.confirm) return;

        try {
          await deleteGuest(guest.id);
          wx.showToast({ title: '已删除', icon: 'success' });
          const list = [...this.data.list];
          list.splice(index, 1);
          this.setData({ list });
          this.loadGroups();
        } catch (err) {
          wx.showToast({ title: err.message || '删除失败', icon: 'none' });
        }
      },
    });
  },

  // ========== 拨打电话 ==========

  callGuest(e) {
    const { phone } = e.currentTarget.dataset;
    if (phone) {
      wx.makePhoneCall({ phoneNumber: phone });
    }
  },

  // ========== 批量导入 ==========

  showImportPanel() {
    wx.showActionSheet({
      itemList: ['从 Excel / CSV 导入', '查看导入模板格式'],
      success: (res) => {
        if (res.tapIndex === 0) {
          this.doImport();
        } else {
          wx.showModal({
            title: '导入模板格式',
            content: '每行一条来宾，字段用逗号分隔：\n姓名,手机号,桌位,分组\n\n示例：\n王明,13800138001,3号桌,新郎方\n赵丽,13800138002,3号桌,新娘方',
            showCancel: false,
            confirmText: '知道了',
          });
        }
      },
    });
  },

  async doImport() {
    wx.chooseMessageFile({
      count: 1,
      type: 'file',
      extension: ['csv', 'xlsx', 'xls'],
      success: async (res) => {
        const filePath = res.tempFiles[0].path;
        wx.showToast({ title: '解析中...', icon: 'loading', duration: 30000 });

        try {
          // 实际项目中应使用第三方库解析 Excel/CSV
          // 此处仅展示流程：读取文件 → 解析 → 调用 API
          const { importGuests } = require('../../../services/admin');
          // Mock: 实际需根据文件格式解析
          // const guests = parseExcel(filePath);
          // await importGuests(app.globalData.activityId, guests);

          wx.showToast({ title: '导入功能需后端支持文件解析', icon: 'none', duration: 3000 });
        } catch (err) {
          wx.showToast({ title: err.message || '导入失败', icon: 'none' });
        }
      },
      fail: () => {
        // 用户取消选择
      },
    });
  },
});
