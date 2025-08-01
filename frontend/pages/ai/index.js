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
    botAvatar: '../../assets/images/robot-logo.png', // 机器人头像
    // 会话相关数据
    currentSessionId: null,
    currentSessionTitle: '',
    sessionLoaded: false // 标记是否已加载会话
  },

  onLoad(options) {
    console.log('AI页面onLoad，参数:', options)
    
    // 初始化缓存（如果还没有初始化）
    if (!app.globalData.cacheInitialized) {
      app.initializeCache()
    }
    
    // 获取用户头像（优先使用缓存）
    this.loadUserAvatar()
    
    // 如果从会话列表跳转过来
    if (options.sessionId) {
      console.log('加载指定会话:', options.sessionId)
      this.setData({
        currentSessionId: parseInt(options.sessionId),
        sessionLoaded: false
      })
      this.loadSession(options.sessionId)
    } else if (options.noteId) {
      // 如果从笔记页面跳转过来
      console.log('加载笔记相关会话:', options.noteId)
      this.setData({
        currentNoteId: options.noteId,
        sessionLoaded: false
      })
      this.loadNote(options.noteId)
    }
    // 注意：不在这里加载默认会话，而是在onShow中处理
  },

  onShow() {
    console.log('AI页面onShow')
    console.log('当前会话ID:', this.data.currentSessionId)
    console.log('全局会话ID:', app.globalData.currentSessionId)
    console.log('会话已加载:', this.data.sessionLoaded)
    
    // 优先使用缓存的用户信息，只有在没有头像时才刷新
    this.loadUserAvatar()
    
    // 检查是否有全局会话ID
    if (app.globalData.currentSessionId) {
      console.log('从全局数据加载会话:', app.globalData.currentSessionId)
      this.setData({
        currentSessionId: app.globalData.currentSessionId,
        sessionLoaded: false
      })
      this.loadSession(app.globalData.currentSessionId)
      // 清除全局会话ID
      app.globalData.currentSessionId = null
    } else if (!this.data.currentSessionId && !this.data.currentNoteId && !this.data.sessionLoaded) {
      // 只有在没有当前会话ID和笔记ID且未加载会话时才加载默认会话
      console.log('加载默认会话')
      this.loadDefaultSession()
    } else if (this.data.messages.length > 0) {
      // 如果已有消息，确保滚动到最底部
      this.scrollToBottom()
    }
  },

  onHide() {
    // 页面隐藏时清理资源
    this.cleanupStreaming()
  },

  onUnload() {
    // 页面卸载时清理资源
    this.cleanupStreaming()
  },

  // 清理流式相关资源
  cleanupStreaming() {
    // 清除缓存更新定时器
    if (this.cacheUpdateTimer) {
      clearTimeout(this.cacheUpdateTimer)
      this.cacheUpdateTimer = null
    }
    
    // 关闭WebSocket连接
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
  },

  // 加载用户头像（优先使用缓存）
  loadUserAvatar() {
    console.log('loadUserAvatar 被调用')
    
    // 优先从缓存获取用户信息
    const cachedUserInfo = app.getUserInfoFromCache()
    if (cachedUserInfo && cachedUserInfo.avatar) {
      let avatarUrl = cachedUserInfo.avatar
      // 处理头像URL，确保是完整的URL
      if (!avatarUrl.startsWith('http')) {
        avatarUrl = `${app.globalData.baseUrl.replace('/api/v1', '')}${avatarUrl}`
      }
      console.log('从缓存设置头像:', avatarUrl)
      this.setData({
        userAvatar: avatarUrl
      })
      return
    }
    
    // 如果缓存中没有，尝试从全局数据获取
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
      console.log('缓存和全局数据都没有头像，重新获取用户信息')
      // 如果缓存和全局数据都没有，尝试重新获取用户信息
      this.refreshUserInfo()
    }
  },

  // 刷新用户信息（优先使用缓存）
  refreshUserInfo() {
    console.log('=== 开始刷新用户信息 ===')
    
    // 优先从缓存获取
    const cachedUserInfo = app.getUserInfoFromCache()
    if (cachedUserInfo && cachedUserInfo.avatar) {
      console.log('从缓存获取用户信息:', cachedUserInfo)
      app.globalData.userInfo = cachedUserInfo
      
      // 处理头像URL，确保是完整的URL
      let avatarUrl = cachedUserInfo.avatar
      if (!avatarUrl.startsWith('http')) {
        const baseUrl = app.globalData.baseUrl.replace('/api/v1', '')
        avatarUrl = `${baseUrl}${avatarUrl}`
        console.log('添加baseUrl前缀后的头像URL:', avatarUrl)
      }
      
      console.log('最终头像URL:', avatarUrl)
      this.setData({
        userAvatar: avatarUrl
      })
      console.log('=== 头像更新成功（从缓存） ===')
      return
    }
    
    // 如果缓存中没有用户信息或没有头像，从后端获取
    console.log('缓存中没有用户信息或头像，从后端获取')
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
          // 更新全局用户信息和缓存
          app.globalData.userInfo = userData
          app.globalData.userInfoCache = userData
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

  // 加载默认会话
  loadDefaultSession() {
    console.log('加载默认会话')
    // 检查是否已经有会话ID，如果有则不加载默认会话
    if (this.data.currentSessionId) {
      console.log('已有会话ID，跳过加载默认会话')
      return
    }
    
    // 优先从缓存获取默认会话
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0) {
      // 使用第一个会话作为默认会话
      const defaultSession = cachedSessions[0]
      console.log('从缓存获取默认会话:', defaultSession)
      this.setData({
        currentSessionId: defaultSession.id,
        currentSessionTitle: defaultSession.title,
        sessionLoaded: true
      })
      // 加载会话消息历史（优先使用缓存）
      this.loadSessionMessages(defaultSession.id)
      return
    }
    
    // 如果缓存中没有会话，从后端获取
    console.log('缓存中没有会话，从后端获取默认会话')
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/default`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('默认会话响应:', res)
        if (res.statusCode === 200 && res.data && res.data.data) {
          const session = res.data.data
          console.log('默认会话:', session)
          this.setData({
            currentSessionId: session.id,
            currentSessionTitle: session.title,
            sessionLoaded: true
          })
          // 加载会话消息历史
          this.loadSessionMessages(session.id)
        } else {
          console.error('获取默认会话失败:', res)
        }
      },
      fail: (err) => {
        console.error('加载默认会话网络错误:', err)
      }
    })
  },

  // 加载会话详情
  loadSession(sessionId) {
    console.log('加载会话详情:', sessionId)
    
    // 优先从缓存获取会话信息
    const cachedSessions = app.getSessionsFromCache()
    const cachedSession = cachedSessions.find(s => s.id === parseInt(sessionId))
    
    if (cachedSession) {
      console.log('从缓存获取会话详情:', cachedSession)
      this.setData({
        currentSessionId: cachedSession.id,
        currentSessionTitle: cachedSession.title,
        sessionLoaded: true
      })
      // 加载会话消息历史（优先使用缓存）
      this.loadSessionMessages(sessionId)
      return
    }
    
    // 如果缓存中没有该会话，从后端获取
    console.log('缓存中没有该会话，从后端获取会话详情')
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('会话详情响应:', res)
        if (res.statusCode === 200 && res.data && res.data.data) {
          const session = res.data.data
          console.log('会话详情:', session)
          this.setData({
            currentSessionId: session.id,
            currentSessionTitle: session.title,
            sessionLoaded: true
          })
          // 加载会话消息历史
          this.loadSessionMessages(sessionId)
        } else {
          console.error('获取会话详情失败:', res)
        }
      },
      fail: (err) => {
        console.error('加载会话详情网络错误:', err)
      }
    })
  },

  // 加载会话消息历史（优先使用缓存）
  loadSessionMessages(sessionId) {
    console.log('开始加载会话消息，会话ID:', sessionId)
    
    // 优先从缓存获取消息
    const cachedMessages = app.getMessagesFromCache(sessionId)
    if (cachedMessages && cachedMessages.length > 0) {
      console.log('从缓存获取消息，数量:', cachedMessages.length)
      // 转换为页面消息格式
      const pageMessages = cachedMessages.map(msg => ({
        role: msg.role,
        content: msg.content
      }))
      console.log('转换后的消息:', pageMessages)
      this.setData({
        messages: pageMessages
      }, () => {
        // 消息加载完成后，滚动到最底部
        this.scrollToBottom()
      })
      return
    }
    
    // 如果缓存中没有消息，从后端获取
    console.log('缓存中没有消息，从后端获取会话消息')
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}/messages`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        page: 1,
        page_size: 100 // 加载最近100条消息
      },
      success: (res) => {
        console.log('会话消息响应:', res)
        if (res.statusCode === 200 && res.data && res.data.data) {
          const messages = res.data.data.messages || []
          console.log('获取到的消息数量:', messages.length)
          
          // 更新缓存
          app.updateMessagesCache(sessionId, messages)
          
          // 转换为页面消息格式
          const pageMessages = messages.map(msg => ({
            role: msg.role,
            content: msg.content
          }))
          console.log('转换后的消息:', pageMessages)
          this.setData({
            messages: pageMessages
          }, () => {
            // 消息加载完成后，滚动到最底部
            this.scrollToBottom()
          })
        } else {
          console.log('没有消息或响应格式错误')
          // 如果没有消息，设置为空数组并更新缓存
          app.updateMessagesCache(sessionId, [])
          this.setData({
            messages: []
          }, () => {
            // 消息加载完成后，滚动到最底部
            this.scrollToBottom()
          })
        }
      },
      fail: (err) => {
        console.error('加载会话消息失败:', err)
        // 请求失败时设置为空数组
        this.setData({
          messages: []
        }, () => {
          // 消息加载完成后，滚动到最底部
          this.scrollToBottom()
        })
      }
    })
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
          // 添加消息后滚动到最底部
          setTimeout(() => {
            this.scrollToBottom()
          }, 100)
        }
      }
    })
  },

  // 生成笔记摘要
  generateSummary() {
    const { currentNote } = this.data
    if (!currentNote) return

    this.setData({ loading: true })
    
    // 优先从缓存获取摘要
    const cachedNotes = app.getNotesFromCache()
    const cachedNote = cachedNotes.find(note => note.id === currentNote.id)
    
    if (cachedNote && cachedNote.summary) {
      console.log('使用缓存的摘要')
      this.addMessage({
        role: 'assistant',
        content: cachedNote.summary
      })
      this.setData({ loading: false })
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
        note_id: currentNote.id
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const summary = res.data.data.summary
          
          // 更新缓存中的摘要
          app.updateNoteSummaryInCache(currentNote.id, summary)
          
          this.addMessage({
            role: 'assistant',
            content: summary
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

    // 初始化流式相关变量
    this.receivedChunks = []
    this.cacheUpdateTimer = null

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
      // 发送消息，包含会话ID
      this.ws.send({
        data: JSON.stringify({
          session_id: this.data.currentSessionId,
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
      // 确保状态被正确重置
      if (this.data.isStreaming) {
        this.setData({
          loading: false,
          isStreaming: false,
          streamingMessage: ''
        })
      }
      // 只有在WebSocket对象还存在时才设置为null
      if (this.ws) {
        this.ws = null
      }
    })

    // WebSocket连接已创建，无需保存请求任务
  },



  // 处理流式消息 - 保持实时显示，优化数据完整性
  handleStreamMessage(chunk) {
    // 立即更新流式消息内容，保持实时性
    const newStreamingMessage = this.data.streamingMessage + chunk
    this.setData({
      streamingMessage: newStreamingMessage
    })
    
    // 立即更新最后一条助手消息，保持实时显示
    const messages = [...this.data.messages]
    messages[messages.length - 1].content = newStreamingMessage
    this.setData({
      messages
    })
    
    // 使用防抖机制更新缓存，避免频繁的缓存操作
    if (this.cacheUpdateTimer) {
      clearTimeout(this.cacheUpdateTimer)
    }
    
    this.cacheUpdateTimer = setTimeout(() => {
      // 同时更新缓存
      if (this.data.currentSessionId) {
        app.updateMessagesCache(this.data.currentSessionId, messages)
      }
    }, 200) // 200ms的缓存更新延迟，不影响显示
    
    // 记录接收到的数据块，用于完整性检查
    this.receivedChunks = this.receivedChunks || []
    this.receivedChunks.push(chunk)
  },

  // 处理流式错误
  handleStreamError(error) {
    console.error('流式聊天失败:', error)
    
    // 清除缓存更新定时器
    if (this.cacheUpdateTimer) {
      clearTimeout(this.cacheUpdateTimer)
      this.cacheUpdateTimer = null
    }
    
    // 更新最后一条助手消息为错误信息
    const messages = [...this.data.messages]
    messages[messages.length - 1].content = '抱歉，我遇到了问题：' + error
    this.setData({
      messages,
      streamingMessage: '',
      isStreaming: false,
      loading: false,
      scrollToMessage: `msg-${messages.length - 1}`
    })
    
    // 同时更新缓存
    if (this.data.currentSessionId) {
      app.updateMessagesCache(this.data.currentSessionId, messages)
    }
    
    // 确保WebSocket连接被正确关闭
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
    
    // 延迟清空输入框
    setTimeout(() => {
      this.setData({
        inputValue: ''
      })
    }, 100)
  },

  // 处理流式完成
  handleStreamComplete() {
    // 清除缓存更新定时器
    if (this.cacheUpdateTimer) {
      clearTimeout(this.cacheUpdateTimer)
      this.cacheUpdateTimer = null
    }
    
    // 数据完整性检查
    if (this.receivedChunks && this.receivedChunks.length > 0) {
      const finalContent = this.receivedChunks.join('')
      const currentContent = this.data.messages[this.data.messages.length - 1].content
      
      // 如果最终内容与当前显示内容不一致，进行修正
      if (finalContent !== currentContent) {
        console.log('检测到数据不一致，进行修正')
        const messages = [...this.data.messages]
        messages[messages.length - 1].content = finalContent
        this.setData({
          messages
        })
        
        // 更新缓存
        if (this.data.currentSessionId) {
          app.updateMessagesCache(this.data.currentSessionId, messages)
        }
      }
      
      // 清理接收到的数据块
      this.receivedChunks = []
    }
    
    // 流式输出完成时滚动到最新消息
    this.setData({
      loading: false,
      isStreaming: false,
      streamingMessage: '',
      scrollToMessage: `msg-${this.data.messages.length - 1}`
    })
    
    // 确保WebSocket连接被正确关闭
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
    
    // 延迟一下让输入框重新获得焦点
    setTimeout(() => {
      // 清空输入框内容，准备下一次输入
      this.setData({
        inputValue: ''
      })
    }, 100)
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
    
    // 延迟清空输入框
    setTimeout(() => {
      this.setData({
        inputValue: ''
      })
    }, 100)
  },

  // 添加消息
  addMessage(message) {
    const messages = [...this.data.messages, message]
    this.setData({
      messages,
      scrollToMessage: `msg-${messages.length - 1}`
    })
    
    // 同时更新缓存
    if (this.data.currentSessionId) {
      app.updateMessagesCache(this.data.currentSessionId, messages)
    }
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

  // 跳转到会话列表
  goToSessions() {
    wx.navigateTo({
      url: '/pages/sessions/index'
    })
  },



  // 滚动到最底部
  scrollToBottom() {
    // 使用setTimeout确保DOM更新完成后再滚动
    setTimeout(() => {
      if (this.data.messages.length > 0) {
        this.setData({
          scrollToMessage: `msg-${this.data.messages.length - 1}`
        })
      }
    }, 100)
  },

  // 上拉加载更多历史消息
  onScrollToUpper() {
    // TODO: 实现加载历史消息
  }
})

