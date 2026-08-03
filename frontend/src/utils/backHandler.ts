// 全局系统返回键处理链（Android backButton）
// 各页面组件可注册"优先处理器"（如关闭弹窗/抽屉），未处理时由 main.ts 执行路由返回/退出
type BackHandler = () => boolean
const handlers: BackHandler[] = []

// 注册返回处理器，返回注销函数。handler 返回 true 表示已消费本次返回。
export const registerBackHandler = (h: BackHandler): (() => void) => {
  handlers.push(h)
  return () => {
    const i = handlers.indexOf(h)
    if (i >= 0) handlers.splice(i, 1)
  }
}

// 按注册顺序（后进先出）尝试处理返回
export const runBackHandlers = (): boolean => {
  for (let i = handlers.length - 1; i >= 0; i--) {
    if (handlers[i]()) return true
  }
  return false
}
