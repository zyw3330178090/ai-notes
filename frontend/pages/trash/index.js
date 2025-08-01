// pages/trash/index.js
Page({

  /**
   * 页面的初始数据
   */
  data: {
    deletedNotes: [],
    isEditing: false,
    selectedNotes: [],
    isAllSelected: false,
    page: 1,
    pageSize: 20,
    hasMore: true,
    loading: false
  },

  /**
   * 生命周期函数--监听页面加载
   */
  onLoad(options) {
    this.loadDeletedNotes();
  },

  /**
   * 生命周期函数--监听页面显示
   */
  onShow() {
    // 每次显示页面时重新加载数据
    this.setData({
      deletedNotes: [],
      page: 1,
      hasMore: true
    });
    this.loadDeletedNotes();
  },

  // 加载已删除的笔记
  loadDeletedNotes() {
    if (this.data.loading || !this.data.hasMore) return;

    this.setData({ loading: true });
    const token = wx.getStorageSync('token');
    
    wx.request({
      url: `http://localhost:8080/api/v1/notes/deleted?page=${this.data.page}&page_size=${this.data.pageSize}`,
      method: 'GET',
      header: {
        'Authorization': 'Bearer ' + token
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.data) {
          const newNotes = res.data.data.notes || [];
          const total = res.data.data.total || 0;
          
          // 格式化更新时间（作为删除时间显示）
          const formattedNotes = newNotes.map(note => ({
            ...note,
            deleted_at: this.formatDate(note.updated_at)
          }));

          this.setData({
            deletedNotes: [...this.data.deletedNotes, ...formattedNotes],
            hasMore: this.data.deletedNotes.length + newNotes.length < total,
            page: this.data.page + 1
          });
        } else if (res.statusCode === 401) {
          wx.removeStorageSync('token');
          wx.redirectTo({ url: '/pages/login/index' });
        }
      },
      fail: () => {
        wx.showToast({ title: '加载失败', icon: 'none' });
      },
      complete: () => {
        this.setData({ loading: false });
      }
    });
  },

  // 格式化日期
  formatDate(dateString) {
    if (!dateString) return '';
    const date = new Date(dateString);
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`;
  },

  // 返回上一页
  goBack() {
    wx.navigateBack();
  },

  // 开始编辑模式
  startEdit() {
    this.setData({
      isEditing: true,
      selectedNotes: [],
      isAllSelected: false
    });
  },

  // 取消编辑模式
  cancelEdit() {
    this.setData({
      isEditing: false,
      selectedNotes: [],
      isAllSelected: false
    });
  },

  // 切换选择状态
  toggleSelect(e) {
    const noteId = parseInt(e.currentTarget.dataset.id);
    const selectedNotes = [...this.data.selectedNotes];
    const index = selectedNotes.indexOf(noteId);
    
    if (index > -1) {
      selectedNotes.splice(index, 1);
    } else {
      selectedNotes.push(noteId);
    }
    

    
    this.setData({
      selectedNotes,
      isAllSelected: selectedNotes.length === this.data.deletedNotes.length
    });
  },

  // 切换全选状态
  toggleSelectAll() {
    if (this.data.isAllSelected) {
      this.setData({
        selectedNotes: [],
        isAllSelected: false
      });
    } else {
      const allIds = this.data.deletedNotes.map(note => note.id);
      this.setData({
        selectedNotes: allIds,
        isAllSelected: true
      });
    }
  },

  // 点击笔记项
  onNoteTap(e) {
    if (this.data.isEditing) return;
    
    const note = e.currentTarget.dataset.note;
    // 可以在这里添加查看笔记详情的逻辑
    wx.showToast({ title: '笔记已删除，无法查看', icon: 'none' });
  },

  

  // 批量恢复
  batchRestore() {
    if (this.data.selectedNotes.length === 0) return;

    wx.showModal({
      title: '确认恢复',
      content: `确定要恢复选中的 ${this.data.selectedNotes.length} 条笔记吗？`,
      success: (res) => {
        if (res.confirm) {
          this.performBatchRestore();
        }
      }
    });
  },

  // 执行批量恢复
  performBatchRestore() {
    const token = wx.getStorageSync('token');
    
    wx.request({
      url: 'http://localhost:8080/api/v1/notes/batch/restore',
      method: 'POST',
      header: {
        'Authorization': 'Bearer ' + token,
        'Content-Type': 'application/json'
      },
      data: {
        note_ids: this.data.selectedNotes
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({ title: '恢复成功', icon: 'success' });
          this.cancelEdit();
          
          // 通知首页需要刷新笔记列表
          const app = getApp();
          app.globalData.needRefreshNotes = true;
          app.globalData.needRefreshTrashIcon = true;
          
          // 重新加载数据
          this.setData({
            deletedNotes: [],
            page: 1,
            hasMore: true
          });
          this.loadDeletedNotes();
        } else {
          wx.showToast({ title: '恢复失败', icon: 'none' });
        }
      },
      fail: () => {
        wx.showToast({ title: '恢复失败', icon: 'none' });
      }
    });
  },

  // 批量删除
  batchDelete() {
    if (this.data.selectedNotes.length === 0) return;

    wx.showModal({
      title: '确认删除',
      content: `确定要彻底删除选中的 ${this.data.selectedNotes.length} 条笔记吗？此操作不可恢复！`,
      confirmText: '彻底删除',
      confirmColor: '#ff4757',
      success: (res) => {
        if (res.confirm) {
          this.performBatchDelete();
        }
      }
    });
  },

  // 执行批量删除
  performBatchDelete() {
    const token = wx.getStorageSync('token');
    
    wx.request({
      url: 'http://localhost:8080/api/v1/notes/batch/permanent-delete',
      method: 'POST',
      header: {
        'Authorization': 'Bearer ' + token,
        'Content-Type': 'application/json'
      },
      data: {
        note_ids: this.data.selectedNotes
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({ title: '删除成功', icon: 'success' });
          this.cancelEdit();
          
          // 通知首页需要刷新笔记列表
          const app = getApp();
          app.globalData.needRefreshNotes = true;
          app.globalData.needRefreshTrashIcon = true;
          
          // 重新加载数据
          this.setData({
            deletedNotes: [],
            page: 1,
            hasMore: true
          });
          this.loadDeletedNotes();
        } else {
          wx.showToast({ title: '删除失败', icon: 'none' });
        }
      },
      fail: () => {
        wx.showToast({ title: '删除失败', icon: 'none' });
      }
    });
  },

  /**
   * 页面上拉触底事件的处理函数
   */
  onReachBottom() {
    this.loadDeletedNotes();
  },

  /**
   * 页面相关事件处理函数--监听用户下拉动作
   */
  onPullDownRefresh() {
    this.setData({
      deletedNotes: [],
      page: 1,
      hasMore: true
    });
    this.loadDeletedNotes();
    wx.stopPullDownRefresh();
  }
}) 