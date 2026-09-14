import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  build: {
    emptyOutDir: true,
  },
  server: {
    host: '0.0.0.0',
    port: 5174,
    strictPort: true,
    proxy: {
      '/api': {
        // 用 127.0.0.1 而非 localhost：Windows 下 localhost 可能优先解析到 ::1，
        // 导致请求打到其他监听 IPv6 端口的进程，而不是本项目的 Go 后端
        target: 'http://127.0.0.1:5173',
        changeOrigin: true
      }
    }
  }
})
