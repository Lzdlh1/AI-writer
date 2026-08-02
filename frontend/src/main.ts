import { createApp } from 'vue'
import './style.css'
import './assets/design-system.css'
import App from './App.vue'
import router from './router'
import { getApiBase } from './utils/api'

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
