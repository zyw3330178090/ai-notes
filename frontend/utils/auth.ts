// auth.ts
import { post } from './request'

const app = getApp<IAppOption>()

// 登录
export const login = async (username: string, password: string): Promise<void> => {
  try {
    const res = await post<LoginResponse>('/user/login', { username, password }, false)
    // 保存token和用户信息
    wx.setStorageSync('token', res.token)
    app.globalData.token = res.token
    app.globalData.userInfo = res.user
  } catch (error) {
    throw new Error('登录失败：' + (error as Error).message)
  }
}

// 注册
export const register = async (username: string, password: string): Promise<void> => {
  try {
    await post<void>('/user/register', { username, password }, false)
  } catch (error) {
    throw new Error('注册失败：' + (error as Error).message)
  }
}

// 退出登录
export const logout = (): void => {
  wx.removeStorageSync('token')
  app.globalData.token = null
  app.globalData.userInfo = null
  // 跳转到登录页
  wx.redirectTo({
    url: '/pages/login/index'
  })
}

// 检查是否已登录
export const checkLogin = (): boolean => {
  return !!app.globalData.token
}

// 获取当前用户信息
export const getCurrentUser = (): UserInfo | null => {
  return app.globalData.userInfo
} 