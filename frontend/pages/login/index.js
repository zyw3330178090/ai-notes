// 获取应用实例
const app = getApp()

Page({
  data: {
    isLogin: true, // true为登录，false为注册
    username: '',
    password: '',
    confirmPassword: '', // 注册时的确认密码
    loading: false
  },

  onLoad() {
    console.log('登录页面加载, baseUrl:', app.globalData.baseUrl)
  },

  // 切换登录/注册模式
  switchMode() {
    this.setData({
      isLogin: !this.data.isLogin,
      username: '',
      password: '',
      confirmPassword: ''
    })
  },

  // 输入用户名
  onInputUsername(e) {
    this.setData({
      username: e.detail.value.trim() // 去除空格
    })
  },

  // 输入密码
  onInputPassword(e) {
    this.setData({
      password: e.detail.value.trim() // 去除空格
    })
  },

  // 输入确认密码
  onInputConfirmPassword(e) {
    this.setData({
      confirmPassword: e.detail.value.trim() // 去除空格
    })
  },

  // 表单提交
  onSubmit() {
    const { isLogin, username, password, confirmPassword } = this.data

    console.log('提交的数据:', { isLogin, username, password, confirmPassword })

    // 表单验证
    if (!username || !password) {
      wx.showToast({
        title: '请输入用户名和密码',
        icon: 'none'
      })
      return
    }

    // 验证用户名长度
    if (username.length < 3 || username.length > 32) {
      wx.showToast({
        title: '用户名长度需要在3-32个字符之间',
        icon: 'none'
      })
      return
    }

    // 验证密码长度
    if (password.length < 6 || password.length > 32) {
      wx.showToast({
        title: '密码长度需要在6-32个字符之间',
        icon: 'none'
      })
      return
    }

    if (!isLogin && password !== confirmPassword) {
      wx.showToast({
        title: '两次输入的密码不一致',
        icon: 'none'
      })
      return
    }

    this.setData({ loading: true })

    const requestUrl = `${app.globalData.baseUrl}${isLogin ? '/user/login' : '/user/register'}`
    console.log('发送请求到:', requestUrl)

    const requestData = {
      username: username,
      password: password
    }
    console.log('请求数据:', requestData)

    if (isLogin) {
      // 登录
      wx.request({
        url: requestUrl,
        method: 'POST',
        header: {
          'content-type': 'application/json'
        },
        data: requestData,
        success: (res) => {
          console.log('登录响应:', res)
          if (res.statusCode === 200 && res.data.code === 200) {
            // 保存token和用户信息
            wx.setStorageSync('token', res.data.data.token)
            app.globalData.token = res.data.data.token
            app.globalData.userInfo = res.data.data.user

            wx.showToast({
              title: '登录成功',
              icon: 'success'
            })

            // 跳转到首页
            wx.switchTab({
              url: '/pages/index/index'
            })
          } else {
            wx.showToast({
              title: res.data.message || '登录失败',
              icon: 'none'
            })
          }
        },
        fail: (error) => {
          console.error('登录请求失败:', error)
          wx.showToast({
            title: error.errMsg || '网络错误',
            icon: 'none'
          })
        },
        complete: () => {
          this.setData({ loading: false })
        }
      })
    } else {
      // 注册
      wx.request({
        url: requestUrl,
        method: 'POST',
        header: {
          'content-type': 'application/json'
        },
        data: requestData,
        success: (registerRes) => {
          console.log('注册响应:', registerRes)
          if (registerRes.statusCode === 200 && registerRes.data.code === 200) {
            // 注册成功后自动登录
            wx.request({
              url: `${app.globalData.baseUrl}/user/login`,
              method: 'POST',
              header: {
                'content-type': 'application/json'
              },
              data: requestData,
              success: (loginRes) => {
                console.log('注册后登录响应:', loginRes)
                if (loginRes.statusCode === 200 && loginRes.data.code === 200) {
                  // 保存token和用户信息
                  wx.setStorageSync('token', loginRes.data.data.token)
                  app.globalData.token = loginRes.data.data.token
                  app.globalData.userInfo = loginRes.data.data.user

                  wx.showToast({
                    title: '注册成功',
                    icon: 'success'
                  })

                  // 跳转到首页
                  wx.switchTab({
                    url: '/pages/index/index'
                  })
                } else {
                  wx.showToast({
                    title: loginRes.data.message || '登录失败',
                    icon: 'none'
                  })
                }
              },
              fail: (error) => {
                console.error('注册后登录请求失败:', error)
                wx.showToast({
                  title: error.errMsg || '网络错误',
                  icon: 'none'
                })
              }
            })
          } else {
            wx.showToast({
              title: registerRes.data.message || '注册失败',
              icon: 'none'
            })
          }
        },
        fail: (error) => {
          console.error('注册请求失败:', error)
          wx.showToast({
            title: error.errMsg || '网络错误',
            icon: 'none'
          })
        },
        complete: () => {
          this.setData({ loading: false })
        }
      })
    }
  }
})