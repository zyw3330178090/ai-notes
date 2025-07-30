// 全局类型定义
declare global {
  interface IAppOption {
    globalData: {
      baseUrl: string
      token: string | null
      userInfo: UserInfo | null
      needRefreshNotes: boolean
      needRefreshCategories: boolean
    }
    checkToken(): Promise<void>
  }

  interface UserInfo {
    id: number
    username: string
    nickname?: string
    avatar?: string
    created_at: string
    updated_at: string
  }

  interface ApiResponse<T = any> {
    code: number
    message: string
    data: T
  }

  interface LoginResponse {
    token: string
    user: UserInfo
  }

  interface ChatMessage {
    role: 'user' | 'assistant' | 'system'
    content: string
  }
}

export {} 