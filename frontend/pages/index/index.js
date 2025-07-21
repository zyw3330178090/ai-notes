// pages/index/index.js
const app = getApp()

Page({
  data: {
    notes: [],
    categories: [],
    selectedCategory: '',
    searchKeyword: '',
    loading: false,
    page: 1,
    pageSize: 10,
    hasMore: true,
    total: 0
  },

  onLoad(options) {
    this.loadNotes()
    this.loadCategories()
  },

  onShow() {
    // 每次显示页面时刷新笔记列表
    this.refreshNotes()
  },

  // 加载笔记列表
  loadNotes() {
    if (this.data.loading) return
    
    this.setData({ loading: true })
    
    const { page, pageSize, selectedCategory, searchKeyword } = this.data
    let url = `${app.globalData.baseUrl}/notes?page=${page}&page_size=${pageSize}`
    
    // 如果有搜索关键词
    if (searchKeyword) {
      url = `${app.globalData.baseUrl}/notes/search?keyword=${encodeURIComponent(searchKeyword)}&page=${page}&page_size=${pageSize}`
    }
    // 如果有分类筛选
    else if (selectedCategory) {
      url = `${app.globalData.baseUrl}/notes/category/${encodeURIComponent(selectedCategory)}?page=${page}&page_size=${pageSize}`
    }

    wx.request({
      url: url,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const { notes, total, page: currentPage, page_size } = res.data.data
          
          // 格式化时间
          const formattedNotes = notes.map(note => ({
            ...note,
            updated_at: this.formatTime(note.updated_at)
          }))
          
          this.setData({
            notes: page === 1 ? formattedNotes : [...this.data.notes, ...formattedNotes],
            total,
            hasMore: notes.length === page_size,
            loading: false
          })
        } else {
          wx.showToast({
            title: res.data.message || '获取笔记失败',
            icon: 'none'
          })
          this.setData({ loading: false })
        }
      },
      fail: (err) => {
        console.error('获取笔记失败:', err)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
        this.setData({ loading: false })
      }
    })
  },

  // 加载分类列表
  loadCategories() {
    // 从笔记中提取所有分类
    const categories = ['工作', '学习', '生活', '想法', '待办']
    this.setData({ categories })
  },

  // 刷新笔记列表
  refreshNotes() {
    this.setData({
      page: 1,
      hasMore: true,
      notes: []
    })
    this.loadNotes()
  },

  // 加载更多
  loadMore() {
    if (this.data.hasMore && !this.data.loading) {
      this.setData({
        page: this.data.page + 1
      })
      this.loadNotes()
    }
  },

  // 搜索输入
  onSearchInput(e) {
    this.setData({
      searchKeyword: e.detail.value
    })
  },

  // 执行搜索
  onSearch() {
    this.setData({
      page: 1,
      hasMore: true,
      notes: []
    })
    this.loadNotes()
  },

  // 分类选择
  onCategorySelect(e) {
    const category = e.currentTarget.dataset.category
    this.setData({
      selectedCategory: category,
      searchKeyword: '',
      page: 1,
      hasMore: true,
      notes: []
    })
    this.loadNotes()
  },

  // 点击笔记
  onNoteTap(e) {
    const note = e.currentTarget.dataset.note
    wx.navigateTo({
      url: `/pages/editor/index?id=${note.id}`
    })
  },

  // 编辑笔记
  onEditNote(e) {
    const note = e.currentTarget.dataset.note
    wx.navigateTo({
      url: `/pages/editor/index?id=${note.id}`
    })
  },

  // 删除笔记
  onDeleteNote(e) {
    const note = e.currentTarget.dataset.note
    
    wx.showModal({
      title: '确认删除',
      content: `确定要删除笔记"${note.title}"吗？`,
      success: (res) => {
        if (res.confirm) {
          this.deleteNote(note.id)
        }
      }
    })
  },

  // 删除笔记API调用
  deleteNote(noteId) {
    wx.request({
      url: `${app.globalData.baseUrl}/notes/${noteId}`,
      method: 'DELETE',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
          this.refreshNotes()
        } else {
          wx.showToast({
            title: res.data.message || '删除失败',
            icon: 'none'
          })
        }
      },
      fail: (err) => {
        console.error('删除笔记失败:', err)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      }
    })
  },

  // 添加笔记
  onAddNote() {
    wx.navigateTo({
      url: '/pages/editor/index'
    })
  },

  // 下拉刷新
  onPullDownRefresh() {
    this.refreshNotes()
    wx.stopPullDownRefresh()
  },

  // 上拉加载更多
  onReachBottom() {
    this.loadMore()
  },

  // 格式化时间
  formatTime(timeStr) {
    const date = new Date(timeStr)
    const now = new Date()
    const diff = now - date
    
    // 小于1分钟
    if (diff < 60000) {
      return '刚刚'
    }
    // 小于1小时
    if (diff < 3600000) {
      return `${Math.floor(diff / 60000)}分钟前`
    }
    // 小于24小时
    if (diff < 86400000) {
      return `${Math.floor(diff / 3600000)}小时前`
    }
    // 小于30天
    if (diff < 2592000000) {
      return `${Math.floor(diff / 86400000)}天前`
    }
    
    // 超过30天显示具体日期
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
  }
})