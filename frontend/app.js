// app.js
App({
  globalData: {
    baseUrl: 'http://127.0.0.1:8080/api/v1',
    token: null,
    userInfo: null,
    needRefreshNotes: false,    // 添加笔记刷新标记
    needRefreshCategories: false, // 添加分类刷新标记
    currentSessionId: null,     // 添加当前会话ID
    
    // 缓存相关字段
    cacheInitialized: false,    // 缓存是否已初始化
    sessionsCache: [],          // 会话列表缓存
    messagesCache: {},          // 聊天记录缓存，格式：{sessionId: [messages]}
    userInfoCache: null,        // 用户信息缓存
    lastCacheUpdate: null,      // 最后缓存更新时间
    notesCache: null,           // 笔记缓存
  },

  onLaunch() {
    console.log('App Launch, baseUrl:', this.globalData.baseUrl)
    // 获取本地存储的token
    const token = wx.getStorageSync('token')
    if (token) {
      this.globalData.token = token
      // 验证token有效性并获取用户信息
      this.checkToken()
    } else {
      // 没有token，跳转到登录页
      const pages = getCurrentPages()
      if (pages.length === 0 || pages[0].route !== 'pages/login/index') {
        wx.redirectTo({
          url: '/pages/login/index'
        })
      }
    }
  },

  // 检查token是否有效
  async checkToken() {
    try {
      const res = await wx.request({
        url: `${this.globalData.baseUrl}/user/profile`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        }
      })

      if (res.statusCode === 200 && res.data.code === 200) {
        // 更新用户信息
        this.globalData.userInfo = res.data.data
        // 初始化缓存
        this.initializeCache()
      } else {
        throw new Error(res.data.message || 'Token无效')
      }
    } catch (error) {
      console.error('Token验证失败:', error)
      // token无效，清除存储并跳转到登录页
      wx.removeStorageSync('token')
      this.globalData.token = null
      this.globalData.userInfo = null
      this.globalData.cacheInitialized = false
      this.globalData.sessionsCache = []
      this.globalData.messagesCache = {}
      this.globalData.userInfoCache = null
      wx.redirectTo({
        url: '/pages/login/index'
      })
    }
  },

  // 初始化缓存
  async initializeCache() {
    if (this.globalData.cacheInitialized) {
      console.log('缓存已初始化，跳过')
      return
    }

    console.log('开始初始化缓存...')
    
    try {
      // 获取会话列表
      await this.loadSessionsToCache()
      
      // 获取用户信息
      await this.loadUserInfoToCache()
      
      // 如果有当前会话，加载其消息
      if (this.globalData.currentSessionId) {
        await this.loadMessagesToCache(this.globalData.currentSessionId)
      }
      
      this.globalData.cacheInitialized = true
      this.globalData.lastCacheUpdate = Date.now()
      console.log('缓存初始化完成')
    } catch (error) {
      console.error('缓存初始化失败:', error)
    }
  },

  // 加载会话列表到缓存
  async loadSessionsToCache() {
    try {
      const res = await wx.request({
        url: `${this.globalData.baseUrl}/ai/sessions`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        }
      })

      if (res.statusCode === 200 && res.data && res.data.data) {
        this.globalData.sessionsCache = res.data.data.sessions || []
        console.log('会话列表已缓存，数量:', this.globalData.sessionsCache.length)
      }
    } catch (error) {
      console.error('加载会话列表到缓存失败:', error)
    }
  },

  // 加载用户信息到缓存
  async loadUserInfoToCache() {
    try {
      const res = await wx.request({
        url: `${this.globalData.baseUrl}/user/profile`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        }
      })

      if (res.statusCode === 200 && res.data) {
        let userData = null
        
        // 尝试不同的响应格式
        if (res.data.code === 200 && res.data.data) {
          userData = res.data.data
        } else if (res.data.id) {
          userData = res.data
        }
        
        if (userData) {
          this.globalData.userInfoCache = userData
          this.globalData.userInfo = userData
          console.log('用户信息已缓存')
        }
      }
    } catch (error) {
      console.error('加载用户信息到缓存失败:', error)
    }
  },

  // 加载指定会话的消息到缓存
  async loadMessagesToCache(sessionId) {
    if (this.globalData.messagesCache[sessionId]) {
      console.log(`会话${sessionId}的消息已缓存，跳过加载`)
      return
    }

    try {
      const res = await wx.request({
        url: `${this.globalData.baseUrl}/ai/sessions/${sessionId}/messages`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        },
        data: {
          page: 1,
          page_size: 100
        }
      })

      if (res.statusCode === 200 && res.data && res.data.data) {
        const messages = res.data.data.messages || []
        this.globalData.messagesCache[sessionId] = messages
        console.log(`会话${sessionId}的消息已缓存，数量:`, messages.length)
      }
    } catch (error) {
      console.error(`加载会话${sessionId}消息到缓存失败:`, error)
    }
  },

  // 更新会话列表缓存
  updateSessionsCache(sessions) {
    this.globalData.sessionsCache = sessions
    this.globalData.lastCacheUpdate = Date.now()
  },

  // 更新指定会话的消息缓存
  updateMessagesCache(sessionId, messages) {
    this.globalData.messagesCache[sessionId] = messages
    this.globalData.lastCacheUpdate = Date.now()
  },

  // 添加消息到缓存
  addMessageToCache(sessionId, message) {
    if (!this.globalData.messagesCache[sessionId]) {
      this.globalData.messagesCache[sessionId] = []
    }
    this.globalData.messagesCache[sessionId].push(message)
    this.globalData.lastCacheUpdate = Date.now()
  },

  // 获取缓存的会话列表
  getSessionsFromCache() {
    return this.globalData.sessionsCache
  },

  // 获取缓存的会话消息
  getMessagesFromCache(sessionId) {
    return this.globalData.messagesCache[sessionId] || []
  },

  // 获取缓存的用户信息
  getUserInfoFromCache() {
    return this.globalData.userInfoCache
  },

  // 笔记缓存相关方法
  // 获取缓存的笔记列表
  getNotesFromCache() {
    return this.globalData.notesCache || []
  },

  // 更新笔记缓存
  updateNotesCache(notes) {
    this.globalData.notesCache = notes
    this.globalData.lastCacheUpdate = Date.now()
  },

  // 更新单个笔记的摘要
  updateNoteSummaryInCache(noteId, summary) {
    if (this.globalData.notesCache) {
      const notes = this.globalData.notesCache.map(note => {
        if (note.id === noteId) {
          return { ...note, summary }
        }
        return note
      })
      this.globalData.notesCache = notes
      this.globalData.lastCacheUpdate = Date.now()
    }
  },

  // 清空笔记摘要（当内容更新时）
  clearNoteSummaryInCache(noteId) {
    if (this.globalData.notesCache) {
      const notes = this.globalData.notesCache.map(note => {
        if (note.id === noteId) {
          return { ...note, summary: '' }
        }
        return note
      })
      this.globalData.notesCache = notes
      this.globalData.lastCacheUpdate = Date.now()
    }
  }
}) 