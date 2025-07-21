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
    isEdit: false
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
        } else {
          wx.showToast({
            title: res.data.message || '获取笔记失败',
            icon: 'none'
          })
        }
      },
      fail: (err) => {
        console.error('获取笔记失败:', err)
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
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
    const allTags = [...existingTags, ...newTags]
    const uniqueTags = [...new Set(allTags)]

    this.setData({
      'note.tags': uniqueTags.join(','),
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

    this.setData({ loading: true })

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
        this.setData({ loading: false })
        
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
        this.setData({ loading: false })
        wx.showToast({
          title: '网络错误',
          icon: 'none'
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
  },

  // 页面卸载前检查是否有未保存的内容
  onUnload() {
    const { note, isEdit } = this.data
    if (!isEdit && (note.title || note.content)) {
      // 如果是新建笔记且有内容，可以提示用户
      console.log('页面卸载，可能有未保存的内容')
    }
  }
})