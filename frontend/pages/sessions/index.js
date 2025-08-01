// pages/sessions/index.js
const app = getApp()

Page({
  data: {
    sessions: [],
    loading: false,
    hasMore: true,
    page: 1,
    pageSize: 20,
    total: 0
  },

  onLoad() {
    // 初始化缓存（如果还没有初始化）
    if (!app.globalData.cacheInitialized) {
      app.initializeCache()
    }
    // 优先使用缓存加载会话列表
    this.loadSessions(false)
  },

  onShow() {
    // 页面显示时优先使用缓存，只有在缓存为空时才刷新
    const cachedSessions = app.getSessionsFromCache()
    if (cachedSessions && cachedSessions.length > 0) {
      console.log('页面显示时使用缓存，数量:', cachedSessions.length)
      this.setData({
        sessions: cachedSessions,
        page: 1,
        total: cachedSessions.length,
        hasMore: false
      })
    } else {
      console.log('缓存为空，刷新数据')
      this.refreshSessions()
    }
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
        if (res.statusCode === 200 && res.data && res.data.data) {
          const { sessions, total } = res.data.data
          console.log('会话数据:', sessions, total)
          
          // 更新缓存
          if (refresh || page === 1) {
            app.updateSessionsCache(sessions || [])
          }
          
          if (refresh) {
            this.setData({
              sessions: sessions || [],
              page: 1,
              total: total || 0,
              hasMore: (sessions || []).length < (total || 0)
            })
          } else {
            this.setData({
              sessions: [...this.data.sessions, ...(sessions || [])],
              page: page + 1,
              total: total || 0,
              hasMore: this.data.sessions.length + (sessions || []).length < (total || 0)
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