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
    loading: false,
    // 简化的缓存机制：只缓存所有笔记
    allNotes: [], // 缓存所有笔记
    notesCacheTimestamp: 0, // 缓存时间戳
    cacheExpireTime: 5 * 60 * 1000 // 缓存过期时间：5分钟
  },

  onLoad() {
    console.log('index页面加载')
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
    console.log('index页面显示，needRefreshNotes:', app.globalData.needRefreshNotes)
    
    // 每次显示页面时都检查是否需要刷新
    if (app.globalData.needRefreshNotes) {
      console.log('检测到需要刷新笔记列表')
      this.setData({ page: 1 })
      
      // 如果有新笔记数据，直接添加到缓存
      if (app.globalData.newNoteData) {
        console.log('添加新笔记到缓存:', app.globalData.newNoteData)
        this.addNoteToCache(app.globalData.newNoteData)
        this.loadCategories()
        this.filterAndDisplayNotes()
        app.globalData.newNoteData = null
      } else {
        // 编辑模式或需要强制刷新：重新加载数据
        console.log('编辑模式或强制刷新：重新加载数据')
        this.loadCategories()
        this.loadNotes(true) // 强制刷新
      }
      
      app.globalData.needRefreshNotes = false
    } else {
      // 如果没有缓存或缓存过期，重新加载
      if (!this.isCacheValid()) {
        console.log('缓存无效，重新加载')
        this.loadNotes(true)
      } else {
        // 缓存有效，直接筛选显示
        this.filterAndDisplayNotes()
      }
    }
  },

  // 页面激活事件（从其他页面返回时触发）
  onTabItemTap() {
    console.log('Tab被点击，检查是否需要刷新')
    // 每次Tab被点击时都检查是否需要刷新
    if (app.globalData.needRefreshNotes) {
      console.log('Tab点击检测到需要刷新笔记列表')
      this.setData({ page: 1 })
      
      // 如果有新笔记数据，直接添加到缓存
      if (app.globalData.newNoteData) {
        console.log('Tab点击添加新笔记到缓存:', app.globalData.newNoteData)
        this.addNoteToCache(app.globalData.newNoteData)
        this.loadCategories()
        this.filterAndDisplayNotes()
        app.globalData.newNoteData = null
      } else {
        // 编辑模式或需要强制刷新：重新加载数据
        console.log('Tab点击编辑模式或强制刷新：重新加载数据')
        this.loadCategories()
        this.loadNotes(true) // 强制刷新
      }
      
      app.globalData.needRefreshNotes = false
    }
  },

  onPullDownRefresh() {
    this.setData({
      page: 1
    }, () => {
      this.clearCache() // 清除缓存
      this.loadNotes(true).then(() => { // 强制刷新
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
      page: 1
    }, () => {
      // 直接从缓存筛选并显示
      this.filterAndDisplayNotes()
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
  loadNotes(forceRefresh = false) {
    // 检查是否需要从后端加载所有笔记
    if (forceRefresh || !this.isCacheValid()) {
      this.loadAllNotesFromBackend()
      return
    }

    // 从缓存中筛选并显示笔记
    this.filterAndDisplayNotes()
  },

  // 从后端加载所有笔记
  loadAllNotesFromBackend() {
    this.setData({ loading: true })

    wx.request({
      url: `${app.globalData.baseUrl}/notes?page=1&page_size=1000`, // 获取所有笔记
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('加载所有笔记响应:', res.data)
        if (res.statusCode === 200) {
          const { notes = [] } = res.data.data || {}
          console.log('获取到所有笔记数量:', notes.length)
          
          // 缓存所有笔记到本地和全局
          this.setData({
            allNotes: notes,
            notesCacheTimestamp: Date.now()
          })
          
          // 同时更新全局缓存
          app.updateNotesCache(notes)
          
          // 筛选并显示当前分类的笔记
          this.filterAndDisplayNotes()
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

  // 从缓存中筛选并显示笔记
  filterAndDisplayNotes() {
    let filteredNotes = [...this.data.allNotes]
    
    // 按分类筛选
    if (this.data.selectedCategoryId && this.data.selectedCategoryId !== 0) {
      filteredNotes = filteredNotes.filter(note => note.category_id === this.data.selectedCategoryId)
    }
    
    // 按关键词搜索
    if (this.data.keyword) {
      const keyword = this.data.keyword.toLowerCase()
      filteredNotes = filteredNotes.filter(note => 
        note.title.toLowerCase().includes(keyword) || 
        note.content.toLowerCase().includes(keyword)
      )
    }
    
    // 按时间排序（最新的在前）
    filteredNotes.sort((a, b) => new Date(b.updated_at) - new Date(a.updated_at))
    
    // 分页处理
    const startIndex = (this.data.page - 1) * this.data.pageSize
    const endIndex = startIndex + this.data.pageSize
    const pageNotes = filteredNotes.slice(startIndex, endIndex)
    
    // 如果是第一页，直接设置；如果是加载更多，追加到现有列表
    const newNotes = this.data.page === 1 ? pageNotes : [...this.data.notes, ...pageNotes]
    
    this.setData({
      notes: newNotes,
      hasMore: endIndex < filteredNotes.length
    })
    
    console.log('筛选显示笔记:', {
      total: this.data.allNotes.length,
      filtered: filteredNotes.length,
      displayed: newNotes.length,
      page: this.data.page,
      category: this.data.selectedCategoryId,
      keyword: this.data.keyword
    })
  },

  // 加载更多笔记
  loadMoreNotes() {
    this.setData({
      page: this.data.page + 1
    }, () => {
      // 直接从缓存中加载更多
      this.filterAndDisplayNotes()
    })
  },

  // 检查缓存是否有效
  isCacheValid() {
    if (this.data.allNotes.length === 0) {
      return false
    }
    
    const now = Date.now()
    const isExpired = (now - this.data.notesCacheTimestamp) > this.data.cacheExpireTime
    
    return !isExpired
  },

  // 清除缓存
  clearCache() {
    this.setData({
      allNotes: [],
      notesCacheTimestamp: 0
    })
    console.log('清除所有笔记缓存')
  },

  // 添加笔记到缓存
  addNoteToCache(note) {
    const allNotes = [...this.data.allNotes, note]
    this.setData({
      allNotes,
      notesCacheTimestamp: Date.now()
    })
    console.log('添加笔记到缓存:', note.id)
  },

  // 更新缓存中的笔记
  updateNoteInCache(updatedNote) {
    const allNotes = this.data.allNotes.map(note => 
      note.id === updatedNote.id ? updatedNote : note
    )
    this.setData({
      allNotes,
      notesCacheTimestamp: Date.now()
    })
    
    // 同时更新全局缓存
    app.updateNotesCache(allNotes)
    
    console.log('更新笔记缓存:', updatedNote.id)
  },

  // 从缓存中删除笔记
  removeNoteFromCache(noteId) {
    const allNotes = this.data.allNotes.filter(note => note.id !== noteId)
    this.setData({
      allNotes,
      notesCacheTimestamp: Date.now()
    })
    console.log('从缓存中删除笔记:', noteId)
  },

  // 更新缓存中笔记的分类（删除分类时使用）
  updateNotesCategoryInCache(deletedCategoryId, targetCategoryId = null) {
    const allNotes = this.data.allNotes.map(note => {
      if (note.category_id === deletedCategoryId) {
        if (targetCategoryId) {
          // 移动到目标分类
          return { ...note, category_id: targetCategoryId }
        } else {
          // 删除笔记（返回null，后续会被过滤掉）
          return null
        }
      }
      return note
    }).filter(note => note !== null) // 过滤掉被删除的笔记
    
    this.setData({
      allNotes,
      notesCacheTimestamp: Date.now()
    })
    console.log('更新缓存中笔记分类，删除分类ID:', deletedCategoryId, '目标分类ID:', targetCategoryId)
  },

  // 点击分类
  onCategoryTap(e) {
    const categoryId = parseInt(e.currentTarget.dataset.id)
    
    this.setData({
      selectedCategoryId: categoryId,
      page: 1,
      keyword: '',  // 切换分类时清空搜索关键词
      searchKeyword: ''  // 同时清空搜索输入框的值
    }, () => {
      // 直接从缓存筛选并显示
      this.filterAndDisplayNotes()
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
          // 只重新加载分类列表，不清除笔记缓存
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
          
          // 如果删除的是当前选中的分类，重置选中状态为"全部"
          if (this.data.selectedCategoryId === editingCategory.id) {
            this.setData({ 
              selectedCategoryId: null,
              page: 1,
              keyword: '',
              searchKeyword: ''
            })
          }
          
          // 更新缓存中的笔记分类
          const targetCategoryId = deleteOption === 'move' ? selectedTargetCategory.id : null
          this.updateNotesCategoryInCache(editingCategory.id, targetCategoryId)
          
          // 重新加载分类列表
          this.loadCategories()
          
          // 从缓存中筛选并显示笔记
          this.filterAndDisplayNotes()
          this.hideDeleteModal()
          
          console.log('删除分类后刷新完成，当前选中分类:', this.data.selectedCategoryId)
        } else {
          wx.showToast({
            title: res.data.error || '删除失败',
            icon: 'none'
          })
        }
      },
      fail: (error) => {
        console.error('删除分类失败:', error)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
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

  // 删除笔记（逻辑删除）
  onDeleteNote(e) {
    const note = e.currentTarget.dataset.note
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条笔记吗？删除后可在回收站中恢复。',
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
                // 从缓存中移除笔记（逻辑删除）
                this.removeNoteFromCache(note.id)
                
                // 重新筛选并显示
                this.filterAndDisplayNotes()
                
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
      page: 1
    }, () => {
      // 清除缓存并强制刷新
      this.clearCache()
      // 同时刷新分类和笔记列表
      Promise.all([
        this.loadCategories(),
        this.loadNotes(true) // 强制刷新
      ]).finally(() => {
        this.setData({
          refreshing: false
        })
      })
    })
  }
})