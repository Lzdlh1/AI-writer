// 服务器地址配置：
// - 网页版（部署在服务器上）：使用同源相对路径，无需配置，此函数返回空字符串
// - App 版（Capacitor 打包）：用户在应用内「服务器设置」中填写自己的服务器地址，
//   保存到 localStorage（key: server_url），所有 API 请求与图片均基于该地址
// 这样源码不包含任何具体服务器信息，任何人拿到源码/安装包都只能连自己的服务器。

// 规范化用户填写的地址：缺失协议时自动补 http://，去掉末尾斜杠
const normalizeBase = (raw: string): string => {
  let v = raw.trim().replace(/\/+$/, '')
  if (v && !/^https?:\/\//i.test(v)) v = 'http://' + v
  return v
}

export const getApiBase = (): string => {
  const saved = localStorage.getItem('server_url')
  if (saved && saved.trim()) return normalizeBase(saved)
  return (import.meta.env.VITE_API_BASE as string) || ''
}

// 拼接 API 完整地址
export const apiUrl = (path: string): string => getApiBase() + path

// 图片地址兼容：完整 URL 原样返回；服务器相对路径（/uploads/... 等）拼接用户配置的前缀
export const resolveImg = (url?: string): string => {
  if (!url) return ''
  if (/^https?:\/\//i.test(url)) return url
  if (url.startsWith('/')) return getApiBase() + url
  return url
}
