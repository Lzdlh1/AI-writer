<template>
  <div class="login-container">
    <div class="login-card">
      <div class="logo">🔐 AI Writer</div>
      <p class="subtitle" v-if="!hasAdmin">系统初始化：请设置管理员账号</p>
      <p class="subtitle" v-else>欢迎回来，请登录</p>
      
      <form @submit.prevent="handleLogin" class="login-form">
        <div class="input-group">
          <label>账号</label>
          <input type="text" v-model="username" required placeholder="输入账号名" />
        </div>
        <div class="input-group">
          <label>密码</label>
          <input type="password" v-model="password" required placeholder="输入密码" />
        </div>
        
        <div class="error-msg" v-if="errorMsg">{{ errorMsg }}</div>
        
        <button type="submit" class="submit-btn" :disabled="loading">
          {{ loading ? '处理中...' : (hasAdmin ? '登录' : '创建并登录') }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const hasAdmin = ref(true)
const username = ref('')
const password = ref('')
const errorMsg = ref('')
const loading = ref(false)

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    hasAdmin.value = data.hasAdmin
  } catch (e) {
    errorMsg.value = '无法连接到后端服务器'
  }
})

const handleLogin = async () => {
  errorMsg.value = ''
  loading.value = true
  try {
    const res = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: username.value, password: password.value })
    })
    const data = await res.json()
    if (res.ok) {
      localStorage.setItem('auth_token', data.token)
      router.push('/')
    } else {
      errorMsg.value = data.error || '登录失败'
    }
  } catch (e) {
    errorMsg.value = '网络请求失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: var(--bg-color, #121212);
  color: var(--text-color, #e0e0e0);
}
.login-card {
  background: var(--surface-bg, #1e1e1e);
  padding: 2.5rem;
  border-radius: 16px;
  box-shadow: 0 10px 30px rgba(0,0,0,0.2);
  width: 100%;
  max-width: 360px;
  border: 1px solid var(--border-color, #333);
}
.logo {
  font-size: 1.8rem;
  font-weight: bold;
  text-align: center;
  margin-bottom: 0.5rem;
  background: linear-gradient(135deg, #4A90E2, #8E54E9);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}
.subtitle {
  text-align: center;
  color: var(--text-muted, #999);
  margin-bottom: 2rem;
  font-size: 0.9rem;
}
.input-group {
  margin-bottom: 1.2rem;
}
.input-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-size: 0.85rem;
  color: var(--text-color);
}
.input-group input {
  width: 100%;
  padding: 0.8rem;
  border: 1px solid var(--border-color, #444);
  border-radius: 8px;
  background: var(--bg-color, #121212);
  color: var(--text-color);
  box-sizing: border-box;
}
.input-group input:focus {
  outline: none;
  border-color: #4A90E2;
}
.error-msg {
  color: #ff6b6b;
  font-size: 0.85rem;
  margin-bottom: 1rem;
  text-align: center;
}
.submit-btn {
  width: 100%;
  padding: 0.9rem;
  background: linear-gradient(135deg, #4A90E2, #357ABD);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
  font-weight: bold;
  transition: transform 0.1s;
}
.submit-btn:hover:not(:disabled) {
  transform: scale(0.98);
}
.submit-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}
</style>



