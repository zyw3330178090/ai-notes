/// <reference path="./wx/index.d.ts" />

declare namespace WechatMiniprogram {
  interface Wx {
    request(options: RequestOptions): void;
    getStorageSync(key: string): any;
    setStorageSync(key: string, data: any): void;
    removeStorageSync(key: string): void;
  }

  interface RequestOptions {
    url: string;
    method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
    data?: any;
    header?: object;
    success?(res: { statusCode: number; data: any }): void;
    fail?(error: any): void;
  }

  interface UserInfo {
    nickName: string;
    avatarUrl: string;
    gender: number;
    country: string;
    province: string;
    city: string;
    language: string;
  }

  type GetUserInfoSuccessCallback = (res: {
    userInfo: UserInfo;
    rawData: string;
    signature: string;
    encryptedData: string;
    iv: string;
  }) => void;
}

declare const wx: WechatMiniprogram.Wx; 