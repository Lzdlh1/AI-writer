import { ref, watchEffect } from 'vue'

export const isDarkMode = ref(localStorage.getItem('theme') === 'dark')

watchEffect(() => {
  localStorage.setItem('theme', isDarkMode.value ? 'dark' : 'light')
  document.body.style.backgroundColor = isDarkMode.value ? '#121212' : '#f0f2f5'
})