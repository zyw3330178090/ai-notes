// pages/index/index.js
const app = getApp()

Page({
  data: {
    categories: [],
    notes: [],
    selectedCategoryId: null, // 修改为selectedCategoryId，与WXML保持一致
    page: 1,
    pageSize: 10,
    hasMore: true,
    keyword: '',
    searchKeyword: '', // 添加搜索输入框的值
    showCategoryModal: false,
    categoryName: '',
    editingCategory: null,
    refreshing: false,
    loading: false
  },

  onLoad() {
    // 检查登录状态
    const token = wx.getStorageSync('token')
    if (!token) {
      wx.redirectTo({
        url: '/pages/login/index'
      })
      return
    }
    app.globalData.token = token
    
    this.loadCategories()
    this.loadNotes()
  },

  onShow() {
    // 如果需要刷新笔记列表
    if (app.globalData.needRefreshNotes) {
      this.setData({ page: 1, notes: [] })
      // 重新加载分类列表和笔记列表
      this.loadCategories()
      this.loadNotes()
      app.globalData.needRefreshNotes = false
    }
  },

  onPullDownRefresh() {
    this.setData({
      page: 1,
      hasMore: true,
      notes: []
    }, () => {
      this.loadNotes().then(() => {
        wx.stopPullDownRefresh()
      })
    })
  },

  onScrollToLower() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadMoreNotes()
    }
  },

  // 搜索输入
  onSearchInput(e) {
    const value = e.detail.value || ''
    
    this.setData({
      keyword: value,
      searchKeyword: value
    })
  },

  // 执行搜索
  onSearch() {
    this.setData({
      page: 1,
      notes: [],
      hasMore: true
    }, () => {
      this.loadNotes()
    })
  },

  // 加载分类列表
  loadCategories() {
    wx.request({
      url: `${app.globalData.baseUrl}/categories?with_count=true`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.setData({
            categories: res.data.data || []
          })
        } else {
          console.error('加载分类失败:', res)
          wx.showToast({
            title: '加载分类失败',
            icon: 'none'
          })
        }
      },
      fail: (error) => {
        console.error('加载分类失败:', error)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      }
    })
  },

  // 加载笔记列表
  loadNotes() {
    if (!this.data.hasMore) return

    this.setData({ loading: true })

    let url = `${app.globalData.baseUrl}/notes?page=${this.data.page}&page_size=${this.data.pageSize}`
    
    // 修复分类筛选逻辑
    if (this.data.selectedCategoryId && this.data.selectedCategoryId !== 0) {
      url += `&category_id=${this.data.selectedCategoryId}`
    }
    
    if (this.data.keyword) {
      url += `&keyword=${encodeURIComponent(this.data.keyword)}`
    }

    wx.request({
      url,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const { notes = [], total = 0 } = res.data.data || {}
          this.setData({
            notes: this.data.page === 1 ? notes : [...this.data.notes, ...notes],
            hasMore: (this.data.page === 1 ? notes.length : this.data.notes.length + notes.length) < total
          })
        } else {
          console.error('加载笔记失败:', res)
          wx.showToast({
            title: '加载笔记失败',
            icon: 'none'
          })
        }
      },
      fail: (error) => {
        console.error('加载笔记失败:', error)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 加载更多笔记
  loadMoreNotes() {
    this.setData({
      page: this.data.page + 1
    }, () => {
      this.loadNotes()
    })
  },

  // 点击分类
  onCategoryTap(e) {
    const categoryId = parseInt(e.currentTarget.dataset.id)
    
    this.setData({
      selectedCategoryId: categoryId,
      page: 1,
      notes: [],
      hasMore: true,
      keyword: '',  // 切换分类时清空搜索关键词
      searchKeyword: ''  // 同时清空搜索输入框的值
    }, () => {
      this.loadNotes()
    })
  },

  // 长按分类
  onCategoryLongPress(e) {
    const category = e.currentTarget.dataset.category
    if (category) {
      this.setData({
        editingCategory: category,
        showCategoryMenu: true
      })
    }
  },

  // 显示添加分类弹窗
  showAddCategory() {
    this.setData({
      showCategoryModal: true,
      editingCategory: null,
      categoryName: ''
    })
  },

  // 点击编辑分类
  onEditCategory() {
    this.setData({
      showCategoryMenu: false,
      showCategoryModal: true,
      categoryName: this.data.editingCategory.name
    })
  },

  // 点击删除分类
  onDeleteCategory() {
    // 准备目标分类列表（排除当前分类）
    const targetCategories = this.data.categories.filter(
      c => c.id !== this.data.editingCategory.id
    )
    
    this.setData({
      showCategoryMenu: false,
      showDeleteModal: true,
      targetCategories,
      selectedTargetCategory: targetCategories[0] || null
    })
  },

  // 分类名称输入
  onCategoryNameInput(e) {
    this.setData({
      categoryName: e.detail.value
    })
  },

  // 确认分类操作（添加/编辑）
  confirmCategory() {
    const { categoryName, editingCategory } = this.data
    
    if (!categoryName.trim()) {
      wx.showToast({
        title: '请输入分类名称',
        icon: 'none'
      })
      return
    }

    const url = editingCategory
      ? `${app.globalData.baseUrl}/categories/${editingCategory.id}`
      : `${app.globalData.baseUrl}/categories`
    
    const method = editingCategory ? 'PUT' : 'POST'

    wx.request({
      url,
      method,
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data: {
        name: categoryName
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({
            title: `${editingCategory ? '编辑' : '添加'}成功`,
            icon: 'success'
          })
          this.loadCategories()
          this.hideCategoryModal()
        } else {
          wx.showToast({
            title: res.data.error || '操作失败',
            icon: 'none'
          })
        }
      }
    })
  },

  // 删除选项改变
  onDeleteOptionChange(e) {
    this.setData({
      deleteOption: e.detail.value
    })
  },

  // 目标分类改变
  onTargetCategoryChange(e) {
    const index = e.detail.value
    this.setData({
      selectedTargetCategory: this.data.targetCategories[index]
    })
  },

  // 确认删除分类
  confirmDelete() {
    const { editingCategory, deleteOption, selectedTargetCategory } = this.data
    
    if (deleteOption === 'move' && !selectedTargetCategory) {
      wx.showToast({
        title: '请选择目标分类',
        icon: 'none'
      })
      return
    }

    wx.request({
      url: `${app.globalData.baseUrl}/categories/${editingCategory.id}`,
      method: 'DELETE',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data: {
        move_to_id: deleteOption === 'move' ? selectedTargetCategory.id : null
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
          // 如果删除的是当前选中的分类，重置选中状态
          if (this.data.selectedCategoryId === editingCategory.id) {
            this.setData({ selectedCategoryId: null })
          }
          this.loadCategories()
          this.loadNotes()
          this.hideDeleteModal()
        } else {
          wx.showToast({
            title: res.data.error || '删除失败',
            icon: 'none'
          })
        }
      }
    })
  },

  // 隐藏分类菜单
  hideCategoryMenu() {
    this.setData({
      showCategoryMenu: false
    })
  },

  // 隐藏分类弹窗
  hideCategoryModal() {
    this.setData({
      showCategoryModal: false,
      editingCategory: null,
      categoryName: ''
    })
  },

  // 隐藏删除弹窗
  hideDeleteModal() {
    this.setData({
      showDeleteModal: false,
      editingCategory: null,
      selectedTargetCategory: null,
      deleteOption: 'move'
    })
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
      content: '确定要删除这条笔记吗？',
      success: (res) => {
        if (res.confirm) {
          wx.request({
            url: `${app.globalData.baseUrl}/notes/${note.id}`,
            method: 'DELETE',
            header: {
              'Authorization': `Bearer ${app.globalData.token}`
            },
            success: (res) => {
              if (res.statusCode === 200) {
                // 从列表中移除该笔记
                const notes = this.data.notes.filter(n => n.id !== note.id)
                this.setData({ notes })
                
                // 重新加载分类列表以更新数量
                this.loadCategories()

                wx.showToast({
                  title: '删除成功',
                  icon: 'success'
                })
              } else {
                wx.showToast({
                  title: res.data.error || '删除失败',
                  icon: 'none'
                })
              }
            },
            fail: () => {
              wx.showToast({
                title: '网络错误',
                icon: 'none'
              })
            }
          })
        }
      }
    })
  },

  // 添加笔记
  onAddNote() {
    wx.navigateTo({
      url: '/pages/editor/index'
    })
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
  },

  // 下拉刷新
  onRefresh() {
    this.setData({
      refreshing: true,
      page: 1,
      notes: [],
      hasMore: true
    }, () => {
      // 同时刷新分类和笔记列表
      Promise.all([
        this.loadCategories(),
        this.loadNotes()
      ]).finally(() => {
        this.setData({
          refreshing: false
        })
      })
    })
  }
})