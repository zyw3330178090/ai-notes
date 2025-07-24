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

    // 获取用户登录凭证
    wx.login({
      success: (res) => {
        console.log('wx.login 成功:', res)
        if (res.code) {
          const requestUrl = `${app.globalData.baseUrl}/wechat/login`
          console.log('请求URL:', requestUrl)
          console.log('baseUrl:', app.globalData.baseUrl)

          wx.request({
            url: requestUrl,
            method: 'POST',
            header: {
              'Content-Type': 'application/json'
            },
            data: {
              code: res.code,
              username: '微信用户',
              avatar: '/assets/images/default-avatar.png'
            },
            success: (loginRes) => {
              wx.hideLoading()
              console.log('登录响应:', loginRes)
              if (loginRes.statusCode === 200 && loginRes.data.code === 200) {
                const { token, user } = loginRes.data.data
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
              } else {
                wx.showToast({
                  title: loginRes.data.message || '登录失败',
                  icon: 'none'
                })
              }
            },
            fail: (error) => {
              console.error('请求失败:', error)
              console.error('请求URL:', requestUrl)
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
  }
})