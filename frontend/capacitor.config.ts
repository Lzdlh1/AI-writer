import type { CapacitorConfig } from '@capacitor/cli';

const config: CapacitorConfig = {
  appId: 'com.zougao.app',
  appName: '走稿',
  webDir: 'dist',
  // 使用 http scheme 加载本地页面，避免 https 页面请求 http 服务器时被
  // WebView 的混合内容策略拦截（用户服务器地址为 http:// 时必需）
  androidScheme: 'http',
};

export default config;
