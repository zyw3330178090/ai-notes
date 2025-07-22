// app.js
App({
  globalData: {
    baseUrl: 'http://127.0.0.1:8080/api/v1',
    token: null,
    userInfo: null,
    needRefreshNotes: false,    // 添加笔记刷新标记
    needRefreshCategories: false // 添加分类刷新标记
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
        url: `${this.globalData.baseUrl}/user/info`,
        method: 'GET',
        header: {
          'Authorization': `Bearer ${this.globalData.token}`
        }
      })

      if (res.statusCode === 200 && res.data.code === 200) {
        // 更新用户信息
        this.globalData.userInfo = res.data.data
      } else {
        throw new Error(res.data.message || 'Token无效')
      }
    } catch (error) {
      console.error('Token验证失败:', error)
      // token无效，清除存储并跳转到登录页
      wx.removeStorageSync('token')
      this.globalData.token = null
      this.globalData.userInfo = null
      wx.redirectTo({
        url: '/pages/login/index'
      })
    }
  }
}) 