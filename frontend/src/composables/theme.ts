import { ref, watch } from 'vue'

export const isDarkMode = ref(localStorage.getItem('theme') === 'dark')

watch(isDarkMode, (val) => {
  localStorage.setItem('theme', val ? 'dark' : 'light')
  document.body.style.backgroundColor = val ? '#121212' : '#f0f2f5'
}, { immediate: true })
