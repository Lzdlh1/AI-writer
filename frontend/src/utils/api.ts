// API 服务器地址：Web 版为空（同源，走 vite 代理/后端静态托管），
// Capacitor App 构建时通过 VITE_API_BASE 注入后端地址（如 http://:5173）
export const API_BASE: string = (import.meta.env.VITE_API_BASE as string) || ''

// 拼接 API 完整地址
export const apiUrl = (path: string): string => API_BASE + path

// 图片地址兼容：完整 URL 原样返回；服务器相对路径（/uploads/... 等）拼接前缀
export const resolveImg = (url?: string): string => {
  if (!url) return ''
  if (/^https?:\/\//i.test(url)) return url
  if (url.startsWith('/')) return API_BASE + url
  return url
}
