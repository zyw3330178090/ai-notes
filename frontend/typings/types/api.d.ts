// API响应的基础接口
interface ApiResponse<T = any> {
  code: number;
  message: string;
  data?: T;
}

// 登录响应数据
interface LoginResponse {
  token: string;
  user: {
    id: number;
    username: string;
    created_at: string;
    updated_at: string;
  };
}

// 用户信息
interface UserInfo {
  id: number;
  username: string;
  created_at: string;
  updated_at: string;
} 