// pages/editor/index.js
const app = getApp()

Page({
  data: {
    isEditing: false,
    note: {
      title: '',
      content: '',
      category_id: null,
      source_type: 'manual',
      source_url: ''
    },
    categories: [],
    categoryIndex: 0,
    showFeaturePanel: false,
    loading: false,
    loadingText: '',
    isContentChanged: false, // 添加内容修改标记
    showLinkImportModal: false, // 链接导入弹窗
    importUrl: '', // 导入链接
    importedFromUrl: false, // 标记是否从链接导入
    importedUrl: '', // 记录从哪个链接导入的URL
    // 录音相关状态
    isRecording: false,
    recordingDuration: 0,
    recordingTimer: null,
    showRecordingModal: false,
    recordingText: '点击开始录音',
    // 播客相关状态
    showPodcastModal: false,
    selectedVoice: 'Ethan',
    // 音频播放相关状态
    isAudioPlaying: false,
    currentAudioContext: null,
    showAudioControlModal: false,
    currentAudioPath: ''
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
    
    // 初始化录音管理器
    this.initRecorderManager()
  },

  // 初始化录音管理器
  initRecorderManager() {
    this.recorderManager = wx.getRecorderManager()
    
    // 监听录音开始事件
    this.recorderManager.onStart(() => {
      console.log('录音开始')
      this.setData({
        isRecording: true,
        recordingText: '录音中...',
        recordingDuration: 0
      })
      this.startRecordingTimer()
    })
    
    // 监听录音结束事件
    this.recorderManager.onStop((res) => {
      console.log('录音结束', res)
      this.setData({
        isRecording: false,
        recordingText: '处理中...',
        showRecordingModal: false
      })
      this.stopRecordingTimer()
      
      // 上传音频文件
      this.uploadAudioFile(res.tempFilePath)
    })
    
    // 监听录音错误事件
    this.recorderManager.onError((res) => {
      console.error('录音错误', res)
      this.setData({
        isRecording: false,
        recordingText: '录音失败',
        showRecordingModal: false
      })
      this.stopRecordingTimer()
      
      wx.showToast({
        title: '录音失败',
        icon: 'none'
      })
    })
  },

  // 开始录音计时器
  startRecordingTimer() {
    this.recordingTimer = setInterval(() => {
      this.setData({
        recordingDuration: this.data.recordingDuration + 1
      })
    }, 1000)
  },

  // 停止录音计时器
  stopRecordingTimer() {
    if (this.recordingTimer) {
      clearInterval(this.recordingTimer)
      this.recordingTimer = null
    }
  },

  // 格式化录音时长
  formatDuration(seconds) {
    const minutes = Math.floor(seconds / 60)
    const remainingSeconds = seconds % 60
    return `${minutes.toString().padStart(2, '0')}:${remainingSeconds.toString().padStart(2, '0')}`
  },

  // 上传音频文件
  uploadAudioFile(tempFilePath) {
    this.setData({
      loading: true,
      loadingText: '正在上传音频文件...'
    })

    wx.uploadFile({
      url: `${app.globalData.baseUrl}/upload/audio`,
      filePath: tempFilePath,
      name: 'file',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('上传响应:', res)
        if (res.statusCode === 200) {
          const data = JSON.parse(res.data)
          console.log('上传成功，数据:', data)
          if (data.data && data.data.url) {
            // 调用语音转文字API
            this.speechToText(data.data.url)
          } else {
            this.setData({ loading: false })
            wx.showToast({
              title: '上传失败：返回数据格式错误',
              icon: 'none'
            })
          }
        } else {
          console.error('上传失败，状态码:', res.statusCode, '响应:', res.data)
          this.setData({ loading: false })
          wx.showToast({
            title: `上传失败：${res.statusCode}`,
            icon: 'none'
          })
        }
      },
      fail: (err) => {
        console.error('上传失败', err)
        this.setData({ loading: false })
        wx.showToast({
          title: '上传失败',
          icon: 'none'
        })
      }
    })
  },

  // 语音转文字
  speechToText(audioURL) {
    this.setData({
      loadingText: '正在转换语音...'
    })

    wx.request({
      url: `${app.globalData.baseUrl}/ai/speech-to-text`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        audio_url: audioURL
      },
      success: (res) => {
        this.setData({ loading: false })
        
        if (res.statusCode === 200 && res.data.data && res.data.data.text) {
          const text = res.data.data.text
          
          // 显示转换结果预览
          wx.showModal({
            title: '语音转文字结果',
            content: text,
            confirmText: '插入',
            cancelText: '取消',
            success: (modalRes) => {
              if (modalRes.confirm) {
                // 插入到编辑器
                this.insertTextToEditor(text)
              }
            }
          })
        } else {
          wx.showToast({
            title: res.data.error || '转换失败',
            icon: 'none'
          })
        }
      },
      fail: (err) => {
        console.error('语音转文字失败', err)
        this.setData({ loading: false })
        wx.showToast({
          title: '转换失败',
          icon: 'none'
        })
      }
    })
  },

  // 插入文本到编辑器
  insertTextToEditor(text) {
    const { note } = this.data
    const currentContent = note.content || ''
    const newContent = currentContent + (currentContent ? '\n\n' : '') + text
    
    this.setData({
      'note.content': newContent,
      isContentChanged: true
    })
    
    wx.showToast({
      title: '已插入',
      icon: 'success'
    })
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

    // 统一使用普通接口，不再区分是否从链接导入
    let url, method, data

    url = note.id ? 
      `${app.globalData.baseUrl}/notes/${note.id}` :
      `${app.globalData.baseUrl}/notes`
    method = note.id ? 'PUT' : 'POST'
    data = {
      title: note.title,
      content: note.content,
      category_id: note.category_id || this.data.categories[0].id,
      source_type: note.source_type || 'manual',
      source_url: note.source_url || ''
    }

    wx.request({
      url,
      method,
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data,
      success: (res) => {
        if (res.statusCode === 200 || res.statusCode === 201) {
          this.setData({ 
            isContentChanged: false,
            importedFromUrl: false, // 重置导入标记
            importedUrl: '' // 清空导入的URL
          })
          
          // 如果是编辑模式且笔记内容发生变化，清空摘要缓存
          if (this.data.isEditing && this.data.isContentChanged) {
            app.clearNoteSummaryInCache(note.id)
            console.log('笔记内容已更新，清空摘要缓存')
          }
          
          wx.showToast({
            title: '保存成功',
            icon: 'success'
          })
          // 设置需要刷新笔记列表的标记
          app.globalData.needRefreshNotes = true
          app.globalData.newNoteData = res.data.data // 保存新创建的笔记数据
          console.log('设置needRefreshNotes为true，新笔记数据:', res.data.data)
          // 立即返回，不等待异步任务完成
          this.skipSaveCheck = true // 设置跳过标记，避免重复提示
          this.navigateBack()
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

    // 优先从缓存获取摘要
    const cachedNotes = app.getNotesFromCache()
    const cachedNote = cachedNotes.find(n => n.id === note.id)
    
    if (cachedNote && cachedNote.summary) {
      console.log('使用缓存的摘要')
      wx.showModal({
        title: '生成摘要',
        content: cachedNote.summary,
        showCancel: false
      })
      this.setData({ 
        loading: false,
        loadingText: ''
      })
      return
    }

    // 如果没有缓存摘要，调用API生成
    wx.request({
      url: `${app.globalData.baseUrl}/ai/summary`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        note_id: note.id
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const summary = res.data.data.summary
          
          // 更新缓存中的摘要
          app.updateNoteSummaryInCache(note.id, summary)
          
          wx.showModal({
            title: '生成摘要',
            content: summary,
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

    this.setData({ showFeaturePanel: false })

    // 跳转到思维导图页面
    wx.navigateTo({
      url: `/pages/mindmap/index?title=${encodeURIComponent(note.title)}&content=${encodeURIComponent(note.content)}`
    })
  },

  // 拍摄照片进行OCR识别
  onTakePhoto() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['camera'],
      success: (res) => {
        // 处理拍摄的照片进行OCR识别
        this.processImageOCR(res.tempFiles[0])
      }
    })
  },

  // 选择图片进行OCR识别
  onChooseImage() {
    this.setData({ showFeaturePanel: false })
    wx.chooseMedia({
      count: 1, // 只选择一张图片进行OCR
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        // 处理选择的图片进行OCR识别
        this.processImageOCR(res.tempFiles[0])
      }
    })
  },

  // 处理图片OCR识别
  processImageOCR(tempFile) {
    const { note } = this.data
    
    // 显示OCR处理进度
    wx.showLoading({
      title: '正在识别文字...',
      mask: true
    })

    // 将图片转换为base64
    wx.getFileSystemManager().readFile({
      filePath: tempFile.tempFilePath,
      encoding: 'base64',
      success: (res) => {
        // 获取图片格式
        const fileExtension = tempFile.tempFilePath.split('.').pop().toLowerCase()
        let imageFormat = 'jpeg' // 默认格式
        if (fileExtension === 'png') {
          imageFormat = 'png'
        } else if (fileExtension === 'webp') {
          imageFormat = 'webp'
        }

        // 调用OCR接口
        wx.request({
          url: `${app.globalData.baseUrl}/ai/ocr`,
          method: 'POST',
          header: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${app.globalData.token}`
          },
          data: {
            image_base64: res.data,
            image_format: imageFormat
          },
          success: (ocrRes) => {
            if (ocrRes.statusCode === 200) {
              const recognizedText = ocrRes.data.data.text
              
              if (recognizedText && recognizedText.trim()) {
                // 将识别的文字追加到笔记内容中
                const content = note.content || ''
                const newContent = content + '\n\n' + recognizedText
                
                this.setData({
                  'note.content': newContent,
                  isContentChanged: true // 标记内容已修改
                })

                wx.showToast({
                  title: '文字识别成功',
                  icon: 'success'
                })
              } else {
                wx.showToast({
                  title: '未识别到文字',
                  icon: 'none'
                })
              }
            } else {
              wx.showToast({
                title: ocrRes.data.error || '文字识别失败',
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
            wx.hideLoading()
          }
        })
      },
      fail: () => {
        wx.hideLoading()
        wx.showToast({
          title: '读取图片失败',
          icon: 'none'
        })
      }
    })
  },

  // 开始录音
  onStartRecord() {
    this.setData({ showFeaturePanel: false })
    
    // 检查录音权限
    wx.getSetting({
      success: (res) => {
        if (!res.authSetting['scope.record']) {
          // 没有录音权限，请求权限
          wx.authorize({
            scope: 'scope.record',
            success: () => {
              this.startRecording()
            },
            fail: () => {
              wx.showModal({
                title: '需要录音权限',
                content: '请在设置中开启录音权限',
                showCancel: false
              })
            }
          })
        } else {
          // 已有权限，开始录音
          this.startRecording()
        }
      }
    })
  },

  // 开始录音
  startRecording() {
    this.setData({
      showRecordingModal: true,
      recordingText: '准备录音...'
    })

    // 配置录音参数
    const options = {
      duration: 60000, // 最长录音时间，单位ms，这里设置60秒
      sampleRate: 16000, // 采样率
      numberOfChannels: 1, // 录音通道数
      encodeBitRate: 48000, // 编码码率
      format: 'mp3' // 音频格式
    }

    // 开始录音
    this.recorderManager.start(options)
  },

  // 停止录音
  stopRecording() {
    if (this.data.isRecording) {
      this.recorderManager.stop()
    }
  },

  // 隐藏录音弹窗
  hideRecordingModal() {
    if (this.data.isRecording) {
      // 如果正在录音，先停止录音
      this.recorderManager.stop()
    }
    this.setData({
      showRecordingModal: false,
      isRecording: false,
      recordingDuration: 0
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
        // 使用OCR功能识别图片中的文字
        this.processImageOCR(res.tempFiles[0])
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
                        'note.content': res.data.data.content,
                        isContentChanged: true // 标记内容已修改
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
    // 清理录音相关资源
    this.stopRecordingTimer()
    if (this.recorderManager) {
      this.recorderManager.stop()
    }
    
    // 清理音频上下文
    if (this.data.currentAudioContext) {
      this.data.currentAudioContext.stop()
      this.data.currentAudioContext.destroy()
      this.setData({
        currentAudioContext: null,
        currentAudioPath: '',
        isAudioPlaying: false
      })
    }
    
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
      importUrl: '',
      importedFromUrl: false, // 隐藏弹窗时重置导入标记
      importedUrl: ''
    })
  },

  confirmLinkImport() {
    const importUrl = this.data.importUrl.trim()
    
    if (!importUrl) {
      wx.showToast({
        title: '请输入链接地址',
        icon: 'none'
      })
      return
    }

    // 从文本中提取链接
    const extractedUrl = this.extractUrlFromText(importUrl)
    
    if (!extractedUrl) {
      wx.showToast({
        title: '未找到有效的链接，请检查输入内容',
        icon: 'none',
        duration: 3000
      })
      return
    }

    // 验证链接格式
    const isValid = this.isValidUrl(extractedUrl)
    
    if (!isValid) {
      wx.showToast({
        title: '请输入微信公众号或哔哩哔哩的有效链接',
        icon: 'none',
        duration: 3000
      })
      return
    }

    this.setData({
      loading: true,
      loadingText: '正在导入内容...',
      showLinkImportModal: false,
      importedFromUrl: true, // 标记从链接导入
      importedUrl: extractedUrl // 记录导入的URL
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
        url: extractedUrl,
        category_id: this.data.note.category_id
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const fetchedContent = res.data.data
          // 根据URL类型确定source_type
          let sourceType = 'manual'
          if (extractedUrl.includes('bilibili.com') || extractedUrl.includes('b23.tv')) {
            sourceType = 'bilibili'
          } else if (extractedUrl.includes('weixin.qq.com')) {
            sourceType = 'wechat'
          }

          // 将获取的内容填充到编辑器中（不保存到数据库）
          this.setData({
            'note.title': fetchedContent.title || this.data.note.title,
            'note.content': fetchedContent.content || this.data.note.content,
            'note.source_type': sourceType,
            'note.source_url': extractedUrl,
            importUrl: '',
            isContentChanged: true, // 标记内容已修改，需要保存
            importedFromUrl: true, // 标记从链接导入
            importedUrl: extractedUrl // 记录导入的URL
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

  // 从文本中提取链接
  extractUrlFromText(text) {
    // 支持的平台链接正则表达式
    const urlPatterns = [
      /https?:\/\/mp\.weixin\.qq\.com\/s\/[a-zA-Z0-9_-]+/g,  // 微信公众号
      /https?:\/\/www\.bilibili\.com\/video\/[a-zA-Z0-9]+/g,  // 哔哩哔哩
      /https?:\/\/b23\.tv\/[a-zA-Z0-9]+/g                     // 哔哩哔哩短链接
    ]
    
    // 遍历所有模式，找到第一个匹配的链接
    for (const pattern of urlPatterns) {
      const matches = text.match(pattern)
      if (matches && matches.length > 0) {
        return matches[0] // 返回第一个匹配的链接
      }
    }
    
    return null // 没有找到有效链接
  },

  // 验证URL格式
  isValidUrl(url) {
    // 检查是否是支持的平台链接
    const supportedPatterns = [
      /^https?:\/\/mp\.weixin\.qq\.com\/s\/[a-zA-Z0-9_-]+$/,  // 微信公众号
      /^https?:\/\/www\.bilibili\.com\/video\/[a-zA-Z0-9]+/,  // 哔哩哔哩
      /^https?:\/\/b23\.tv\/[a-zA-Z0-9]+/                     // 哔哩哔哩短链接
    ]
    
    return supportedPatterns.some(pattern => pattern.test(url))
  },

  // 生成播客相关方法
  onGeneratePodcast() {
    const { note } = this.data
    if (!note.title && !note.content) {
      wx.showToast({
        title: '请先输入标题或内容',
        icon: 'none'
      })
      return
    }

    this.setData({
      showPodcastModal: true,
      showFeaturePanel: false
    })
  },

  selectVoice(e) {
    const voice = e.currentTarget.dataset.voice
    this.setData({
      selectedVoice: voice
    })
  },

  hidePodcastModal() {
    this.setData({
      showPodcastModal: false
    })
  },

  confirmGeneratePodcast() {
    const { note, selectedVoice } = this.data
    
    if (!note.id) {
      wx.showToast({
        title: '请先保存笔记',
        icon: 'none'
      })
      return
    }

    this.setData({
      loading: true,
      loadingText: '正在生成播客...',
      showPodcastModal: false
    })

    // 调用后端API生成播客
    wx.request({
      url: `${app.globalData.baseUrl}/tts/generate`,
      method: 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/x-www-form-urlencoded'
      },
      data: {
        note_id: note.id,
        voice: selectedVoice
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const data = res.data.data
          
          if (data.status === 'ready') {
            // 播客已生成完成
            const audioPath = data.audio_path
            
            // 直接播放音频并显示控制界面
            this.playAudioWithControl(audioPath)
          } else if (data.status === 'generating') {
            // 播客正在生成中
            wx.showModal({
              title: '播客生成中',
              content: data.message || '播客正在生成中，请稍后重试',
              showCancel: false,
              confirmText: '确定'
            })
          } else {
            wx.showToast({
              title: '未知状态',
              icon: 'none'
            })
          }
        } else {
          wx.showToast({
            title: res.data.error || '生成播客失败',
            icon: 'none'
          })
        }
      },
      fail: (error) => {
        console.error('生成播客失败:', error)
        wx.showToast({
          title: '网络错误，生成失败',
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

  // 播放音频并显示控制界面
  playAudioWithControl(audioPath) {
    // 设置当前音频路径并显示控制弹窗
    this.setData({
      currentAudioPath: audioPath,
      showAudioControlModal: true
    })
    
    // 开始播放
    this.playAudio(audioPath)
  },

  // 播放音频
  playAudio(e) {
    // 从事件中获取音频路径，如果没有则使用传入的参数
    let audioPath = e
    if (e && e.currentTarget && e.currentTarget.dataset) {
      audioPath = e.currentTarget.dataset.audioPath
    }
    
    // 如果当前正在播放，则暂停
    if (this.data.isAudioPlaying && this.data.currentAudioContext) {
      this.pauseAudio()
      return
    }

    // 如果当前有音频上下文且已暂停，且是同一个音频文件，则继续播放
    if (this.data.currentAudioContext && !this.data.isAudioPlaying && this.data.currentAudioPath === audioPath) {
      this.data.currentAudioContext.play()
      return
    }

    // 修复URL路径：使用根路径而不是API路径来访问静态文件
    const baseUrl = app.globalData.baseUrl.replace('/api/v1', '')
    const audioUrl = `${baseUrl}/uploads/${audioPath}`
    
    console.log('播放音频URL:', audioUrl)
    
    // 创建音频上下文
    const audioContext = wx.createInnerAudioContext()
    audioContext.src = audioUrl
    
    // 设置当前音频路径
    this.setData({
      currentAudioPath: audioPath
    })
    
    audioContext.onPlay(() => {
      console.log('开始播放音频')
      this.setData({
        isAudioPlaying: true,
        currentAudioContext: audioContext
      })
      wx.showToast({
        title: '开始播放',
        icon: 'success',
        duration: 1000
      })
    })
    
    audioContext.onPause(() => {
      console.log('音频暂停')
      this.setData({
        isAudioPlaying: false
      })
      wx.showToast({
        title: '已暂停',
        icon: 'success',
        duration: 1000
      })
    })
    
    audioContext.onEnded(() => {
      console.log('音频播放结束')
      this.setData({
        isAudioPlaying: false,
        currentAudioContext: null,
        currentAudioPath: '',
        showAudioControlModal: false
      })
      wx.showToast({
        title: '播放完成',
        icon: 'success',
        duration: 1000
      })
    })
    
    audioContext.onError((res) => {
      console.error('音频播放错误:', res)
      this.setData({
        isAudioPlaying: false,
        currentAudioContext: null,
        currentAudioPath: '',
        showAudioControlModal: false
      })
      wx.showToast({
        title: '音频播放失败',
        icon: 'none'
      })
    })
    
    audioContext.play()
  },

  // 暂停音频
  pauseAudio() {
    if (this.data.currentAudioContext) {
      this.data.currentAudioContext.pause()
      this.setData({
        isAudioPlaying: false
      })
    }
  },

  // 停止音频
  stopAudio() {
    if (this.data.currentAudioContext) {
      this.data.currentAudioContext.stop()
      this.setData({
        isAudioPlaying: false,
        currentAudioContext: null,
        currentAudioPath: '',
        showAudioControlModal: false
      })
    }
  },

  // 隐藏音频控制弹窗
  hideAudioControlModal() {
    this.setData({
      showAudioControlModal: false
    })
  },

  // 下载音频文件
  downloadAudio(e) {
    // 从事件中获取音频路径，如果没有则使用传入的参数
    let audioPath = e
    if (e && e.currentTarget && e.currentTarget.dataset) {
      audioPath = e.currentTarget.dataset.audioPath
    }
    
    const baseUrl = app.globalData.baseUrl.replace('/api/v1', '')
    const audioUrl = `${baseUrl}/uploads/${audioPath}`
    
    console.log('下载音频URL:', audioUrl)
    
    wx.downloadFile({
      url: audioUrl,
      success: (res) => {
        if (res.statusCode === 200) {
          // 保存到相册或文件系统
          wx.saveFile({
            tempFilePath: res.tempFilePath,
            success: (saveRes) => {
              wx.showToast({
                title: '下载成功',
                icon: 'success'
              })
              console.log('文件保存路径:', saveRes.savedFilePath)
            },
            fail: (err) => {
              console.error('保存文件失败:', err)
              wx.showToast({
                title: '保存失败',
                icon: 'none'
              })
            }
          })
        }
      },
      fail: (err) => {
        console.error('下载失败:', err)
        wx.showToast({
          title: '下载失败',
          icon: 'none'
        })
      }
    })
  }
})