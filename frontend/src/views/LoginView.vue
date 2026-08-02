<template>
  <main class="min-h-screen flex items-center justify-center px-4 py-10" style="min-height: 100vh; background: var(--bg-base-default);">
    <div class="flex w-full flex-col" style="max-width: 360px; border-radius: var(--radius-10); border: 1px solid var(--border-neutral-l1); background: var(--bg-base-secondary); box-shadow: 0 16px 40px 0 var(--special-bgtabsoverlay); padding: 40px 32px;">

      <div class="flex flex-col items-center text-center" style="gap: 12px;">
        <img src="/assets/icons/logo.svg" width="32" height="32" alt="">
        <h1 style="margin: 0; font-family: var(--font-family-heading); font-size: var(--heading-md-font-size, 20px); font-weight: 600; line-height: 28px; background: linear-gradient(135deg, var(--bg-brand) 0%, var(--status-success-hover, #5ed4ad) 100%); -webkit-background-clip: text; background-clip: text; -webkit-text-fill-color: transparent; color: transparent;">走稿</h1>
        <p v-if="!hasAdmin" style="margin: 0; font-size: 12px; line-height: 16px; color: var(--text-secondary);">系统初始化：请设置管理员账号</p>
        <p v-else style="margin: 0; font-size: 12px; line-height: 16px; color: var(--text-secondary);">欢迎回来，请登录</p>
      </div>

      <!-- 服务器地址配置（App 版必填，网页版留空走同源） -->
      <div style="display:flex;flex-direction:column;gap:6px;">
        <div style="display:flex;justify-content:space-between;align-items:center;">
          <label for="server-url" style="font-size:11px;font-weight:500;color:var(--text-secondary);">服务器地址</label>
          <span v-if="serverUrl" style="font-size:10px;color:var(--status-success-default);">已保存 ✓</span>
        </div>
        <div class="ds-input" style="height:36px;border-radius:var(--radius-6);">
          <input id="server-url" type="text" v-model="serverUrl" placeholder="http://你的服务器IP:5173" @change="saveServerUrl">
        </div>
        <p style="margin:0;font-size:10px;line-height:14px;color:var(--text-tertiary);">手机 App 需填写你自己的服务器地址；网页版请留空（自动使用当前网站）。</p>
      </div>

      <form @submit.prevent="handleLogin" class="flex flex-col" style="gap: 20px;" novalidate>
        <div class="flex flex-col" style="gap: 6px;">
          <label for="login-account" style="font-size: 13px; font-weight: 500; line-height: 20px; color: var(--text-default);">账号</label>
          <div class="ds-input focus-within:shadow-[0_0_0_3px_var(--bg-brand-popup)]" style="height: 36px; border-radius: var(--radius-6);">
            <input id="login-account" type="text" v-model="username" autocomplete="username" placeholder="请输入账号">
          </div>
        </div>

        <div class="flex flex-col" style="gap: 6px;">
          <label for="login-password" style="font-size: 13px; font-weight: 500; line-height: 20px; color: var(--text-default);">密码</label>
          <div class="ds-input focus-within:shadow-[0_0_0_3px_var(--bg-brand-popup)]" style="height: 36px; border-radius: var(--radius-6);">
            <span class="ds-input__icon"><img src="/assets/icons/lock.svg" width="14" height="14" alt="" class="icon"></span>
            <input id="login-password" :type="showPwd ? 'text' : 'password'" v-model="password" autocomplete="current-password" placeholder="请输入密码">
            <button type="button" @click="showPwd = !showPwd" :aria-label="showPwd ? '隐藏密码' : '显示密码'" class="flex shrink-0 cursor-pointer items-center justify-center border-0 bg-transparent p-0" style="color: var(--icon-secondary);">
              <img :src="showPwd ? '/assets/icons/x.svg' : '/assets/icons/eye.svg'" width="14" height="14" alt="">
            </button>
          </div>
        </div>

        <p v-if="errorMsg" style="margin: 0; font-size: 10px; line-height: 14px; color: var(--status-error-default);">{{ errorMsg }}</p>

        <button type="submit" class="ds-btn ds-btn--brand w-full transition-transform duration-150 hover:-translate-y-px hover:shadow-[0_8px_24px_0_var(--special-bgtabsoverlay)]" style="height: 36px; border-radius: var(--radius-6); border: none; background: linear-gradient(135deg, var(--bg-brand) 0%, var(--status-success-hover, #5ed4ad) 100%); color: var(--text-onbrand);" :disabled="loading">
          <span>{{ loading ? '处理中...' : (hasAdmin ? '登录' : '创建并登录') }}</span>
        </button>
      </form>
    </div>
  </main>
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
const showPwd = ref(false)

// 服务器地址：App 版由用户自行填写（存 localStorage），网页版留空走同源
const serverUrl = ref(localStorage.getItem('server_url') || '')
const saveServerUrl = () => {
  localStorage.setItem('server_url', serverUrl.value.trim())
}

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    if (!res.ok) throw new Error('bad status')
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
</style>
