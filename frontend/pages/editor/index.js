// pages/editor/index.js
const app = getApp()

Page({
  data: {
    isEditing: false,
    note: {
      title: '',
      content: '',
      category_id: null
    },
    categories: [],
    categoryIndex: 0,
    showFeaturePanel: false,
    loading: false,
    loadingText: '',
    isContentChanged: false, // 添加内容修改标记
    showLinkImportModal: false, // 链接导入弹窗
    importUrl: '' // 导入链接
  },

  // 添加一个标记来避免重复提示
  skipSaveCheck: false,

  onLoad(options) {
    // 如果是编辑模式
    if (options.id) {
      this.setData({ isEditing: true })
      this.loadNote(options.id)
    } else {
      // 如果是新建模式，检查是否有预设的分类ID
      const categoryId = options.category_id ? parseInt(options.category_id) : null
      if (categoryId) {
        this.setData({
          'note.category_id': categoryId
        })
      }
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
          const categories = res.data.data
          // 确保至少有一个默认分类
          if (categories.length === 0) {
            categories.push({
              id: 0,
              name: '默认分类'
            })
          }

          // 找到当前笔记分类的索引
          let categoryIndex = 0
          if (this.data.note.category_id) {
            const index = categories.findIndex(c => c.id === this.data.note.category_id)
            if (index !== -1) {
              categoryIndex = index
            }
          }

          this.setData({ 
            categories,
            categoryIndex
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
          this.setData({ note }, () => {
            // 加载笔记后重新设置分类索引
            if (this.data.categories.length > 0) {
              const categoryIndex = this.data.categories.findIndex(
                c => c.id === note.category_id
              )
              if (categoryIndex !== -1) {
                this.setData({ categoryIndex })
              }
            }
          })
        }
      }
    })
  },

  // 标题输入
  onTitleInput(e) {
    this.setData({
      'note.title': e.detail.value,
      isContentChanged: true
    })
  },

  // 点击内容区域
  onContentTap() {
    this.setData({ isEditing: true })
  },

  // 内容输入
  onContentInput(e) {
    this.setData({
      'note.content': e.detail.value,
      isContentChanged: true
    })
  },

  // 分类选择
  onCategoryChange(e) {
    const index = parseInt(e.detail.value)
    const category = this.data.categories[index]
    this.setData({
      categoryIndex: index,
      'note.category_id': category.id,
      isContentChanged: true
    })
  },

  // 取消编辑
  onCancel() {
    if (this.data.isContentChanged && !this.skipSaveCheck) {
      wx.showModal({
        title: '提示',
        content: '您有未保存的修改，是否保存？',
        confirmText: '保存',
        cancelText: '不保存',
        success: (res) => {
          if (res.confirm) {
            // 用户点击保存
            this.onSave()
          } else {
            // 用户选择不保存，设置标记并返回
            this.skipSaveCheck = true
            this.navigateBack()
          }
        }
      })
    } else {
      this.navigateBack()
    }
  },

  // 返回上一页
  navigateBack() {
    wx.navigateBack({
      delta: 1
    })
  },

  // 保存笔记
  onSave() {
    const { note } = this.data
    if (!note.title || !note.content) {
      wx.showToast({
        title: '标题和内容不能为空',
        icon: 'none'
      })
      return
    }

    this.setData({ loading: true })

    const url = note.id ? 
      `${app.globalData.baseUrl}/notes/${note.id}` :
      `${app.globalData.baseUrl}/notes`

    const method = note.id ? 'PUT' : 'POST'

    wx.request({
      url,
      method,
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        title: note.title,
        content: note.content,
        category_id: note.category_id || this.data.categories[0].id // 确保有分类ID
      },
      success: (res) => {
        if (res.statusCode === 200 || res.statusCode === 201) {
          this.setData({ isContentChanged: false }) // 重置修改标记
          wx.showToast({
            title: '保存成功',
            icon: 'success'
          })
          // 设置需要刷新笔记列表的标记
          app.globalData.needRefreshNotes = true
          // 延迟返回，让用户看到保存成功的提示
          setTimeout(() => {
            this.skipSaveCheck = true // 设置跳过标记，避免重复提示
            this.navigateBack()
          }, 1500)
        } else {
          wx.showToast({
            title: res.data.error || '保存失败',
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
        this.setData({ loading: false })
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
            title: '生成摘要',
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

  // 生成思维导图
  onGenerateMindmap() {
    const { note } = this.data
    if (!note.title || !note.content) {
      wx.showToast({
        title: '请先输入标题和内容',
        icon: 'none'
      })
      return
    }

    this.setData({ 
      loading: true,
      loadingText: '正在生成思维导图...',
      showFeaturePanel: false
    })

    wx.request({
      url: `${app.globalData.baseUrl}/mindmap`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        title: note.title,
        content: note.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showModal({
            title: '思维导图',
            content: JSON.stringify(res.data.data, null, 2),
            showCancel: false
          })
        } else {
          wx.showToast({
            title: res.data.error || '生成思维导图失败',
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

  // 选择图片
  onChooseImage() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 9,
      mediaType: ['image'],
      sourceType: ['album'],
      success: (res) => {
        // 处理选择的图片
        this.uploadImages(res.tempFiles)
      }
    })
  },

  // 上传图片
  uploadImages(tempFiles) {
    const { note } = this.data
    const uploadTasks = tempFiles.map(file => {
      return new Promise((resolve, reject) => {
        wx.uploadFile({
          url: `${app.globalData.baseUrl}/upload/image`,
          filePath: file.tempFilePath,
          name: 'file',
          header: {
            'Authorization': `Bearer ${app.globalData.token}`
          },
          success: (res) => {
            try {
              const data = JSON.parse(res.data)
              if (res.statusCode === 200) {
                resolve(data.data.url)
              } else {
                reject(new Error(data.error || '上传失败'))
              }
            } catch (e) {
              reject(new Error('解析响应失败'))
            }
          },
          fail: () => {
            reject(new Error('网络错误'))
          }
        })
      })
    })

    // 显示上传进度
    wx.showLoading({
      title: '正在上传...',
      mask: true
    })

    // 等待所有图片上传完成
    Promise.all(uploadTasks)
      .then(urls => {
        // 在当前光标位置插入图片
        const imageElements = urls.map(url => {
          const fullUrl = app.globalData.baseUrl.replace('/api/v1', '') + url
          return `<img src="${fullUrl}" style="max-width: 100%; height: auto; display: block; margin: 10px 0;"/>`
        }).join('\n')
        
        const content = note.content || ''
        const newContent = content + '\n' + imageElements
        
        this.setData({
          'note.content': newContent,
          isEditing: false // 插入图片后退出编辑模式
        })

        wx.showToast({
          title: '上传成功',
          icon: 'success'
        })
      })
      .catch(error => {
        wx.showToast({
          title: error.message,
          icon: 'none'
        })
      })
      .finally(() => {
        wx.hideLoading()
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

    wx.request({
      url: `${app.globalData.baseUrl}/ai/polish`,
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
          // 显示润色后的文本预览
          wx.showModal({
            title: '文本润色结果',
            content: res.data.data.content,
            confirmText: '应用',
            cancelText: '取消',
            success: (modalRes) => {
              if (modalRes.confirm) {
                // 用户点击应用，再次确认
                wx.showModal({
                  title: '确认应用',
                  content: '应用润色后将覆盖原有内容，是否继续？',
                  success: (confirmRes) => {
                    if (confirmRes.confirm) {
                      // 更新编辑器内容
                      this.setData({
                        'note.content': res.data.data.content
                      })
                    }
                  }
                })
              }
            }
          })
        } else {
          wx.showToast({
            title: res.data.error || '润色失败',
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

  // 格式化文本
  onFormat(e) {
    const format = e.currentTarget.dataset.format
    const { note } = this.data
    const content = note.content || ''
    let newContent = ''

    // 获取选中的文本
    const textArea = wx.createSelectorQuery().select('.content-textarea')
    textArea.fields({
      properties: ['value', 'cursor'],
      context: true
    }, function (res) {
      if (!res) return
      const value = res.value || ''
      const start = res.cursor || 0
      const end = res.cursor || 0
      const selectedText = value.substring(start, end)

      switch (format) {
        case 'bold':
          newContent = this.wrapText(content, start, end, 'strong', selectedText)
          break
        case 'italic':
          newContent = this.wrapText(content, start, end, 'em', selectedText)
          break
        case 'underline':
          newContent = this.wrapText(content, start, end, 'u', selectedText)
          break
        case 'header':
          newContent = this.wrapText(content, start, end, 'h3', selectedText)
          break
        case 'list':
          newContent = this.insertList(content, start)
          break
        case 'left':
        case 'center':
        case 'right':
          newContent = this.wrapText(content, start, end, 'p', selectedText, `text-align: ${format};`)
          break
      }

      this.setData({
        'note.content': newContent
      })
    }.bind(this)).exec()
  },

  // 包装文本
  wrapText(content, start, end, tag, selectedText, style = '') {
    const styleAttr = style ? ` style="${style}"` : ''
    const wrapper = `<${tag}${styleAttr}>${selectedText || '请输入文本'}</${tag}>`
    return content.slice(0, start) + wrapper + content.slice(end)
  },

  // 插入列表
  insertList(content, position) {
    const listItem = '<ul><li>列表项</li></ul>'
    return content.slice(0, position) + listItem + content.slice(position)
  },

  // 阻止事件冒泡
  stopPropagation() {
    // Do nothing
  },

  // 监听页面卸载
  onUnload() {
    // 页面卸载时的清理工作
    // 如果有未保存的修改且未设置跳过标记，提示用户
    if (this.data.isContentChanged && !this.skipSaveCheck) {
      wx.showModal({
        title: '提示',
        content: '您有未保存的修改，是否保存？',
        confirmText: '保存',
        cancelText: '不保存',
        success: (res) => {
          if (res.confirm) {
            this.onSave()
          }
        }
      })
    }
  },

  // 链接导入相关方法
  onLinkImport() {
    this.setData({
      showLinkImportModal: true,
      showFeaturePanel: false
    })
  },

  onImportUrlInput(e) {
    this.setData({
      importUrl: e.detail.value
    })
  },

  hideLinkImportModal() {
    this.setData({
      showLinkImportModal: false,
      importUrl: ''
    })
  },

  confirmLinkImport() {
    const { importUrl } = this.data
    
    if (!importUrl.trim()) {
      wx.showToast({
        title: '请输入链接地址',
        icon: 'none'
      })
      return
    }

    // 验证链接格式
    const isValid = this.isValidUrl(importUrl)
    
    if (!isValid) {
      wx.showToast({
        title: '请输入微信公众号、哔哩哔哩或抖音的有效链接',
        icon: 'none',
        duration: 3000
      })
      return
    }

    this.setData({
      loading: true,
      loadingText: '正在导入内容...',
      showLinkImportModal: false
    })

    // 调用后端API导入内容
    wx.request({
      url: `${app.globalData.baseUrl}/notes/fetch-content`,
      method: 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data: {
        url: importUrl,
        category_id: this.data.note.category_id
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const fetchedContent = res.data.data
          // 将获取的内容填充到编辑器中（不保存到数据库）
          this.setData({
            'note.title': fetchedContent.title || this.data.note.title,
            'note.content': fetchedContent.content || this.data.note.content,
            importUrl: '',
            isContentChanged: true // 标记内容已修改，需要保存
          })
          
          wx.showToast({
            title: '导入成功',
            icon: 'success'
          })
        } else {
          let errorMessage = res.data.message || '导入失败，请检查链接是否有效'
          
          // 特殊处理验证页面错误
          if (errorMessage.includes('verification') || errorMessage.includes('验证')) {
            errorMessage = '遇到验证页面，请稍后再试或尝试其他链接'
          }
          
          wx.showToast({
            title: errorMessage,
            icon: 'none',
            duration: 3000
          })
        }
      },
      fail: (error) => {
        console.error('链接导入失败:', error)
        wx.showToast({
          title: '网络错误，导入失败',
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

  // 验证URL格式
  isValidUrl(url) {
    // 检查是否是支持的平台链接
    const supportedPatterns = [
      /^https?:\/\/mp\.weixin\.qq\.com\/s\/[a-zA-Z0-9_-]+$/,  // 微信公众号
      /^https?:\/\/www\.bilibili\.com\/video\/[a-zA-Z0-9]+/,  // 哔哩哔哩
      /^https?:\/\/b23\.tv\/[a-zA-Z0-9]+/,                    // 哔哩哔哩短链接
      /^https?:\/\/www\.douyin\.com\/video\/[0-9]+/,          // 抖音
      /^https?:\/\/v\.douyin\.com\/[a-zA-Z0-9]+/,             // 抖音短链接
      /^https?:\/\/www\.iesdouyin\.com\/share\/video\/[0-9]+/ // 抖音分享链接
    ]
    
    return supportedPatterns.some(pattern => pattern.test(url))
  }
})