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
    isStreaming: false,    // 是否正在流式输出
    // 新增背景相关数据
    selectedBackground: 'white',
    userAvatar: '', // 用户头像
    botAvatar: '../../assets/images/robot-logo.png' // 机器人头像
  },

  onLoad(options) {
    // 获取用户头像
    this.loadUserAvatar()
    
    // 如果从笔记页面跳转过来
    if (options.noteId) {
      this.setData({
        currentNoteId: options.noteId
      })
      this.loadNote(options.noteId)
    }
  },

  // 页面显示时重新获取用户头像
  onShow() {
    // 强制刷新用户信息，确保头像是最新的
    this.refreshUserInfo()
  },

  // 加载用户头像
  loadUserAvatar() {
    console.log('loadUserAvatar 被调用')
    console.log('全局用户信息:', app.globalData.userInfo)
    
    // 先尝试从全局数据获取
    if (app.globalData.userInfo && app.globalData.userInfo.avatar) {
      let avatarUrl = app.globalData.userInfo.avatar
      // 处理头像URL，确保是完整的URL
      if (!avatarUrl.startsWith('http')) {
        avatarUrl = `${app.globalData.baseUrl.replace('/api/v1', '')}${avatarUrl}`
      }
      console.log('从全局数据设置头像:', avatarUrl)
      this.setData({
        userAvatar: avatarUrl
      })
    } else {
      console.log('全局数据没有头像，重新获取用户信息')
      // 如果全局数据没有，尝试重新获取用户信息
      this.refreshUserInfo()
    }
  },

  // 刷新用户信息
  refreshUserInfo() {
    console.log('=== 开始刷新用户信息 ===')
    console.log('当前token:', app.globalData.token)
    console.log('当前baseUrl:', app.globalData.baseUrl)
    
    wx.request({
      url: `${app.globalData.baseUrl}/user/profile`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('=== API响应详情 ===')
        console.log('响应状态码:', res.statusCode)
        console.log('完整响应数据:', res.data)
        console.log('响应数据类型:', typeof res.data)
        
        // 尝试不同的响应格式
        let userData = null
        let success = false
        
        // 格式1: {code: 200, data: {...}}
        if (res.statusCode === 200 && res.data && res.data.code === 200 && res.data.data) {
          userData = res.data.data
          success = true
          console.log('使用格式1解析成功')
        }
        // 格式2: 直接返回用户数据
        else if (res.statusCode === 200 && res.data && res.data.id) {
          userData = res.data
          success = true
          console.log('使用格式2解析成功')
        }
        // 格式3: 其他可能的格式
        else if (res.statusCode === 200 && res.data) {
          userData = res.data
          success = true
          console.log('使用格式3解析成功')
        }
        
        if (success && userData) {
          // 更新全局用户信息
          app.globalData.userInfo = userData
          console.log('=== 用户数据详情 ===')
          console.log('用户数据:', userData)
          console.log('用户数据的所有字段:', Object.keys(userData))
          
          // 尝试不同的头像字段名
          let avatarUrl = null
          const possibleAvatarFields = ['avatar', 'avatar_url', 'avatarUrl', 'headimg', 'headimgurl', 'image', 'img']
          
          for (let field of possibleAvatarFields) {
            if (userData[field] && userData[field].trim() !== '') {
              avatarUrl = userData[field]
              console.log(`找到头像字段: ${field} = ${avatarUrl}`)
              break
            }
          }
          
          if (avatarUrl) {
            // 处理头像URL，确保是完整的URL
            if (!avatarUrl.startsWith('http')) {
              // 如果不是完整URL，添加baseUrl前缀
              const baseUrl = app.globalData.baseUrl.replace('/api/v1', '')
              avatarUrl = `${baseUrl}${avatarUrl}`
              console.log('添加baseUrl前缀后的头像URL:', avatarUrl)
            }
            
            console.log('最终头像URL:', avatarUrl)
            this.setData({
              userAvatar: avatarUrl
            })
            console.log('=== 头像更新成功 ===')
          } else {
            console.log('未找到头像字段，使用默认头像')
            console.log('检查过的字段:', possibleAvatarFields)
            this.setData({
              userAvatar: '../../assets/images/default-avatar.png'
            })
          }
        } else {
          console.log('API响应格式不支持:', res.data)
          this.setData({
            userAvatar: '../../assets/images/default-avatar.png'
          })
        }
      },
      fail: (err) => {
        console.log('=== 网络请求失败 ===')
        console.log('错误详情:', err)
        this.setData({
          userAvatar: '../../assets/images/default-avatar.png'
        })
      }
    })
  },

  // 背景选择处理
  onBackgroundChange(e) {
    const index = e.detail.value
    const backgrounds = ['white', 'tech', 'cute', 'dark']
    this.setData({
      selectedBackground: backgrounds[index]
    })
  },

  // 手动刷新头像（用于调试）
  refreshAvatar() {
    console.log('手动刷新头像')
    this.refreshUserInfo()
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

    // 添加一个空的助手消息用于流式更新
    const assistantMessage = {
      role: 'assistant',
      content: ''
    }
    this.addMessage(assistantMessage)
    
    // 流式输出开始时滚动到最新消息
    this.setData({
      scrollToMessage: `msg-${this.data.messages.length - 1}`
    })

    // 使用WebSocket实现真正的流式输出
    // 由于微信小程序对SSE支持有限，我们使用WebSocket
    const wsUrl = app.globalData.baseUrl.replace('http', 'ws') + '/ai/chat/stream/ws?token=' + app.globalData.token
    
    // 创建WebSocket连接
    this.ws = wx.connectSocket({
      url: wsUrl
    })

    // 监听WebSocket连接打开
    this.ws.onOpen(() => {
      console.log('WebSocket连接已建立')
      // 发送消息
      this.ws.send({
        data: JSON.stringify({
          messages: this.data.messages.slice(0, -1) // 排除刚添加的空助手消息
        })
      })
    })

    // 监听WebSocket消息
    this.ws.onMessage((res) => {
      try {
        const data = res.data
        console.log('收到WebSocket消息:', data)
        
        if (data.startsWith('[ERROR]')) {
          this.handleStreamError(data.substring(7))
          return
        } else if (data.startsWith('[TIMEOUT]')) {
          this.handleStreamError(data.substring(9))
          return
        } else if (data === '[DONE]') {
          // 流式输出完成信号
          this.handleStreamComplete()
          this.ws.close()
          return
        } else if (data.trim()) {
          // 直接处理文本内容
          this.handleStreamMessage(data)
        }
      } catch (error) {
        console.error('处理WebSocket消息失败:', error)
      }
    })

    // 监听WebSocket错误
    this.ws.onError((err) => {
      console.error('WebSocket错误:', err)
      this.handleStreamError('WebSocket连接错误')
    })

    // 监听WebSocket关闭
    this.ws.onClose(() => {
      console.log('WebSocket连接已关闭')
    })

    // WebSocket连接已创建，无需保存请求任务
  },



  // 处理流式消息
  handleStreamMessage(chunk) {
    // 更新流式消息内容
    this.setData({
      streamingMessage: this.data.streamingMessage + chunk
    })
    
    // 更新最后一条助手消息，但不强制滚动
    const messages = [...this.data.messages]
    messages[messages.length - 1].content = this.data.streamingMessage
    this.setData({
      messages
      // 移除 scrollToMessage，让用户可以在流式输出时自由滑动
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
      isStreaming: false,
      scrollToMessage: `msg-${messages.length - 1}`
    })
  },

  // 处理流式完成
  handleStreamComplete() {
    // 流式输出完成时滚动到最新消息
    this.setData({
      loading: false,
      isStreaming: false,
      streamingMessage: '',
      scrollToMessage: `msg-${this.data.messages.length - 1}`
    })
  },

  // 取消当前请求
  cancelRequest() {
    if (this.ws) {
      this.ws.close()
      this.ws = null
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

