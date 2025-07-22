// pages/editor/index.js
const app = getApp()

Page({
  data: {
    isEditing: false,
    note: {
      title: '',
      content: '',
      category: null
    },
    categories: [],
    categoryIndex: 0,
    showFeaturePanel: false,
    loading: false,
    loadingText: ''
  },

  onLoad(options) {
    if (options.id) {
      this.setData({ isEditing: true })
      this.loadNote(options.id)
    }
    this.loadCategories()
  },

  // 加载分类列表
  loadCategories() {
    wx.request({
      url: `${app.globalData.baseUrl}/categories`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.setData({ 
            categories: res.data.data,
            // 如果是编辑模式，等待笔记加载完再设置categoryIndex
            categoryIndex: this.data.isEditing ? this.data.categoryIndex : 0
          })
        }
      }
    })
  },

  // 加载笔记
  loadNote(id) {
    wx.request({
      url: `${app.globalData.baseUrl}/notes/${id}`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const note = res.data.data
          // 找到当前分类的索引
          const categoryIndex = this.data.categories.findIndex(
            c => c.id === note.category_id
          )
          this.setData({ 
            note,
            categoryIndex: categoryIndex >= 0 ? categoryIndex : 0
          })
        }
      }
    })
  },

  // 标题输入
  onTitleInput(e) {
    this.setData({
      'note.title': e.detail.value
    })
  },

  // 内容输入
  onContentInput(e) {
    this.setData({
      'note.content': e.detail.value
    })
  },

  // 分类选择
  onCategoryChange(e) {
    const index = e.detail.value
    const category = this.data.categories[index]
    this.setData({
      categoryIndex: index,
      'note.category': category
    })
  },

  // 返回
  onBack() {
    wx.navigateBack()
  },

  // 保存笔记
  onSave() {
    const { note, isEditing, categories, categoryIndex } = this.data
    
    if (!note.title.trim()) {
      wx.showToast({
        title: '请输入标题',
        icon: 'none'
      })
      return
    }

    if (!note.content.trim()) {
      wx.showToast({
        title: '请输入内容',
        icon: 'none'
      })
      return
    }

    const data = {
      title: note.title,
      content: note.content,
      category_id: categories[categoryIndex].id
    }

    wx.request({
      url: `${app.globalData.baseUrl}/notes${isEditing ? '/' + note.id : ''}`,
      method: isEditing ? 'PUT' : 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data,
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({
            title: '保存成功',
            icon: 'success'
          })
          // 设置需要刷新的标记
          getApp().globalData.needRefreshNotes = true
          getApp().globalData.needRefreshCategories = true
          setTimeout(() => {
            wx.navigateBack()
          }, 1500)
        } else {
          wx.showToast({
            title: res.data.error || '保存失败',
            icon: 'none'
          })
        }
      }
    })
  },

  // 切换功能面板
  toggleFeaturePanel() {
    this.setData({
      showFeaturePanel: !this.data.showFeaturePanel
    })
  },

  // 生成摘要
  onGenerateSummary() {
    const { note } = this.data
    if (!note.content) {
      wx.showToast({
        title: '请先输入笔记内容',
        icon: 'none'
      })
      return
    }

    this.setData({ 
      loading: true,
      loadingText: '正在生成摘要...',
      showFeaturePanel: false
    })

    wx.request({
      url: `${app.globalData.baseUrl}/ai/summary`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        content: note.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showModal({
            title: '笔记摘要',
            content: res.data.data.summary,
            showCancel: false
          })
        } else {
          wx.showToast({
            title: res.data.error || '生成摘要失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ 
          loading: false,
          loadingText: ''
        })
      }
    })
  },

  // 生成标签
  onGenerateTags() {
    const { note } = this.data
    if (!note.content) {
      wx.showToast({
        title: '请先输入笔记内容',
        icon: 'none'
      })
      return
    }

    this.setData({ 
      loading: true,
      loadingText: '正在生成标签...',
      showFeaturePanel: false
    })

    wx.request({
      url: `${app.globalData.baseUrl}/ai/tags`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        content: note.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showModal({
            title: '推荐标签',
            content: res.data.data.tags.join(', '),
            showCancel: false
          })
        } else {
          wx.showToast({
            title: res.data.error || '生成标签失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ 
          loading: false,
          loadingText: ''
        })
      }
    })
  },

  // 生成思维导图
  onGenerateMindmap() {
    const { note } = this.data
    if (!note.content) {
      wx.showToast({
        title: '请先输入笔记内容',
        icon: 'none'
      })
      return
    }

    this.setData({ showFeaturePanel: false })

    // 跳转到思维导图页面
    wx.navigateTo({
      url: `/pages/mindmap/index?title=${encodeURIComponent(note.title)}&content=${encodeURIComponent(note.content)}`
    })
  },

  // 拍摄照片
  onTakePhoto() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['camera'],
      success: (res) => {
        // 处理拍摄的照片
        const tempFilePath = res.tempFiles[0].tempFilePath
        // TODO: 上传图片到服务器并插入笔记
        console.log('拍摄的照片:', tempFilePath)
      }
    })
  },

  // 选择照片
  onChooseImage() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 9,
      mediaType: ['image'],
      sourceType: ['album'],
      success: (res) => {
        // 处理选择的照片
        const tempFiles = res.tempFiles
        // TODO: 上传图片到服务器并插入笔记
        console.log('选择的照片:', tempFiles)
      }
    })
  },

  // 开始录音
  onStartRecord() {
    this.setData({ showFeaturePanel: false })
    // TODO: 实现录音功能
    wx.showToast({
      title: '功能开发中',
      icon: 'none'
    })
  },

  // 生成表格
  onGenerateTable() {
    this.setData({ showFeaturePanel: false })
    // TODO: 实现表格生成功能
    wx.showToast({
      title: '功能开发中',
      icon: 'none'
    })
  },

  // 文字识别
  onOCR() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        // TODO: 实现OCR功能
        console.log('待识别的图片:', res.tempFiles[0].tempFilePath)
        wx.showToast({
          title: '功能开发中',
          icon: 'none'
        })
      }
    })
  },

  // AI润色
  onPolishText() {
    const { note } = this.data
    if (!note.content) {
      wx.showToast({
        title: '请先输入笔记内容',
        icon: 'none'
      })
      return
    }

    this.setData({ 
      loading: true,
      loadingText: '正在润色文本...',
      showFeaturePanel: false
    })

    // TODO: 实现AI润色功能
    setTimeout(() => {
      this.setData({ 
        loading: false,
        loadingText: ''
      })
      wx.showToast({
        title: '功能开发中',
        icon: 'none'
      })
    }, 1000)
  },

  // 阻止事件冒泡
  stopPropagation() {
    // Do nothing
  }
})