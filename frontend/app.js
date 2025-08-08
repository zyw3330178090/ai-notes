// app.js
App({
  globalData: {
    baseUrl: 'https://zhengyewei-sc.wepie.com/api/v1',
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
      // 预加载缓存数据（不阻塞启动）
      this.preloadCache()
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

  // 预加载缓存数据
  preloadCache() {
    // 异步预加载，不阻塞应用启动
    setTimeout(() => {
      if (!this.globalData.cacheInitialized) {
        console.log('开始预加载缓存...')
        this.initializeCache()
      }
    }, 50) // 减少延迟时间，更快开始预加载
  },

  // 预加载会话列表数据
  preloadSessionsData() {
    // 如果缓存已初始化且有会话数据，直接返回
    if (this.globalData.cacheInitialized && this.globalData.sessionsCache.length > 0) {
      return Promise.resolve(this.globalData.sessionsCache)
    }
    
    // 否则异步加载
    return new Promise((resolve) => {
      setTimeout(() => {
        this.loadSessionsToCache().then(resolve).catch(() => resolve([]))
      }, 100)
    })
  },

  // 检查token是否有效
  checkToken() {
    wx.request({
      url: `${this.globalData.baseUrl}/user/profile`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${this.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.code === 200) {
          // 更新用户信息
          this.globalData.userInfo = res.data.data
          // 初始化缓存
          this.initializeCache()
        } else {
          throw new Error(res.data.message || 'Token无效')
        }
      },
      fail: (error) => {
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
    })
  },

  // 初始化缓存
  initializeCache() {
    if (this.globalData.cacheInitialized) {
      console.log('缓存已初始化，跳过')
      return
    }

    console.log('开始初始化缓存...')
    
    // 并行加载缓存数据，减少等待时间
    let sessionsCompleted = false
    let userInfoCompleted = false
    
    const checkCompletion = () => {
      if (sessionsCompleted && userInfoCompleted) {
        this.globalData.cacheInitialized = true
        this.globalData.lastCacheUpdate = Date.now()
        console.log('缓存初始化完成')
      }
    }
    
    // 加载会话列表
    this.loadSessionsToCache().then(() => {
      sessionsCompleted = true
      checkCompletion()
    }).catch(error => {
      console.warn('会话列表缓存加载失败:', error)
      sessionsCompleted = true
      checkCompletion()
    })
    
    // 加载用户信息
    this.loadUserInfoToCache().then(() => {
      userInfoCompleted = true
      checkCompletion()
    }).catch(error => {
      console.warn('用户信息缓存加载失败:', error)
      userInfoCompleted = true
      checkCompletion()
    })
    
    // 如果有当前会话，加载其消息（异步，不阻塞）
    if (this.globalData.currentSessionId) {
      this.loadMessagesToCache(this.globalData.currentSessionId).catch(error => {
        console.warn('当前会话消息缓存加载失败:', error)
      })
    }
  },

  // 加载会话列表到缓存
  loadSessionsToCache() {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${this.globalData.baseUrl}/ai/sessions`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        },
        success: (res) => {
          console.log('缓存加载会话列表响应:', res)

          if (res.statusCode === 200 && res.data) {
            let sessions = []
            
            // 尝试不同的响应格式
            if (res.data.data && res.data.data.sessions) {
              // 标准格式: {message: "...", data: {sessions: [...], total: 10}}
              sessions = res.data.data.sessions || []
              console.log('缓存使用标准格式解析，会话数量:', sessions.length)
            } else if (res.data.sessions) {
              // 直接格式: {sessions: [...], total: 10}
              sessions = res.data.sessions || []
              console.log('缓存使用直接格式解析，会话数量:', sessions.length)
            } else if (Array.isArray(res.data)) {
              // 数组格式: [...]
              sessions = res.data
              console.log('缓存使用数组格式解析，会话数量:', sessions.length)
            } else {
              console.error('缓存加载不支持的响应格式:', res.data)
              reject(new Error('响应格式不支持'))
              return
            }
            
            this.globalData.sessionsCache = sessions
            console.log('会话列表已缓存，数量:', this.globalData.sessionsCache.length)
            resolve(sessions)
          } else {
            reject(new Error(`服务器响应错误: ${res.statusCode}`))
          }
        },
        fail: (error) => {
          console.error('加载会话列表到缓存失败:', error)
          reject(error)
        }
      })
    })
  },

  // 加载用户信息到缓存
  loadUserInfoToCache() {
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${this.globalData.baseUrl}/user/profile`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        },
        success: (res) => {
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
              
              // 处理AI背景设置
              if (userData.ai_background) {
                wx.setStorageSync('userAIBackground', userData.ai_background)
                console.log('用户AI背景已缓存:', userData.ai_background)
              }
              
              console.log('用户信息已缓存')
              resolve(userData)
            } else {
              reject(new Error('用户数据格式不支持'))
            }
          } else {
            reject(new Error(`服务器响应错误: ${res.statusCode}`))
          }
        },
        fail: (error) => {
          console.error('加载用户信息到缓存失败:', error)
          reject(error)
        }
      })
    })
  },

  // 加载指定会话的消息到缓存
  loadMessagesToCache(sessionId) {
    if (this.globalData.messagesCache[sessionId]) {
      console.log(`会话${sessionId}的消息已缓存，跳过加载`)
      return Promise.resolve()
    }

    return new Promise((resolve, reject) => {
      wx.request({
        url: `${this.globalData.baseUrl}/ai/sessions/${sessionId}/messages`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        },
        data: {
          page: 1,
          page_size: 100
        },
        success: (res) => {
          if (res.statusCode === 200 && res.data && res.data.data) {
            const messages = res.data.data.messages || []
            this.globalData.messagesCache[sessionId] = messages
            console.log(`会话${sessionId}的消息已缓存，数量:`, messages.length)
            resolve(messages)
          } else {
            reject(new Error(`服务器响应错误: ${res.statusCode}`))
          }
        },
        fail: (error) => {
          console.error(`加载会话${sessionId}消息到缓存失败:`, error)
          reject(error)
        }
      })
    })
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

  // 获取缓存的用户AI背景设置
  getUserAIBackgroundFromCache() {
    return wx.getStorageSync('userAIBackground')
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
  },

  // 更新单个笔记缓存
  updateNoteInCache(updatedNote) {
    if (this.globalData.notesCache && updatedNote && updatedNote.id) {
      const notes = this.globalData.notesCache.map(note => {
        if (note && note.id === updatedNote.id) {
          return { ...note, ...updatedNote }
        }
        return note
      })
      this.globalData.notesCache = notes
      this.globalData.lastCacheUpdate = Date.now()
      console.log('笔记缓存已更新:', updatedNote.id)
    } else {
      console.warn('updateNoteInCache: 参数无效或缓存不存在', updatedNote)
    }
  }
}) 