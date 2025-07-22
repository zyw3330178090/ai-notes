// 获取应用实例
const app = getApp()

Page({
  data: {
    username: '',
    password: '',
    isRegister: false
  },

  // 切换注册/登录模式
  toggleMode() {
    this.setData({
      isRegister: !this.data.isRegister,
      username: '',
      password: ''
    })
  },

  // 用户名输入
  onUsernameInput(e) {
    this.setData({
      username: e.detail.value
    })
  },

  // 密码输入
  onPasswordInput(e) {
    this.setData({
      password: e.detail.value
    })
  },

  // 登录
  onLogin() {
    const { username, password } = this.data
    
    if (!username || !password) {
      wx.showToast({
        title: '请输入用户名和密码',
        icon: 'none'
      })
      return
    }

    wx.request({
      url: `${app.globalData.baseUrl}/login`,
      method: 'POST',
      data: {
        username,
        password
      },
      success: (res) => {
        if (res.statusCode === 200) {
          // 保存token和用户信息
          app.globalData.token = res.data.data.token
          app.globalData.userInfo = res.data.data.user
          
          // 跳转到首页
          wx.switchTab({
            url: '/pages/index/index'
          })
        } else {
          wx.showToast({
            title: res.data.error || '登录失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      }
    })
  },

  // 注册
  onRegister() {
    const { username, password } = this.data
    
    if (!username || !password) {
      wx.showToast({
        title: '请输入用户名和密码',
        icon: 'none'
      })
      return
    }

    if (password.length < 6) {
      wx.showToast({
        title: '密码至少6位',
        icon: 'none'
      })
      return
    }

    wx.request({
      url: `${app.globalData.baseUrl}/register`,  // 修改这里，移除user前缀
      method: 'POST',
      data: {
        username,
        password
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({
            title: '注册成功',
            icon: 'success'
          })
          // 切换到登录模式
          this.setData({
            isRegister: false
          })
        } else {
          wx.showToast({
            title: res.data.error || '注册失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      }
    })
  },

  // 提交表单
  onSubmit() {
    if (this.data.isRegister) {
      this.onRegister()
    } else {
      this.onLogin()
    }
  }
})