// pages/sessions/index.js
const app = getApp()

Page({
  data: {
    sessions: [],
    loading: false,
    hasMore: true,
    page: 1,
    pageSize: 20,
    total: 0,
    initialized: false // 添加初始化标记
  },

  onLoad() {
    console.log('会话列表页面 onLoad')
    
    // 立即检查缓存并设置数据，不等待异步操作
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0) {
      console.log('onLoad立即使用缓存，数量:', cachedSessions.length)
      this.setData({
        sessions: cachedSessions,
        page: 1,
        total: cachedSessions.length,
        hasMore: false,
        loading: false,
        initialized: true
      })
    } else {
      // 如果没有缓存，立即显示加载状态
      this.setData({ loading: true })
      
      // 尝试预加载数据
      app.preloadSessionsData().then(sessions => {
        if (sessions && sessions.length > 0 && this.data.sessions.length === 0) {
          console.log('预加载成功，设置数据，数量:', sessions.length)
          this.setData({
            sessions: sessions,
            page: 1,
            total: sessions.length,
            hasMore: false,
            loading: false,
            initialized: true
          })
        }
      })
    }
    
    // 异步初始化缓存，不阻塞页面渲染
    this.initializePage()
  },

  // 异步初始化页面
  initializePage() {
    // 初始化缓存（如果还没有初始化）
    if (!app.globalData.cacheInitialized) {
      console.log('开始初始化缓存...')
      app.initializeCache()
    }
    
    // 如果页面还没有数据，尝试从缓存加载
    if (this.data.sessions.length === 0) {
      this.loadSessionsFromCache()
    }
  },

  onShow() {
    console.log('会话列表页面 onShow')
    console.log('当前会话数量:', this.data.sessions.length)
    console.log('页面已初始化:', this.data.initialized)
    
    // 如果页面已初始化且有数据，直接返回，避免重复设置
    if (this.data.initialized && this.data.sessions.length > 0) {
      console.log('页面已初始化且有数据，跳过重复设置')
      return
    }
    
    // 如果页面已初始化但数据为空，检查缓存
    if (this.data.initialized) {
      const cachedSessions = app.getSessionsFromCache()
      if (cachedSessions && cachedSessions.length > 0) {
        console.log('页面显示时使用缓存，数量:', cachedSessions.length)
        this.setData({
          sessions: cachedSessions,
          page: 1,
          total: cachedSessions.length,
          hasMore: false,
          loading: false
        })
        return
      }
    }
    
    // 如果缓存为空且未初始化，等待初始化完成
    if (!this.data.initialized) {
      console.log('页面未初始化，等待初始化完成')
      return
    }
    
    console.log('缓存为空，刷新数据')
    this.refreshSessions()
  },

  // 从缓存加载会话列表
  loadSessionsFromCache() {
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0) {
      console.log('从缓存获取会话列表，数量:', cachedSessions.length)
      
      // 立即设置数据
      this.setData({
        sessions: cachedSessions,
        page: 1,
        total: cachedSessions.length,
        hasMore: false,
        loading: false,
        initialized: true
      })
      
      // 强制触发一次渲染
      this.$forceUpdate && this.$forceUpdate()
      
      return Promise.resolve(true)
    } else {
      console.log('缓存为空，从服务器加载')
      this.loadSessionsFromServer()
      return Promise.resolve(false)
    }
  },

  // 从服务器加载会话列表
  loadSessionsFromServer() {
    console.log('从服务器加载会话列表')
    console.log('请求URL:', `${app.globalData.baseUrl}/ai/sessions`)
    console.log('Token:', app.globalData.token ? '已设置' : '未设置')
    
    return new Promise((resolve, reject) => {
      wx.request({
        url: `${app.globalData.baseUrl}/ai/sessions`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${app.globalData.token}`
        },
        data: {
          page: 1,
          page_size: this.data.pageSize
        },
        success: (res) => {
          console.log('服务器响应状态码:', res.statusCode)
          console.log('服务器响应数据:', res.data)
          console.log('响应数据类型:', typeof res.data)
          console.log('响应数据是否为数组:', Array.isArray(res.data))

          // 检查响应格式
          if (res.statusCode === 200 && res.data) {
            let sessions = []
            let total = 0
            
            // 尝试不同的响应格式
            if (res.data.data && res.data.data.sessions) {
              // 标准格式: {message: "...", data: {sessions: [...], total: 10}}
              sessions = res.data.data.sessions || []
              total = res.data.data.total || 0
              console.log('使用标准格式解析，会话数量:', sessions.length, '总数:', total)
            } else if (res.data.sessions) {
              // 直接格式: {sessions: [...], total: 10}
              sessions = res.data.sessions || []
              total = res.data.total || 0
              console.log('使用直接格式解析，会话数量:', sessions.length, '总数:', total)
            } else if (Array.isArray(res.data)) {
              // 数组格式: [...]
              sessions = res.data
              total = res.data.length
              console.log('使用数组格式解析，会话数量:', sessions.length, '总数:', total)
            } else {
              console.error('不支持的响应格式:', res.data)
              console.error('响应数据结构:', JSON.stringify(res.data, null, 2))
              reject(new Error('服务器响应格式不支持'))
              return
            }
            
            // 更新缓存
            app.updateSessionsCache(sessions)
            
            this.setData({
              sessions: sessions,
              page: 1,
              total: total,
              hasMore: sessions.length < total,
              loading: false,
              initialized: true
            })
            
            console.log('会话列表加载成功，设置数据完成')
            resolve({ sessions, total })
          } else {
            console.error('服务器响应错误:', res)
            reject(new Error(`服务器响应错误: ${res.statusCode}`))
          }
        },
        fail: (error) => {
          console.error('网络请求失败:', error)
          console.error('错误详情:', JSON.stringify(error, null, 2))
          
          // 检查是否是网络连接问题
          if (error.errMsg && error.errMsg.includes('fail')) {
            reject(new Error(`网络连接失败: ${error.errMsg}`))
          } else {
            reject(new Error(`网络请求失败: ${error.errMsg || error.message || '未知错误'}`))
          }
        }
      })
    }).catch((error) => {
      console.error('加载会话列表失败:', error)
      this.setData({
        sessions: [],
        loading: false,
        initialized: true
      })
      
      wx.showToast({
        title: '加载失败',
        icon: 'error'
      })
      
      throw error
    })
  },

  // 加载会话列表（优先使用缓存）
  loadSessions(refresh = false) {
    if (this.data.loading) return

    this.setData({ loading: true })

    // 优先从缓存获取会话列表
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0 && !refresh) {
      console.log('从缓存获取会话列表，数量:', cachedSessions.length)
      this.setData({
        sessions: cachedSessions,
        page: 1,
        total: cachedSessions.length,
        hasMore: false, // 缓存中的数据通常是完整的
        loading: false
      })
      return
    }

    // 如果缓存中没有数据或需要刷新，从后端获取
    console.log('从后端获取会话列表，refresh:', refresh, '缓存数量:', cachedSessions ? cachedSessions.length : 0)
    const page = refresh ? 1 : this.data.page
    const pageSize = this.data.pageSize

    wx.request({
      url: `${app.globalData.baseUrl}/ai/sessions`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        page: page,
        page_size: pageSize
      },
      success: (res) => {
        console.log('会话列表响应:', res)
        
        if (res.statusCode === 200 && res.data) {
          let sessions = []
          let total = 0
          
          // 尝试不同的响应格式
          if (res.data.data && res.data.data.sessions) {
            // 标准格式: {message: "...", data: {sessions: [...], total: 10}}
            sessions = res.data.data.sessions || []
            total = res.data.data.total || 0
            console.log('使用标准格式解析，会话数量:', sessions.length, '总数:', total)
          } else if (res.data.sessions) {
            // 直接格式: {sessions: [...], total: 10}
            sessions = res.data.sessions || []
            total = res.data.total || 0
            console.log('使用直接格式解析，会话数量:', sessions.length, '总数:', total)
          } else if (Array.isArray(res.data)) {
            // 数组格式: [...]
            sessions = res.data
            total = res.data.length
            console.log('使用数组格式解析，会话数量:', sessions.length, '总数:', total)
          } else {
            console.error('不支持的响应格式:', res.data)
            wx.showToast({
              title: '响应格式错误',
              icon: 'error'
            })
            return
          }
          
          // 更新缓存
          if (refresh || page === 1) {
            app.updateSessionsCache(sessions)
          }
          
          if (refresh) {
            this.setData({
              sessions: sessions,
              page: 1,
              total: total,
              hasMore: sessions.length < total
            })
          } else {
            this.setData({
              sessions: [...this.data.sessions, ...sessions],
              page: page + 1,
              total: total,
              hasMore: this.data.sessions.length + sessions.length < total
            })
          }
        } else {
          console.error('加载会话列表失败:', res)
          wx.showToast({
            title: '加载失败',
            icon: 'error'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      },
      complete: () => {
        this.setData({ loading: false })
        wx.stopPullDownRefresh()
      }
    })
  },

  // 刷新会话列表
  refreshSessions() {
    this.loadSessions(true)
  },

  // 创建新会话
  createSession() {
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
          const session = res.data.data
          console.log('创建会话成功:', session)
          
          // 更新缓存
          const currentSessions = app.getSessionsFromCache()
          const updatedSessions = [session, ...currentSessions]
          app.updateSessionsCache(updatedSessions)
          
          // 设置全局会话ID
          app.globalData.currentSessionId = session.id
          // 跳转到AI聊天页面
          wx.switchTab({
            url: '/pages/ai/index'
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

  // 点击会话项
  onSessionTap(e) {
    console.log('点击会话项:', e.currentTarget.dataset)
    const sessionId = e.currentTarget.dataset.id
    if (sessionId) {
      console.log('跳转到AI页面，会话ID:', sessionId)
      // 设置全局会话ID
      app.globalData.currentSessionId = sessionId
      wx.switchTab({
        url: '/pages/ai/index'
      })
    } else {
      console.error('会话ID为空')
      wx.showToast({
        title: '会话ID错误',
        icon: 'error'
      })
    }
  },

  // 长按会话项
  onSessionLongTap(e) {
    const sessionId = e.currentTarget.dataset.id
    const sessionTitle = e.currentTarget.dataset.title
    
    wx.showActionSheet({
      itemList: ['编辑标题', '删除会话'],
      success: (res) => {
        if (res.tapIndex === 0) {
          this.editSessionTitle(sessionId, sessionTitle)
        } else if (res.tapIndex === 1) {
          this.deleteSession(sessionId)
        }
      }
    })
  },

  // 编辑会话标题
  editSessionTitle(sessionId, currentTitle) {
    wx.showModal({
      title: '编辑标题',
      content: '请输入新的会话标题',
      editable: true,
      placeholderText: currentTitle,
      success: (res) => {
        if (res.confirm && res.content.trim()) {
          wx.request({
            url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}/title`,
            method: 'PUT',
            header: {
              'Content-Type': 'application/json',
              'Authorization': `Bearer ${app.globalData.token}`
            },
            data: {
              title: res.content.trim()
            },
            success: (res) => {
              if (res.statusCode === 200) {
                // 更新缓存
                const currentSessions = app.getSessionsFromCache()
                const updatedSessions = currentSessions.map(s => {
                  if (s.id === parseInt(sessionId)) {
                    return { ...s, title: res.content.trim() }
                  }
                  return s
                })
                app.updateSessionsCache(updatedSessions)
                
                // 更新页面数据
                this.setData({
                  sessions: updatedSessions
                })
                
                wx.showToast({
                  title: '更新成功',
                  icon: 'success'
                })
              } else {
                wx.showToast({
                  title: '更新失败',
                  icon: 'error'
                })
              }
            },
            fail: () => {
              wx.showToast({
                title: '网络错误',
                icon: 'error'
              })
            }
          })
        }
      }
    })
  },

  // 删除会话
  deleteSession(sessionId) {
    wx.showModal({
      title: '确认删除',
      content: '删除后无法恢复，确定要删除这个会话吗？',
      success: (res) => {
        if (res.confirm) {
          wx.request({
            url: `${app.globalData.baseUrl}/ai/sessions/${sessionId}`,
            method: 'DELETE',
            header: {
              'Authorization': `Bearer ${app.globalData.token}`
            },
            success: (res) => {
              if (res.statusCode === 200) {
                // 更新缓存
                const currentSessions = app.getSessionsFromCache()
                const updatedSessions = currentSessions.filter(s => s.id !== parseInt(sessionId))
                app.updateSessionsCache(updatedSessions)
                
                // 删除对应的消息缓存
                delete app.globalData.messagesCache[sessionId]
                
                // 更新页面数据
                this.setData({
                  sessions: updatedSessions
                })
                
                wx.showToast({
                  title: '删除成功',
                  icon: 'success'
                })
              } else {
                wx.showToast({
                  title: '删除失败',
                  icon: 'error'
                })
              }
            },
            fail: () => {
              wx.showToast({
                title: '网络错误',
                icon: 'error'
              })
            }
          })
        }
      }
    })
  },

  // 下拉刷新
  onPullDownRefresh() {
    this.refreshSessions()
  },

  // 上拉加载更多
  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadSessions()
    }
  }
}) 