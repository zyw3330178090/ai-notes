// request.ts
const app = getApp<IAppOption>()

interface RequestOptions {
  url: string;
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  data?: any;
  needToken?: boolean;
}

// 请求函数
export const request = <T>(options: RequestOptions): Promise<T> => {
  const { url, method = 'GET', data, needToken = true } = options

  return new Promise((resolve, reject) => {
    // 构建请求头
    const header: Record<string, string> = {
      'Content-Type': 'application/json'
    }

    // 如果需要token，添加到请求头
    if (needToken && app.globalData.token) {
      header['Authorization'] = `Bearer ${app.globalData.token}`
    }

    wx.request({
      url: `${app.globalData.baseUrl}${url}`,
      method,
      data,
      header,
      success: (res: any) => {
        const response = res.data as ApiResponse<T>
        if (res.statusCode === 401) {
          // token失效，清除存储并跳转到登录页
          wx.removeStorageSync('token')
          app.globalData.token = null
          app.globalData.userInfo = null
          wx.redirectTo({
            url: '/pages/login/index'
          })
          reject(new Error('未授权'))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300 && response.code === 200) {
          resolve(response.data as T)
        } else {
          reject(new Error(response.message || '请求失败'))
        }
      },
      fail: (err) => {
        reject(new Error(err.errMsg || '网络错误'))
      }
    })
  })
}

// 导出常用请求方法
export const get = <T>(url: string, needToken = true) => {
  return request<T>({ url, method: 'GET', needToken })
}

export const post = <T>(url: string, data: any, needToken = true) => {
  return request<T>({ url, method: 'POST', data, needToken })
}

export const put = <T>(url: string, data: any, needToken = true) => {
  return request<T>({ url, method: 'PUT', data, needToken })
}

export const del = <T>(url: string, needToken = true) => {
  return request<T>({ url, method: 'DELETE', needToken })
} 