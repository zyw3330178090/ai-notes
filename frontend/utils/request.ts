// request.ts
const app = getApp<IAppOption>()

interface RequestOptions {
  url: string;
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  data?: any;
  needToken?: boolean;
}

// 流式请求选项
interface StreamRequestOptions {
  url: string;
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  data?: any;
  needToken?: boolean;
  onMessage?: (data: string) => void;
  onError?: (error: string) => void;
  onComplete?: () => void;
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
      timeout: 10000, // 10秒超时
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

// 流式请求函数
export const streamRequest = (options: StreamRequestOptions) => {
  const { url, method = 'POST', data, needToken = true, onMessage, onError, onComplete } = options

  // 构建请求头
  const header: Record<string, string> = {
    'Content-Type': 'application/json',
    'Accept': 'text/event-stream'
  }

  // 如果需要token，添加到请求头
  if (needToken && app.globalData.token) {
    header['Authorization'] = `Bearer ${app.globalData.token}`
  }

  const requestTask = wx.request({
    url: `${app.globalData.baseUrl}${url}`,
    method,
    data,
    header,
    success: (res: any) => {
      if (res.statusCode === 401) {
        // token失效，清除存储并跳转到登录页
        wx.removeStorageSync('token')
        app.globalData.token = null
        app.globalData.userInfo = null
        wx.redirectTo({
          url: '/pages/login/index'
        })
        onError?.('未授权')
        return
      }
      
      if (res.statusCode >= 200 && res.statusCode < 300) {
        // 处理流式响应
        const responseText = res.data as string
        const lines = responseText.split('\n')
        
        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.substring(6) // 移除 'data: ' 前缀
            if (data.startsWith('[ERROR]')) {
              onError?.(data.substring(7))
            } else if (data.startsWith('[TIMEOUT]')) {
              onError?.(data.substring(9))
            } else if (data.trim()) {
              onMessage?.(data)
            }
          }
        }
        onComplete?.()
      } else {
        onError?.('请求失败')
      }
    },
    fail: (err) => {
      onError?.(err.errMsg || '网络错误')
    }
  })

  return requestTask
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