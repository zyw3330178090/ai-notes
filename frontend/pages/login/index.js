// 获取应用实例
const app = getApp()

Page({
  data: {},

  onLoad() {
    // 检查是否已登录
    const token = wx.getStorageSync('token')
    if (token) {
      wx.switchTab({
        url: '/pages/index/index'
      })
    }
  },

  // 微信登录
  wechatLogin() {
    console.log('开始登录流程')
    wx.showLoading({
      title: '登录中...',
    })

    // 先尝试直接登录，不获取用户信息
    this.loginWithoutUserInfo()
  },

  // 直接登录（不获取用户信息）
  loginWithoutUserInfo() {
    wx.login({
      success: (res) => {
        console.log('wx.login 成功:', res)
        if (res.code) {
          const requestUrl = `${app.globalData.baseUrl}/wechat/login`
          console.log('请求URL:', requestUrl)

          wx.request({
            url: requestUrl,
            method: 'POST',
            header: {
              'Content-Type': 'application/json'
            },
            data: {
              code: res.code,
              username: '',
              avatar: ''
            },
            success: (loginRes) => {
              wx.hideLoading()
              console.log('登录响应:', loginRes)
              if (loginRes.statusCode === 200 && loginRes.data.code === 200) {
                const { token, user } = loginRes.data.data
                
                // 检查用户信息是否完整
                if (user.username && user.avatar) {
                  // 用户信息完整，直接登录成功
                  this.handleLoginSuccess(token, user)
                } else {
                  // 用户信息不完整，需要获取微信信息
                  this.getUserProfileAndUpdate(user.id, token)
                }
              } else {
                wx.showToast({
                  title: loginRes.data.message || '登录失败',
                  icon: 'none'
                })
              }
            },
            fail: (error) => {
              console.error('请求失败:', error)
              wx.hideLoading()
              wx.showToast({
                title: '网络错误',
                icon: 'none'
              })
            }
          })
        } else {
          console.error('wx.login 失败:', res)
          wx.hideLoading()
          wx.showToast({
            title: '登录失败',
            icon: 'none'
          })
        }
      },
      fail: (error) => {
        console.error('wx.login 调用失败:', error)
        wx.hideLoading()
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      }
    })
  },

  // 获取用户信息并更新
  getUserProfileAndUpdate(userId, token) {
    wx.getUserProfile({
      desc: '用于完善用户资料',
      success: (userInfoRes) => {
        console.log('获取用户信息成功:', userInfoRes)
        const { nickName, avatarUrl } = userInfoRes.userInfo
        
        // 更新用户信息
        wx.request({
          url: `${app.globalData.baseUrl}/user/profile`,
          method: 'PUT',
          header: {
            'Authorization': 'Bearer ' + token,
            'Content-Type': 'application/json'
          },
          data: {
            username: nickName || '微信用户',
            avatar: avatarUrl || '/assets/images/default-avatar.png'
          },
          success: (updateRes) => {
            if (updateRes.statusCode === 200) {
              // 重新获取用户信息
              this.getUpdatedUserInfo(token)
            } else {
              this.handleLoginSuccess(token, { id: userId })
            }
          },
          fail: () => {
            this.handleLoginSuccess(token, { id: userId })
          }
        })
      },
      fail: (error) => {
        console.error('获取用户信息失败:', error)
        wx.hideLoading()
        wx.showToast({
          title: '需要授权获取用户信息',
          icon: 'none'
        })
      }
    })
  },

  // 获取更新后的用户信息
  getUpdatedUserInfo(token) {
    wx.request({
      url: `${app.globalData.baseUrl}/user/profile`,
      method: 'GET',
      header: {
        'Authorization': 'Bearer ' + token
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.code === 200) {
          this.handleLoginSuccess(token, res.data.data)
        } else {
          this.handleLoginSuccess(token, {})
        }
      },
      fail: () => {
        this.handleLoginSuccess(token, {})
      }
    })
  },

  // 处理登录成功
  handleLoginSuccess(token, user) {
    // 保存token和用户信息
    wx.setStorageSync('token', token)
    wx.setStorageSync('userInfo', user)
    // 设置全局数据
    app.globalData.token = token
    app.globalData.userInfo = user
    
    wx.showToast({
      title: '登录成功',
      icon: 'success',
      duration: 1500,
      success: () => {
        // 延迟跳转，让用户看到成功提示
        setTimeout(() => {
          wx.switchTab({
            url: '/pages/index/index'
          })
        }, 1500)
      }
    })
  }
})