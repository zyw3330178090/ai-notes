// pages/editor/index.js
const app = getApp()

Page({
  data: {
    noteId: null,
    note: {
      title: '',
      content: '',
      category: '',
      tags: ''
    },
    categories: ['工作', '学习', '生活', '想法', '待办'],
    tagsInput: '',
    loading: false,
    loadingText: '',
    isEdit: false,
    showFeaturePanel: false
  },

  onLoad(options) {
    if (options.id) {
      this.setData({
        noteId: options.id,
        isEdit: true
      })
      this.loadNote(options.id)
    }
  },

  // 加载笔记详情
  loadNote(noteId) {
    wx.request({
      url: `${app.globalData.baseUrl}/notes/${noteId}`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.setData({
            note: res.data.data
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

  // 切换功能面板
  toggleFeaturePanel() {
    this.setData({
      showFeaturePanel: !this.data.showFeaturePanel
    })
  },

  // 关闭功能面板
  closeFeaturePanel() {
    this.setData({
      showFeaturePanel: false
    })
  },

  // 阻止冒泡
  stopPropagation() {
    return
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

  // 生成思维导图（待实现）
  onGenerateMindmap() {
    wx.showToast({
      title: '功能开发中',
      icon: 'none'
    })
    this.setData({ showFeaturePanel: false })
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

  // 分类选择
  onCategorySelect(e) {
    const category = e.currentTarget.dataset.category
    this.setData({
      'note.category': category
    })
  },

  // 标签输入
  onTagsInput(e) {
    this.setData({
      tagsInput: e.detail.value
    })
  },

  // 添加标签
  onAddTag() {
    const { tagsInput, note } = this.data
    if (!tagsInput.trim()) return

    const newTags = tagsInput.trim().split(',').map(tag => tag.trim()).filter(tag => tag)
    const existingTags = note.tags ? note.tags.split(',') : []
    const allTags = [...new Set([...existingTags, ...newTags])]

    this.setData({
      'note.tags': allTags.join(','),
      tagsInput: ''
    })
  },

  // 删除标签
  onDeleteTag(e) {
    const index = e.currentTarget.dataset.index
    const { note } = this.data
    const tags = note.tags.split(',')
    tags.splice(index, 1)
    
    this.setData({
      'note.tags': tags.join(',')
    })
  },

  // 保存笔记
  onSave() {
    const { note, noteId, isEdit } = this.data
    
    // 验证标题
    if (!note.title.trim()) {
      wx.showToast({
        title: '请输入笔记标题',
        icon: 'none'
      })
      return
    }

    this.setData({ 
      loading: true,
      loadingText: '保存中...'
    })

    const url = isEdit 
      ? `${app.globalData.baseUrl}/notes/${noteId}`
      : `${app.globalData.baseUrl}/notes`
    
    const method = isEdit ? 'PUT' : 'POST'

    wx.request({
      url: url,
      method: method,
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        title: note.title,
        content: note.content,
        category: note.category,
        tags: note.tags
      },
      success: (res) => {
        if (res.statusCode === 200 || res.statusCode === 201) {
          wx.showToast({
            title: isEdit ? '更新成功' : '创建成功',
            icon: 'success'
          })
          
          // 返回上一页并刷新
          setTimeout(() => {
            wx.navigateBack()
          }, 1500)
        } else {
          wx.showToast({
            title: res.data.message || '保存失败',
            icon: 'none'
          })
        }
      },
      fail: (err) => {
        console.error('保存笔记失败:', err)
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

  // 取消编辑
  onCancel() {
    wx.showModal({
      title: '确认取消',
      content: '确定要取消编辑吗？未保存的内容将丢失。',
      success: (res) => {
        if (res.confirm) {
          wx.navigateBack()
        }
      }
    })
  }
})