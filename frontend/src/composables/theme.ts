import { ref, watch } from 'vue'

export const isDarkMode = ref(localStorage.getItem('theme') === 'dark')

const THEME_KEY = 'theme'

/**
 * 把主题类挂在 <html> 上（而不是只挂在 .app-shell）：
 * 只有 :root 级 token 被整体覆盖，body / #app / 路由页等所有层级
 * 才能拿到同一套颜色，避免暗色下局部露出浅色底。
 */
const applyTheme = (dark: boolean) => {
  const root = document.documentElement
  root.classList.toggle('dark', dark)
  // 让原生控件（滚动条、日期选择器、表单自动填充）跟随主题
  root.style.colorScheme = dark ? 'dark' : 'light'
  localStorage.setItem(THEME_KEY, dark ? 'dark' : 'light')
}

watch(isDarkMode, applyTheme, { immediate: true })
