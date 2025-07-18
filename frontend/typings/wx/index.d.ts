/// <reference path="../types/api.d.ts" />

declare namespace WechatMiniprogram {
  interface Wx {
    request(options: RequestOptions): Promise<RequestSuccessCallbackResult>;
    getStorageSync(key: string): any;
    setStorageSync(key: string, data: any): void;
    removeStorageSync(key: string): void;
    showToast(options: ShowToastOptions): void;
    redirectTo(options: RedirectToOptions): void;
    switchTab(options: SwitchTabOptions): void;
  }

  interface RequestOptions {
    url: string;
    method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
    data?: any;
    header?: Record<string, string>;
  }

  interface RequestSuccessCallbackResult {
    data: any;
    statusCode: number;
    header: Record<string, string>;
  }

  interface ShowToastOptions {
    title: string;
    icon?: 'success' | 'error' | 'loading' | 'none';
    duration?: number;
    mask?: boolean;
  }

  interface RedirectToOptions {
    url: string;
  }

  interface SwitchTabOptions {
    url: string;
  }

  interface Page {
    route: string;
  }

  interface Input {
    detail: {
      value: string;
    };
  }
}

declare const wx: WechatMiniprogram.Wx;
declare function getCurrentPages(): WechatMiniprogram.Page[];
declare function getApp<T>(): T;
declare function Page(options: any): void; 