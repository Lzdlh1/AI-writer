<template>
  <main class="min-h-screen flex items-center justify-center px-4 py-10" style="min-height: 100vh; background: var(--bg-base-default);">
    <div class="login-card flex w-full flex-col" style="max-width: 360px; border-radius: var(--radius-16); border: 1px solid var(--border-neutral-l1); background: var(--bg-base-secondary); box-shadow: 0 16px 40px 0 var(--special-bgtabsoverlay); padding: 40px 32px;">

      <div class="flex flex-col items-center text-center" style="gap: 12px; margin-bottom: 24px;">
        <img src="/assets/icons/logo.svg" width="32" height="32" alt="">
        <h1 style="margin: 0; font-family: var(--font-family-heading); font-size: var(--heading-md-font-size, 20px); font-weight: 600; line-height: 28px; background: linear-gradient(135deg, var(--bg-brand) 0%, var(--status-success-hover, #5ed4ad) 100%); -webkit-background-clip: text; background-clip: text; -webkit-text-fill-color: transparent; color: transparent;">走稿</h1>
        <p v-if="!hasAdmin" style="margin: 0; font-size: 12px; line-height: 16px; color: var(--text-secondary);">系统初始化：请设置管理员账号</p>
        <p v-else style="margin: 0; font-size: 12px; line-height: 16px; color: var(--text-secondary);">欢迎回来，请登录</p>
      </div>

      <!-- 服务器地址配置（App 版必填，网页版留空走同源） -->
      <div class="login-server" style="display:flex;flex-direction:column;gap:8px;margin-bottom:20px;">
        <div style="display:flex;justify-content:space-between;align-items:center;">
          <label for="server-url" style="font-size:11px;font-weight:500;color:var(--text-secondary);">服务器地址</label>
          <span v-if="!serverUrl.trim()" style="font-size:10px;color:var(--status-warning-default);">{{ isNativeApp ? 'App 版必填' : '同源模式' }}</span>
          <span v-else-if="connecting" style="font-size:10px;color:var(--text-tertiary);">检测中...</span>
          <span v-else-if="connected" style="font-size:10px;color:var(--status-success-default);">已连接 ✓</span>
          <span v-else style="font-size:10px;color:var(--status-error-default);">连接失败</span>
        </div>
        <div class="ds-input" style="height:38px;border-radius:var(--radius-10);">
          <input id="server-url" type="text" v-model="serverUrl" placeholder="http://你的服务器IP:5173" @input="saveServerUrlSilent" @keyup.enter="saveServerUrl">
        </div>
        <div style="display:flex;align-items:center;gap:6px;">
          <button type="button" class="ds-btn ds-btn--sm ds-btn--secondary" style="height:26px;flex-shrink:0;border-radius:var(--radius-full);" @click="saveServerUrl">保存并检测</button>
          <p v-if="serverError" style="margin:0;font-size:10px;line-height:14px;color:var(--status-error-default);">{{ serverError }}</p>
          <p v-else style="margin:0;font-size:10px;line-height:14px;color:var(--text-tertiary);">App 需填写你自己的服务器地址；网页版留空。</p>
        </div>
      </div>

      <form @submit.prevent="handleLogin" class="flex flex-col" style="gap: 20px;" novalidate>
        <div class="flex flex-col" style="gap: 6px;">
          <label for="login-account" style="font-size: 13px; font-weight: 500; line-height: 20px; color: var(--text-default);">账号</label>
          <div class="ds-input" style="height: 38px; border-radius: var(--radius-10);">
            <input id="login-account" type="text" v-model="username" autocomplete="username" placeholder="请输入账号">
          </div>
        </div>

        <div class="flex flex-col" style="gap: 6px;">
          <label for="login-password" style="font-size: 13px; font-weight: 500; line-height: 20px; color: var(--text-default);">密码</label>
          <div class="ds-input" style="height: 38px; border-radius: var(--radius-10);">
            <span class="ds-input__icon"><img src="/assets/icons/lock.svg" width="14" height="14" alt="" class="icon"></span>
            <input id="login-password" :type="showPwd ? 'text' : 'password'" v-model="password" autocomplete="current-password" placeholder="请输入密码">
            <button type="button" @click="showPwd = !showPwd" :aria-label="showPwd ? '隐藏密码' : '显示密码'" class="flex shrink-0 cursor-pointer items-center justify-center border-0 bg-transparent p-0" style="color: var(--icon-secondary);">
              <img :src="showPwd ? '/assets/icons/x.svg' : '/assets/icons/eye.svg'" width="14" height="14" alt="">
            </button>
          </div>
        </div>

        <p v-if="errorMsg" style="margin: 0; font-size: 10px; line-height: 14px; color: var(--status-error-default);">{{ errorMsg }}</p>

        <button type="submit" class="login-submit ds-btn ds-btn--brand w-full" style="height: 40px; border-radius: var(--radius-10); border: none; background: linear-gradient(135deg, var(--bg-brand) 0%, var(--status-success-hover, #5ed4ad) 100%); color: var(--text-onbrand);" :disabled="loading">
          <span>{{ loading ? '处理中...' : (hasAdmin ? '登录' : '创建并登录') }}</span>
        </button>
      </form>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getApiBase } from '../utils/api'

const router = useRouter()
const hasAdmin = ref(true)
const username = ref('')
const password = ref('')
const errorMsg = ref('')
const loading = ref(false)
const showPwd = ref(false)

// 服务器地址：App 版由用户自行填写（存 localStorage），网页版留空走同源
const isNativeApp = !!(window as any).Capacitor?.isNativePlatform?.()
const serverUrl = ref(localStorage.getItem('server_url') || '')
const connecting = ref(false)
const connected = ref(false)
const serverError = ref('')

const checkServer = async () => {
  connecting.value = true
  serverError.value = ''
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 10000)
  try {
    const res = await fetch('/api/auth/check', { signal: controller.signal })
    if (!res.ok) throw new Error('HTTP ' + res.status)
    const data = await res.json()
    hasAdmin.value = data.hasAdmin
    connected.value = true
  } catch (e: any) {
    connected.value = false
    const url = getApiBase() + '/api/auth/check'
    if (e?.name === 'AbortError') {
      serverError.value = `请求 ${url} 超时（10秒无响应），请检查地址是否正确、手机能否访问`
    } else {
      serverError.value = `请求 ${url} 失败：${e?.message || e}`
    }
  } finally {
    clearTimeout(timer)
    connecting.value = false
  }
}

// 边输入边保存（不检测），确保即使直接点登录地址也已持久化
const saveServerUrlSilent = () => {
  localStorage.setItem('server_url', serverUrl.value.trim())
}

const saveServerUrl = async () => {
  serverUrl.value = getApiBase()
  localStorage.setItem('server_url', serverUrl.value)
  if (isNativeApp && !serverUrl.value.trim()) {
    connected.value = false
    serverError.value = '请先填写你的服务器地址（App 版必填）'
    return
  }
  await checkServer()
}

onMounted(() => {
  if (isNativeApp && !serverUrl.value.trim()) {
    serverError.value = '请先填写你的服务器地址（App 版必填）'
    return
  }
  checkServer()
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
/* 登录卡片：柔和的入场 + 大圆角 */
.login-card {
  animation: login-in var(--t-enter) backwards;
  transition: box-shadow var(--transition-base);
}
@keyframes login-in {
  from { opacity: 0; transform: translateY(16px) scale(0.98); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

/* 服务器地址区块：与下方表单拉开层次 */
.login-server {
  padding: var(--spacer-12);
  border: 1px solid var(--border-neutral-l1);
  border-radius: var(--radius-12);
  background: var(--bg-overlay-l1);
}

/* 主按钮：按压回弹 */
.login-submit {
  transition: transform var(--t-press), box-shadow var(--transition-base), filter var(--transition-fast);
  box-shadow: 0 6px 20px -10px var(--primary-glow);
}
.login-submit:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 10px 26px -10px var(--primary-glow);
  filter: brightness(1.03);
}
.login-submit:active:not(:disabled) { transform: translateY(0) scale(0.985); }

@media (prefers-reduced-motion: reduce) {
  .login-card { animation: none; }
}
</style>
