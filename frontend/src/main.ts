import { createApp } from 'vue'
import './style.css'
import './assets/design-system.css'
import App from './App.vue'
import router from './router'
import { getApiBase } from './utils/api'
import { runBackHandlers } from './utils/backHandler'
import { Capacitor } from '@capacitor/core'
import { App as CapacitorApp } from '@capacitor/app'

// 系统返回键（Android）：先让组件处理（关弹窗/抽屉），再按路由返回/退出
if (Capacitor.isNativePlatform()) {
  CapacitorApp.addListener('backButton', () => {
    if (runBackHandlers()) return
    const path = router.currentRoute.value.path
    if (path === '/' || path === '/login') {
      CapacitorApp.exitApp()
    } else {
      // 工作区等子页面：返回书架
      router.push('/')
    }
  })
}

// Capacitor App 内：WebView 加载本地页面，相对路径 /api 无法直达服务器，
// 这里在全局 fetch 层动态加上用户配置的服务器前缀（见 utils/api.ts），业务代码无需改动
const originalFetch = window.fetch.bind(window)
window.fetch = ((input: RequestInfo | URL, init?: RequestInit) => {
  const base = getApiBase()
  if (base) {
    if (typeof input === 'string') {
      if (input.startsWith('/api')) input = base + input
    } else if (input instanceof Request) {
      const u = new URL(input.url)
      if (u.pathname.startsWith('/api')) input = new Request(base + u.pathname + u.search, input)
    } else if (input instanceof URL) {
      if (input.pathname.startsWith('/api')) input = new URL(base + input.pathname + input.search)
    }
  }
  return originalFetch(input, init)
}) as typeof fetch

const app = createApp(App)
app.use(router)
app.mount('#app')
