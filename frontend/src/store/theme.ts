import { ref, watchEffect } from 'vue'

export const isDarkMode = ref(localStorage.getItem('theme') === 'dark')

// 与 composables/theme.ts 保持一致：主题类挂在 <html> 上，统一覆盖 :root token
watchEffect(() => {
  const dark = isDarkMode.value
  const root = document.documentElement
  root.classList.toggle('dark', dark)
  root.style.colorScheme = dark ? 'dark' : 'light'
  localStorage.setItem('theme', dark ? 'dark' : 'light')
})
