// pages/ai/index.js
const app = getApp()

Page({
  data: {
    messages: [],
    inputValue: '',
    loading: false,
    scrollToMessage: '',
    scrollTop: 0, // 添加scrollTop属性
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
    sessionLoaded: false, // 标记是否已加载会话
    avatarLoaded: false,   // 标记头像是否已加载
    // 会话管理相关数据
    sessionList: [], // 会话列表
    currentSessionIndex: 0, // 当前选中的会话索引
    // 会话切换相关
    switchingSession: false, // 是否正在切换会话
    // 自定义下拉框相关
    showSessionDropdown: false, // 是否显示会话下拉框
  },

  onLoad(options) {
    console.log('AI页面onLoad，参数:', options)
    
    // 初始化缓存（如果还没有初始化）
    if (!app.globalData.cacheInitialized) {
      app.initializeCache()
    }
    
    // 获取用户头像（优先使用缓存）
    this.loadUserAvatar()
    
    // 加载用户AI背景设置
    this.loadUserAIBackground()
    
    // 加载会话列表
    this.loadSessionList()
    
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
    
    // 检查是否需要刷新头像（从个人中心页面返回时）
    this.refreshAvatarIfNeeded()
    
    // 只在头像未加载时才加载用户头像
    if (!this.data.avatarLoaded) {
      this.loadUserAvatar()
    }
    
    // 刷新会话列表
    this.loadSessionList()
    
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
    // 关闭下拉框
    this.setData({
      showSessionDropdown: false
    })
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
    
    // 如果头像已加载且不为空，跳过设置
    if (this.data.avatarLoaded && this.data.userAvatar && this.data.userAvatar.trim() !== '') {
      console.log('头像已加载，跳过设置:', this.data.userAvatar)
      return
    }
    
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
        userAvatar: avatarUrl,
        avatarLoaded: true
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
        userAvatar: avatarUrl,
        avatarLoaded: true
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
              userAvatar: avatarUrl,
              avatarLoaded: true
            })
            console.log('=== 头像更新成功 ===')
          } else {
            console.log('未找到头像字段，使用默认头像')
            console.log('检查过的字段:', possibleAvatarFields)
            this.setData({
              userAvatar: '../../assets/images/default-avatar.png',
              avatarLoaded: true
            })
          }
          
          // 处理AI背景设置
          if (userData.ai_background) {
            console.log('获取到用户AI背景设置:', userData.ai_background)
            this.setData({
              selectedBackground: userData.ai_background
            })
            // 保存到缓存
            wx.setStorageSync('userAIBackground', userData.ai_background)
          }
        } else {
          console.log('API响应格式不支持:', res.data)
          this.setData({
            userAvatar: '../../assets/images/default-avatar.png',
            avatarLoaded: true
          })
        }
      },
      fail: (err) => {
        console.log('=== 网络请求失败 ===')
        console.log('错误详情:', err)
        this.setData({
          userAvatar: '../../assets/images/default-avatar.png',
          avatarLoaded: true
        })
      }
    })
  },

  // 背景选择处理
  onBackgroundChange(e) {
    const index = e.detail.value
    const backgrounds = ['white', 'tech', 'cute', 'dark']
    const newBackground = backgrounds[index]
    
    console.log('切换背景:', newBackground)
    console.log('新的背景类:', newBackground + '-bg')
    
    this.setData({
      selectedBackground: newBackground
    })
    
    // 保存到本地缓存
    this.saveUserAIBackground()
    
    // 保存到后端
    this.saveAIBackgroundToServer(newBackground)
  },

  // 手动刷新头像（用于调试）
  refreshAvatar() {
    console.log('手动刷新头像')
    this.refreshUserInfo()
  },

  // 检查是否需要刷新头像
  refreshAvatarIfNeeded() {
    const app = getApp();
    const cachedUserInfo = app.getUserInfoFromCache();
    
    // 如果缓存中的头像与当前显示的头像不同，则刷新
    if (cachedUserInfo && cachedUserInfo.avatar) {
      let cachedAvatarUrl = cachedUserInfo.avatar;
      if (!cachedAvatarUrl.startsWith('http')) {
        cachedAvatarUrl = `${app.globalData.baseUrl.replace('/api/v1', '')}${cachedAvatarUrl}`;
      }
      
      if (this.data.userAvatar !== cachedAvatarUrl) {
        console.log('检测到头像已更新，刷新头像显示');
        console.log('当前头像:', this.data.userAvatar);
        console.log('缓存头像:', cachedAvatarUrl);
        this.setData({
          userAvatar: cachedAvatarUrl,
          avatarLoaded: true
        });
      }
    }
  },

  // 加载用户AI背景设置
  loadUserAIBackground() {
    console.log('loadUserAIBackground 被调用')
    const cachedBackground = app.getUserAIBackgroundFromCache()
    if (cachedBackground) {
      this.setData({
        selectedBackground: cachedBackground
      })
      console.log('从缓存加载用户AI背景:', cachedBackground)
    } else {
      console.log('缓存中没有用户AI背景，使用默认背景')
      this.setData({
        selectedBackground: 'white'
      })
    }
    // 添加调试信息
    console.log('当前设置的背景类:', this.data.selectedBackground + '-bg')
  },

  // 保存用户AI背景设置
  saveUserAIBackground() {
    console.log('saveUserAIBackground 被调用')
    wx.setStorageSync('userAIBackground', this.data.selectedBackground)
    console.log('保存用户AI背景到缓存:', this.data.selectedBackground)
  },

  // 保存AI背景到后端
  saveAIBackgroundToServer(background) {
    console.log('保存AI背景到后端:', background)
    
    wx.request({
      url: `${app.globalData.baseUrl}/user/ai-background`,
      method: 'PUT',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        ai_background: background
      },
      success: (res) => {
        console.log('AI背景保存成功:', res)
        if (res.statusCode === 200) {
          console.log('AI背景已保存到后端')
        } else {
          console.error('AI背景保存失败:', res)
        }
      },
      fail: (err) => {
        console.error('AI背景保存网络错误:', err)
      }
    })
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
            currentSessionTitle: defaultSession.title || '新会话',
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
            currentSessionTitle: session.title || '新会话',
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
        currentSessionTitle: cachedSession.title || '新会话',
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
            currentSessionTitle: session.title || '新会话',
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
      
      // 只更新消息，不处理滚动
      this.setData({
        messages: pageMessages,
        sessionLoaded: true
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
          
          // 只更新消息，不处理滚动
          this.setData({
            messages: pageMessages,
            sessionLoaded: true
          })
        } else {
          console.log('没有消息或响应格式错误')
          // 如果没有消息，设置为空数组并更新缓存
          app.updateMessagesCache(sessionId, [])
          this.setData({
            messages: [],
            sessionLoaded: true
          })
        }
      },
      fail: (err) => {
        console.error('加载会话消息失败:', err)
        // 请求失败时设置为空数组
        this.setData({
          messages: [],
          sessionLoaded: true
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
          this.scrollToBottom()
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
    // 如果笔记还没有保存（没有ID），直接发送content
    const requestData = currentNote.id ? { note_id: currentNote.id } : { content: currentNote.content }
    
    wx.request({
      url: `${app.globalData.baseUrl}/ai/summary`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: requestData,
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
    // 使用域名:端口方式访问WebSocket，端口9000
    const wsUrl = 'wss://zhengyewei-sc.wepie.com/api/v1/ai/chat/stream/ws?token=' + app.globalData.token
    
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
      
      // 强制刷新会话列表以获取更新的标题
      this.forceRefreshSessionList()
      
      // 同时直接更新当前会话标题（如果可能的话）
      this.updateCurrentSessionTitle()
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

  // 添加消息到列表
  addMessage(message) {
    const messages = [...this.data.messages, message]
    this.setData({
      messages: messages
    })
    
    // 保存消息到当前会话的缓存
    if (this.data.currentSessionId) {
      const cacheMessages = messages.map((msg, idx) => ({
        id: idx + 1,
        role: msg.role,
        content: msg.content,
        created_at: new Date().toISOString()
      }))
      app.updateMessagesCache(this.data.currentSessionId, cacheMessages)
    }
    
    // 滚动到底部
    this.scrollToBottom()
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



  // 加载会话列表
  // 直接更新当前会话标题
  updateCurrentSessionTitle() {
    if (!this.data.currentSessionId) return
    
    console.log('直接更新当前会话标题，会话ID:', this.data.currentSessionId)
    
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/${this.data.currentSessionId}`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('获取当前会话详情响应:', res)
        if (res.statusCode === 200 && res.data && res.data.data) {
          const session = res.data.data
          console.log('当前会话详情:', session)
          
          // 更新当前会话标题
          this.setData({
            currentSessionTitle: session.title || '新会话'
          })
          
          // 同时更新会话列表中的对应会话
          const updatedSessionList = this.data.sessionList.map(s => {
            if (s.id === this.data.currentSessionId) {
              return { ...s, title: session.title }
            }
            return s
          })
          
          this.setData({
            sessionList: updatedSessionList
          })
          
          // 更新缓存
          app.updateSessionsCache(updatedSessionList)
          
          console.log('当前会话标题已更新为:', session.title || '新会话')
        }
      },
      fail: (error) => {
        console.error('获取当前会话详情失败:', error)
      }
    })
  },

  // 强制刷新会话列表（忽略缓存）
  forceRefreshSessionList() {
    console.log('强制刷新会话列表')
    
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        page: 1,
        page_size: 100
      },
      success: (res) => {
        console.log('强制刷新会话列表响应:', res)
        if (res.statusCode === 200 && res.data) {
          let sessions = []
          
          // 尝试不同的响应格式
          if (res.data.data && res.data.data.sessions) {
            sessions = res.data.data.sessions || []
          } else if (res.data.sessions) {
            sessions = res.data.sessions || []
          } else if (Array.isArray(res.data)) {
            sessions = res.data
          }
          
          // 更新缓存
          app.updateSessionsCache(sessions)
          
          const currentIndex = this.findCurrentSessionIndex(sessions)
          const currentSession = sessions[currentIndex]
          console.log('当前会话信息:', currentSession)
          
          this.setData({
            sessionList: sessions,
            currentSessionIndex: currentIndex,
            currentSessionTitle: currentSession ? (currentSession.title || '新会话') : '新会话'
          })
          
          console.log('强制刷新会话列表成功，当前标题:', this.data.currentSessionTitle)
        }
      },
      fail: (error) => {
        console.error('强制刷新会话列表失败:', error)
      }
    })
  },

  loadSessionList() {
    console.log('加载会话列表')
    
    // 优先从缓存获取会话列表
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0) {
      console.log('从缓存获取会话列表，数量:', cachedSessions.length)
      const currentIndex = this.findCurrentSessionIndex(cachedSessions)
              this.setData({
          sessionList: cachedSessions,
          currentSessionIndex: currentIndex,
          currentSessionTitle: cachedSessions[currentIndex] ? (cachedSessions[currentIndex].title || '新会话') : '新会话'
        })
      return
    }
    
    // 如果缓存中没有，从后端获取
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        page: 1,
        page_size: 100
      },
      success: (res) => {
        console.log('会话列表响应:', res)
        if (res.statusCode === 200 && res.data) {
          let sessions = []
          
          // 尝试不同的响应格式
          if (res.data.data && res.data.data.sessions) {
            sessions = res.data.data.sessions || []
          } else if (res.data.sessions) {
            sessions = res.data.sessions || []
          } else if (Array.isArray(res.data)) {
            sessions = res.data
          }
          
          // 更新缓存
          app.updateSessionsCache(sessions)
          
          const currentIndex = this.findCurrentSessionIndex(sessions)
          this.setData({
            sessionList: sessions,
            currentSessionIndex: currentIndex,
            currentSessionTitle: sessions[currentIndex] ? (sessions[currentIndex].title || '新会话') : '新会话'
          })
          
          console.log('会话列表加载成功，数量:', sessions.length)
        }
      },
      fail: (error) => {
        console.error('加载会话列表失败:', error)
      }
    })
  },

  // 查找当前会话在列表中的索引
  findCurrentSessionIndex(sessions) {
    if (!this.data.currentSessionId || !sessions) return 0
    
    const index = sessions.findIndex(s => s.id === this.data.currentSessionId)
    return index >= 0 ? index : 0
  },

  // 切换会话下拉框显示状态
  toggleSessionDropdown() {
    this.setData({
      showSessionDropdown: !this.data.showSessionDropdown
    })
  },

  // 关闭会话下拉框
  closeSessionDropdown() {
    this.setData({
      showSessionDropdown: false
    })
  },

  // 选择会话（自定义下拉框）
  selectSession(e) {
    const session = e.currentTarget.dataset.session
    const index = e.currentTarget.dataset.index
    
    if (session && session.id !== this.data.currentSessionId) {
      console.log('切换到会话:', session)
      
      // 关闭下拉框
      this.setData({
        showSessionDropdown: false
      })
      
      // 保存当前会话的消息到缓存
      if (this.data.currentSessionId && this.data.messages.length > 0) {
        const messages = this.data.messages.map((msg, idx) => ({
          id: idx + 1,
          role: msg.role,
          content: msg.content,
          created_at: new Date().toISOString()
        }))
        app.updateMessagesCache(this.data.currentSessionId, messages)
      }
      
      // 先加载新会话的消息，成功后再更新UI
      this.loadSessionMessagesForSwitch(session.id, session, index)
    } else {
      // 如果选择的是当前会话，只关闭下拉框
      this.setData({
        showSessionDropdown: false
      })
    }
  },

  // 会话选择改变（保留原方法，但不再使用）
  onSessionChange(e) {
    const index = e.detail.value
    const selectedSession = this.data.sessionList[index]
    
    if (selectedSession && selectedSession.id !== this.data.currentSessionId) {
      console.log('切换到会话:', selectedSession)
      
      // 保存当前会话的消息到缓存
      if (this.data.currentSessionId && this.data.messages.length > 0) {
        const messages = this.data.messages.map((msg, idx) => ({
          id: idx + 1,
          role: msg.role,
          content: msg.content,
          created_at: new Date().toISOString()
        }))
        app.updateMessagesCache(this.data.currentSessionId, messages)
      }
      
      // 先加载新会话的消息，成功后再更新UI
      this.loadSessionMessagesForSwitch(selectedSession.id, selectedSession, index)
    }
  },

  // 专门用于会话切换的消息加载函数
  loadSessionMessagesForSwitch(sessionId, selectedSession, index) {
    console.log('开始加载会话消息用于切换，会话ID:', sessionId)
    
    // 优先从缓存获取消息
    const cachedMessages = app.getMessagesFromCache(sessionId)
    if (cachedMessages && cachedMessages.length > 0) {
      console.log('从缓存获取消息用于切换，数量:', cachedMessages.length)
      // 转换为页面消息格式
      const pageMessages = cachedMessages.map(msg => ({
        role: msg.role,
        content: msg.content
      }))
      
      // 一次性更新所有数据，避免多次setData
      this.setData({
        currentSessionId: selectedSession.id,
        currentSessionTitle: selectedSession.title || '新会话',
        currentSessionIndex: index,
        messages: pageMessages,
        sessionLoaded: true,
        switchingSession: false
      }, () => {
        // 在回调中执行滚动，确保DOM更新完成
        this.scrollToBottomSmooth()
      })
      return
    }
    
    // 如果缓存中没有消息，从后端获取
    console.log('缓存中没有消息，从后端获取会话消息用于切换')
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}/messages`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        page: 1,
        page_size: 100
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
          
          // 一次性更新所有数据
          this.setData({
            currentSessionId: selectedSession.id,
            currentSessionTitle: selectedSession.title || '新会话',
            currentSessionIndex: index,
            messages: pageMessages,
            sessionLoaded: true,
            switchingSession: false
          }, () => {
            // 在回调中执行滚动
            this.scrollToBottomSmooth()
          })
        } else {
          console.log('没有消息或响应格式错误')
          // 如果没有消息，设置为空数组并更新缓存
          app.updateMessagesCache(sessionId, [])
          this.setData({
            currentSessionId: selectedSession.id,
            currentSessionTitle: selectedSession.title || '新会话',
            currentSessionIndex: index,
            messages: [],
            sessionLoaded: true,
            switchingSession: false
          }, () => {
            this.scrollToBottomSmooth()
          })
        }
      },
      fail: (err) => {
        console.error('加载会话消息失败:', err)
        // 请求失败时设置为空数组
        this.setData({
          currentSessionId: selectedSession.id,
          currentSessionTitle: selectedSession.title || '新会话',
          currentSessionIndex: index,
          messages: [],
          sessionLoaded: true,
          switchingSession: false
        }, () => {
          this.scrollToBottomSmooth()
        })
      }
    })
  },

  // 创建新会话
  createNewSession() {
    console.log('创建新会话')
    
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {},
      success: (res) => {
        console.log('创建会话响应:', res)
        if (res.statusCode === 200 && res.data && res.data.data) {
          const newSession = res.data.data
          console.log('创建会话成功:', newSession)
          
          // 确保新会话有标题，如果没有则设置为"新会话"
          const sessionWithTitle = {
            ...newSession,
            title: newSession.title || '新会话'
          }
          
          // 更新会话列表
          const updatedSessionList = [sessionWithTitle, ...this.data.sessionList]
          this.setData({
            sessionList: updatedSessionList,
            currentSessionId: sessionWithTitle.id,
            currentSessionTitle: sessionWithTitle.title,
            currentSessionIndex: 0,
            messages: [],
            sessionLoaded: true
          })
          
          // 更新缓存
          app.updateSessionsCache(updatedSessionList)
          
          wx.showToast({
            title: '新会话已创建',
            icon: 'success'
          })
        } else {
          console.error('创建会话失败:', res)
          wx.showToast({
            title: '创建失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('创建会话网络错误:', err)
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      }
    })
  },

  // 删除会话按钮点击
  onDeleteSession() {
    const currentSession = this.data.sessionList[this.data.currentSessionIndex]
    if (!currentSession) return
    
    console.log('删除会话:', currentSession)
    
    wx.showModal({
      title: '删除会话',
      content: `确定要删除会话"${currentSession.title}"吗？删除后无法恢复。`,
      confirmText: '删除',
      confirmColor: '#ff3b30',
      success: (res) => {
        if (res.confirm) {
          this.deleteSession(currentSession.id)
        }
      }
    })
  },

  // 删除会话
  deleteSession(sessionId) {
    console.log('删除会话:', sessionId)
    
    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}`,
      method: 'DELETE',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        console.log('删除会话响应:', res)
        if (res.statusCode === 200) {
          console.log('删除会话成功')
          
          // 从会话列表中移除
          const updatedSessionList = this.data.sessionList.filter(s => s.id !== sessionId)
          
          // 更新缓存
          app.updateSessionsCache(updatedSessionList)
          
          // 如果删除的是当前会话，切换到其他会话
          if (sessionId === this.data.currentSessionId) {
            if (updatedSessionList.length > 0) {
              // 切换到第一个会话
              const firstSession = updatedSessionList[0]
              this.setData({
                sessionList: updatedSessionList,
                currentSessionId: firstSession.id,
                currentSessionTitle: firstSession.title,
                currentSessionIndex: 0,
                messages: [],
                sessionLoaded: false
              })
              // 加载新会话的消息
              this.loadSessionMessages(firstSession.id)
            } else {
              // 如果没有会话了，创建新会话
              this.createNewSession()
              return
            }
          } else {
            // 更新当前会话索引
            const newIndex = this.findCurrentSessionIndex(updatedSessionList)
            this.setData({
              sessionList: updatedSessionList,
              currentSessionIndex: newIndex
            })
          }
          
          // 清除被删除会话的消息缓存
          app.globalData.messagesCache[sessionId] = null
          
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
        } else {
          console.error('删除会话失败:', res)
          wx.showToast({
            title: '删除失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('删除会话网络错误:', err)
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      }
    })
  },


  // 平滑滚动到最底部
  scrollToBottomSmooth() {
    // 直接滚动到底部，减少延迟
    this.setData({
      scrollTop: 999999
    })
  },

  // 滚动到最底部（保留原有函数用于其他地方）
  scrollToBottom() {
    // 直接滚动到底部，减少延迟
    this.setData({
      scrollTop: 999999
    })
  },

  // 上拉加载更多历史消息
  onScrollToUpper() {
    // TODO: 实现加载历史消息
  }
})

