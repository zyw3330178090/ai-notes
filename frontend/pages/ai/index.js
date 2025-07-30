// pages/ai/index.js
const app = getApp()

Page({
  data: {
    messages: [],
    inputValue: '',
    loading: false,
    scrollToMessage: '',
    currentNoteId: null,
    currentNote: null,
    streamingMessage: '', // 当前正在流式输出的消息
    isStreaming: false    // 是否正在流式输出
  },

  onLoad(options) {
    // 如果从笔记页面跳转过来
    if (options.noteId) {
      this.setData({
        currentNoteId: options.noteId
      })
      this.loadNote(options.noteId)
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
          const note = res.data.data
          this.setData({
            currentNote: note
          })
          // 添加系统消息
          this.addMessage({
            role: 'system',
            content: `我已经加载了你的笔记"${note.title}"。你可以让我：\n1. 生成笔记摘要\n2. 回答笔记相关的问题`
          })
        }
      }
    })
  },

  // 生成笔记摘要
  generateSummary() {
    const { currentNote } = this.data
    if (!currentNote) return

    this.setData({ loading: true })
    wx.request({
      url: `${app.globalData.baseUrl}/ai/summary`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        content: currentNote.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.addMessage({
            role: 'assistant',
            content: res.data.data.summary
          })
        } else {
          this.addMessage({
            role: 'assistant',
            content: '抱歉，生成摘要失败：' + (res.data.error || '未知错误')
          })
        }
      },
      fail: () => {
        this.addMessage({
          role: 'assistant',
          content: '抱歉，网络错误，请稍后再试。'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 处理用户输入
  handleUserInput(e) {
    this.onInput(e)
  },

  // 发送消息
  onSend() {
    const { inputValue, loading, isStreaming } = this.data
    if (!inputValue.trim() || loading || isStreaming) return

    // 添加用户消息
    this.addMessage({
      role: 'user',
      content: inputValue
    })

    // 清空输入框
    this.setData({ inputValue: '' })

    // 处理特殊命令
    const command = inputValue.trim().toLowerCase()
    if (command === '生成摘要' || command === '总结') {
      this.generateSummary()
      return
    }

    // 使用流式聊天接口
    this.chatWithStream()
  },

  // 流式聊天
  chatWithStream() {
    this.setData({ 
      loading: true, 
      isStreaming: true,
      streamingMessage: '' 
    })

    // 模拟流式效果，因为微信小程序不支持真正的流式接收
    // 先获取完整响应，然后模拟流式显示
    const requestTask = wx.request({
      url: `${app.globalData.baseUrl}/ai/chat/stream`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`,
        'Accept': 'text/event-stream'
      },
      data: {
        messages: this.data.messages
      },
      success: (res) => {
        if (res.statusCode === 401) {
          // token失效，清除存储并跳转到登录页
          wx.removeStorageSync('token')
          app.globalData.token = null
          app.globalData.userInfo = null
          wx.redirectTo({
            url: '/pages/login/index'
          })
          this.handleStreamError('未授权')
          return
        }
        
        if (res.statusCode >= 200 && res.statusCode < 300) {
          // 添加一个空的助手消息用于流式更新
          const assistantMessage = {
            role: 'assistant',
            content: ''
          }
          this.addMessage(assistantMessage)
          
          // 处理流式响应
          const responseText = res.data
          console.log('收到流式响应:', responseText)
          
          // 按行分割响应
          const lines = responseText.split('\n')
          let fullContent = ''
          
          for (const line of lines) {
            if (line.startsWith('data: ')) {
              const data = line.substring(6) // 移除 'data: ' 前缀
              if (data.startsWith('[ERROR]')) {
                this.handleStreamError(data.substring(7))
                return
              } else if (data.startsWith('[TIMEOUT]')) {
                this.handleStreamError(data.substring(9))
                return
              } else if (data === '[DONE]') {
                // 流式输出完成信号
                break
              } else if (data.trim()) {
                // 累积内容
                fullContent += data
              }
            }
          }
          
          // 模拟流式显示效果
          if (fullContent) {
            this.simulateStreamingDisplay(fullContent)
          } else {
            this.handleStreamComplete()
          }
        } else {
          this.handleStreamError('请求失败')
        }
      },
      fail: (err) => {
        this.handleStreamError(err.errMsg || '网络错误')
      }
    })

    // 保存请求任务，以便可以取消
    this.currentRequestTask = requestTask
  },

  // 模拟流式显示效果
  simulateStreamingDisplay(fullContent) {
    // 处理连续的换行符，将\n\n\n转换为实际的换行
    const processedContent = fullContent.replace(/\\n/g, '\n')
    const chunkSize = 3 // 每次显示3个字符
    let currentIndex = 0
    
    const displayNextChunk = () => {
      if (currentIndex >= processedContent.length) {
        this.handleStreamComplete()
        return
      }
      
      const endIndex = Math.min(currentIndex + chunkSize, processedContent.length)
      const chunk = processedContent.substring(currentIndex, endIndex)
      
      this.handleStreamMessage(chunk)
      currentIndex = endIndex
      
      // 继续显示下一块
      setTimeout(displayNextChunk, 50) // 50ms延迟
    }
    
    displayNextChunk()
  },

  // 处理流式消息
  handleStreamMessage(chunk) {
    // 更新流式消息内容
    this.setData({
      streamingMessage: this.data.streamingMessage + chunk
    })
    
    // 更新最后一条助手消息
    const messages = [...this.data.messages]
    messages[messages.length - 1].content = this.data.streamingMessage
    this.setData({
      messages,
      scrollToMessage: `msg-${messages.length - 1}`
    })
  },

  // 处理流式错误
  handleStreamError(error) {
    console.error('流式聊天失败:', error)
    // 更新最后一条助手消息为错误信息
    const messages = [...this.data.messages]
    messages[messages.length - 1].content = '抱歉，我遇到了问题：' + error
    this.setData({
      messages,
      streamingMessage: '',
      isStreaming: false
    })
  },

  // 处理流式完成
  handleStreamComplete() {
    // 流式输出完成
    this.setData({
      loading: false,
      isStreaming: false,
      streamingMessage: ''
    })
  },

  // 取消当前请求
  cancelRequest() {
    if (this.currentRequestTask) {
      this.currentRequestTask.abort()
      this.currentRequestTask = null
    }
    this.setData({
      loading: false,
      isStreaming: false,
      streamingMessage: ''
    })
  },

  // 添加消息
  addMessage(message) {
    const messages = [...this.data.messages, message]
    this.setData({
      messages,
      scrollToMessage: `msg-${messages.length - 1}`
    })
  },

  // 输入事件
  onInput(e) {
    let inputValue = e.detail.value
    // 移除末尾的换行符和空格
    inputValue = inputValue.replace(/\n+$/, '').replace(/\s+$/, '')
    this.setData({
      inputValue: inputValue
    })
  },

  // 上拉加载更多历史消息
  onScrollToUpper() {
    // TODO: 实现加载历史消息
  }
})

