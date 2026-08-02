import { createApp } from 'vue'
import './style.css'
import './assets/design-system.css'
import App from './App.vue'
import router from './router'
import { API_BASE } from './utils/api'

// Capacitor App 内：WebView 加载本地页面，相对路径 /api 无法直达服务器，
// 这里在全局 fetch 层统一加上服务器前缀，业务代码无需改动
if (API_BASE) {
  const originalFetch = window.fetch.bind(window)
  window.fetch = ((input: RequestInfo | URL, init?: RequestInit) => {
    if (typeof input === 'string') {
      if (input.startsWith('/api')) input = API_BASE + input
    } else if (input instanceof Request) {
      const u = new URL(input.url)
      if (u.pathname.startsWith('/api')) input = new Request(API_BASE + u.pathname + u.search, input)
    } else if (input instanceof URL) {
      if (input.pathname.startsWith('/api')) input = new URL(API_BASE + input.pathname + input.search)
    }
    return originalFetch(input, init)
  }) as typeof fetch
}

const app = createApp(App)
app.use(router)
app.mount('#app')
