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

  interface Note {
    id: number
    title: string
    content: string
    summary?: string
    user_id: number
    category_id?: number
    created_at: string
    updated_at: string
    is_deleted: boolean
    category?: Category
    source_type: string
    source_url: string
    mindmap_data?: string // 思维导图JSON数据缓存
  }

  interface Category {
    id: number
    name: string
    user_id: number
    created_at: string
    updated_at: string
  }

  interface MindMapNode {
    id: string
    text: string
    level: number
    children: MindMapNode[]
  }

  interface MindMapResponse {
    mermaid_code: string
    structure: MindMapNode
  }
}

export {} 