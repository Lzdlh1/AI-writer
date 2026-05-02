<template>
  <div class="app-shell" :class="{ 'dark': isDarkMode }">
    <!-- 全局防背景点击遮罩 -->
    <div 
      class="sidebar-overlay" 
      v-if="isSidebarOpen" 
      @click="toggleSidebar"
    ></div>

    <!-- 左侧全局设置抽屉 -->
    <aside class="sidebar-global" :class="{ 'open': isSidebarOpen }">
      <div class="sidebar-header">
        <button class="back-btn-sm" v-if="currentMenu !== 'main'" @click="currentMenu = 'main'">← 返回</button>
        <h2 v-if="currentMenu === 'main'">系统设置</h2>
        <h2 v-else-if="currentMenu === 'api'">模型 API</h2>
        
        <h2 v-else-if="currentMenu === 'data'">数据管理</h2>
        <button class="close-btn" v-if="currentMenu === 'main'" @click="toggleSidebar">✖</button>
      </div>

      <div class="sidebar-content">
        <!-- 主菜单导航 -->
        <div v-if="currentMenu === 'main'" class="menu-list">
          <button class="menu-item" @click="currentMenu = 'api'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg></span>
            <span class="text">大模型 API 管理</span>
            <span class="arrow">></span>
          </button>
          <button class="menu-item" @click="currentMenu = 'appearance'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2.69l5.66 5.66a8 8 0 1 1-11.31 0z"/></svg></span>
            <span class="text">界面与外观</span>
            <span class="arrow">></span>
          </button>
          <button class="menu-item" @click="currentMenu = 'data'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/></svg></span>
            <span class="text">本地数据管理</span>
            <span class="arrow">></span>
          </button>

          <button class="menu-item" @click="currentMenu = 'recycle'; fetchRecycleBooks()">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg></span>
            <span class="text">回收站</span>
            <span class="arrow">></span>
          </button>
        </div>

        <!-- API 设置 -->
        <section v-else-if="currentMenu === 'api'" class="settings-section animate-slide-in">
          <h3>大模型 API 管理</h3>

          <div class="key-group" style="margin-bottom:15px; padding:10px; border-radius:6px; border:1px solid var(--primary-color); background: rgba(74, 144, 226, 0.05);">
            <label style="display:flex; align-items:center; cursor:pointer; color:var(--primary-color); margin-bottom:0; font-weight:bold;">
              <input type="checkbox" v-model="useGlobalProxy" style="margin:0 8px 0 0; width:16px; height:16px; accent-color: var(--primary-color);" />
              全局使用中转/聚合接口 (One-API等)
            </label>
            <p style="font-size:12px; color:var(--text-muted); margin-top:6px; margin-bottom:0; line-height:1.4;">勾选后，无论您在协作台切什么模型，所有请求均强制发往下方选中的目标供应商。</p>
            <div v-if="useGlobalProxy" style="margin-top:8px;">
              <label style="font-size:0.8rem; display:block; margin-bottom:4px;">目标供应商</label>
              <select v-model="globalProxyProviderId" style="width:100%; padding:0.6rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:6px;">
                <option value="" disabled>请选择...</option>
                <option v-for="p in providers" :key="p.id" :value="p.id">{{ p.label }}</option>
              </select>
            </div>
          </div>

          <div class="provider-list" style="display:flex; flex-direction:column; gap:10px; margin-bottom:16px;">
            <div v-for="provider in providers" :key="provider.id" class="provider-card" style="border:1px solid var(--border-color); border-radius:8px; padding:12px; background:var(--bg-color);">
              <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px;">
                <strong>{{ provider.label }}</strong>
                <span style="font-size:11px; color:var(--text-muted);">
                  {{ provider.builtIn ? '内建' : '自定义' }}
                  <span v-if="provider.apiKey" style="color:#2ecc71; margin-left:6px;">✓ Key 已设</span>
                  <span v-else style="color:#e74c3c; margin-left:6px;">未设置 Key</span>
                </span>
              </div>
              <div style="display:flex; gap:6px; flex-wrap:wrap;">
                <button class="outline-btn-sm" @click="openProviderModal(provider)" style="flex:1; min-width:60px; padding:5px 10px; border:1px solid var(--border-color); background:transparent; color:var(--text-color); border-radius:4px; cursor:pointer; font-size:12px;">编辑 Key / 模型</button>
                <button v-if="!provider.builtIn" class="outline-btn-sm" @click="removeProvider(provider.id)" style="padding:5px 10px; border:1px solid #e74c3c; background:transparent; color:#e74c3c; border-radius:4px; cursor:pointer; font-size:12px;">删除</button>
              </div>
            </div>
          </div>

          <div style="border-top:1px solid var(--border-color); padding-top:16px; margin-bottom:16px;">
            <h4 style="font-size:0.85rem; color:var(--text-muted); margin:0 0 10px 0;">添加自定义供应商</h4>
            <div style="display:flex; flex-direction:column; gap:8px;">
              <input v-model="customProviderDraft.label" placeholder="显示名称（如：我的中转）" style="width:100%; padding:0.6rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:6px; box-sizing:border-box;" />
              <input v-model="customProviderDraft.baseUrl" placeholder="API 地址（如：https://my-proxy.com/v1）" style="width:100%; padding:0.6rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:6px; box-sizing:border-box;" />
              <input v-model="customProviderDraft.apiKey" type="password" placeholder="API Key（可选，也可后续设置）" style="width:100%; padding:0.6rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:6px; box-sizing:border-box;" />
              <button class="outline-btn" @click="addNewCustomProvider" style="padding:0.5rem;">+ 添加</button>
            </div>
          </div>

          <button class="save-btn" @click="saveKeys">{{ isSavingKeys ? '已保存！' : '保存所有配置' }}</button>
        </section>

        <!-- Provider 编辑弹窗 -->
        <div v-if="showProviderModal" class="modal-overlay" @click.self="closeProviderModal">
          <div class="modal-content" style="max-width:450px;">
            <h3 style="margin-top:0;">编辑供应商：{{ editingProvider?.label }}</h3>
            
            <div class="key-group">
              <label>显示名称</label>
              <input v-model="editingProvider!.label" type="text" :disabled="editingProvider?.builtIn" />
            </div>
            <div class="key-group">
              <label>API 地址 (Base URL)</label>
              <input v-model="editingProvider!.baseUrl" type="text" placeholder="https://api.example.com/v1" />
              <p style="font-size:11px; color:var(--text-muted); margin:4px 0 0 0;">不要包含 /chat/completions 路径</p>
            </div>
            <div class="key-group">
              <label>API Key</label>
              <div style="display:flex; gap:8px;">
                <input v-model="editingProvider!.apiKey" type="password" placeholder="sk-..." style="flex:1;" />
                <button v-if="editingProvider!.apiKey" @click="editingProvider!.apiKey = ''" style="padding:0 10px; border:none; border-radius:4px; background:#e74c3c; color:white; font-size:12px; cursor:pointer;">清除</button>
              </div>
            </div>

            <div class="key-group">
              <label>可用模型列表</label>
              <div v-for="(m, idx) in editingProvider?.models" :key="idx" style="display:flex; align-items:center; gap:6px; margin-bottom:4px;">
                <span style="flex:1; font-size:13px;">{{ m.name }} (<code style="background:var(--hover-bg); padding:1px 4px; border-radius:3px; font-size:12px;">{{ m.value }}</code>)</span>
                <button @click="removeModelFromEditingProvider(idx)" style="background:none; border:none; color:#e74c3c; cursor:pointer; font-size:14px; padding:2px;">✕</button>
              </div>
              <div style="display:flex; gap:6px; margin-top:6px;">
                <input v-model="newModelDraft.name" placeholder="模型名（如 GPT-4o）" style="flex:2; padding:0.4rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:4px; font-size:12px;" />
                <input v-model="newModelDraft.value" placeholder="模型ID（如 gpt-4o）" style="flex:2; padding:0.4rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:4px; font-size:12px;" />
                <button @click="addModelToEditingProvider" style="padding:0.4rem 0.8rem; border:1px solid var(--primary-color); background:var(--primary-color); color:white; border-radius:4px; cursor:pointer; font-size:12px;">添加</button>
              </div>
            </div>

            <div style="display:flex; gap:8px; margin-top:16px;">
              <button class="save-btn" @click="saveProviderEdit" style="flex:1;">保存</button>
              <button class="outline-btn" @click="closeProviderModal" style="flex:1;">取消</button>
            </div>
          </div>
        </div>

        <!-- 参数设置 -->
        <section v-else-if="currentMenu === 'params'" class="settings-section animate-slide-in">
          <h3>推理参数与内容微调</h3>
          
          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>输出温度 (Temperature)</span> <span style="color:var(--primary-color);">{{ aiParams.temperature }}</span></label>
            <input type="range" v-model.number="aiParams.temperature" min="0.1" max="2.0" step="0.1" />
            <small style="display:block; margin-top:3px; color:var(--text-muted); font-size:12px; line-height:1.4;">值越高(如>1.0)，输出越发散、创造性越强；值越低越稳定死板。</small>
          </div>

          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>词汇范围 (Top P)</span> <span style="color:var(--primary-color);">{{ aiParams.top_p }}</span></label>
            <input type="range" v-model.number="aiParams.top_p" min="0" max="1" step="0.05" />
            <small style="display:block; margin-top:3px; color:var(--text-muted); font-size:12px; line-height:1.4;">控制词汇多样性，0.8代表只采用累积概率前80%的词集。</small>
          </div>
          
          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>话题新颖度 (Presence Penalty)</span> <span style="color:var(--primary-color);">{{ aiParams.presence_penalty }}</span></label>
            <input type="range" v-model.number="aiParams.presence_penalty" min="-2" max="2" step="0.1" />
            <small style="display:block; margin-top:3px; color:var(--text-muted); font-size:12px; line-height:1.4;">正值倾向于引入新话题，惩罚已有词汇。</small>
          </div>

          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>频率惩罚 (Frequency Penalty)</span> <span style="color:var(--primary-color);">{{ aiParams.frequency_penalty }}</span></label>
            <input type="range" v-model.number="aiParams.frequency_penalty" min="-2" max="2" step="0.1" />
            <small style="display:block; margin-top:3px; color:var(--text-muted); font-size:12px; line-height:1.4;">正值惩罚重复使用的词句，限制复读机现象。</small>
          </div>
          
          <div class="key-group">
            <label>系统提示词 (System Prompt)</label>
            <textarea v-model="aiParams.system_prompt" rows="5" placeholder="设置大模型的系统级人设，比如：你是一位优秀的小说家..." style="width:100%; border:1px solid var(--border-color); border-radius:6px; padding:10px; background:var(--surface-bg); color:var(--text-primary); font-family:inherit; resize:vertical;"></textarea>
          </div>
          
          <button class="save-btn" @click="saveParams">{{ isSavingParams ? '已保存！' : '确认保存参数' }}</button>
        </section>

        
        <!-- 回收站 -->
        <section v-else-if="currentMenu === 'recycle'" class="settings-section animate-slide-in">
          <h3>回收站</h3>
          <div v-if="recycleBooks.length === 0" style="color: var(--text-muted); font-size: 0.9rem;">回收站为空。</div>
          <div v-else style="display:flex; flex-direction:column; gap:10px;">
            <div v-for="book in recycleBooks" :key="book.id" style="border: 1px solid var(--border-color); padding: 10px; border-radius: 8px; display: flex; justify-content: space-between; align-items: center; background: var(--bg-color);">
              <span style="font-weight: 500; font-size: 0.95rem; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 150px;">{{ book.title }}</span>
              <div style="display:flex; gap: 6px;">
                <button class="outline-btn" style="padding: 4px 8px; font-size: 12px; width: auto;" @click="restoreBook(book.id)">恢复</button>
                <button class="outline-btn" style="padding: 4px 8px; font-size: 12px; width: auto; color: #e74c3c; border-color: #e74c3c;" @click="hardDeleteBook(book.id)">彻底删除</button>
              </div>
            </div>
          </div>
        </section>

        
        <!-- 外观设置 -->
        <section v-else-if="currentMenu === 'appearance'" class="settings-section animate-slide-in">
          <h3>界面与外观</h3>
          
          <div class="key-group">
            <label>聊天界面的内容字体</label>
            <select v-model="uiParams.fontFamily" style="width:100%; padding: 0.6rem; border: 1px solid var(--border-color); background: var(--bg-color); color: var(--text-color); border-radius: 6px;" @change="saveUIParams">
              <option value="system-ui, -apple-system, sans-serif">系统默认 (无衬线)</option>
              <option value="Georgia, serif">传统阅读 (衬线字体)</option>
              <option value="'Courier New', monospace">打字机 (等宽字体)</option>
            </select>
          </div>

          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>聊天内容字号</span> <span style="color:var(--primary-color);">{{ uiParams.fontSize }}px</span></label>
            <input type="range" v-model.number="uiParams.fontSize" min="12" max="24" step="1" @change="saveUIParams" />
          </div>
          
          <div class="key-group">
            <label style="display:flex; justify-content:space-between;"><span>聊天框最大宽度</span> <span style="color:var(--primary-color);">{{ uiParams.maxWidth }}px</span></label>
            <input type="range" v-model.number="uiParams.maxWidth" min="600" max="1200" step="50" @change="saveUIParams" />
          </div>
        </section>

        <!-- 其他操作 -->
        <section v-else-if="currentMenu === 'data'" class="settings-section animate-slide-in">
          <h3>数据管理</h3>
          <button class="outline-btn" @click="exportData" :disabled="isExporting">
            {{ isExporting ? '导出中...' : '⬇️ 导出全部数据 (.zip)' }}
          </button>
          <div style="position: relative; margin-top: 0.5rem;">
            <input type="file" ref="fileInput" accept=".zip" style="display: none" @change="importData" />
            <button class="outline-btn" @click="triggerFileInput" :disabled="isImporting">
              {{ isImporting ? '导入中...' : '⬆️ 导入数据' }}
            </button>
          </div>
          <p style="font-size: 12px; color: var(--text-muted); margin-top: 10px;">注意：导入数据会覆盖当前系统中的所有小说和设定，请谨慎操作。</p>
        </section>
      </div>
    </aside>

    <!-- 动态路由视图 -->
    <main class="app-main">
      <router-view @toggle-sidebar="toggleSidebar"></router-view>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { isDarkMode } from './composables/theme'
import { saveAs } from 'file-saver'
import JSZip from 'jszip'

const isSidebarOpen = ref(false)
const currentMenu = ref('main')

interface Provider {
  id: string
  label: string
  baseUrl: string
  apiKey: string
  models: { name: string; value: string }[]
  builtIn: boolean
}

const BUILTIN_PROVIDER_DEFS: Provider[] = [
  { id: 'deepseek', label: 'DeepSeek', baseUrl: 'https://api.deepseek.com/v1', apiKey: '', models: [{ name: 'V3', value: 'deepseek-chat' }, { name: 'R1 思考', value: 'deepseek-reasoner' }], builtIn: true },
  { id: 'qwen', label: '通义千问 (DashScope)', baseUrl: 'https://dashscope.aliyuncs.com/compatible-mode/v1', apiKey: '', models: [{ name: 'Max', value: 'qwen-max-latest' }, { name: 'Plus', value: 'qwen-plus-latest' }, { name: 'Long', value: 'qwen-long' }, { name: 'Turbo', value: 'qwen-turbo-latest' }], builtIn: true },
  { id: 'openai', label: 'OpenAI (GPT)', baseUrl: 'https://api.openai.com/v1', apiKey: '', models: [{ name: '4o', value: 'gpt-4o' }, { name: '4o mini', value: 'gpt-4o-mini' }, { name: 'o3-mini', value: 'o3-mini' }], builtIn: true },
  { id: 'anthropic', label: 'Anthropic (Claude)', baseUrl: 'https://api.anthropic.com', apiKey: '', models: [{ name: '3.7 Sonnet', value: 'claude-3-7-sonnet-latest' }, { name: '3.5 Haiku', value: 'claude-3-5-haiku-latest' }], builtIn: true },
]

const providers = ref<Provider[]>([])
const useGlobalProxy = ref(false)
const globalProxyProviderId = ref('')

const editingProvider = ref<Provider | null>(null)
const showProviderModal = ref(false)
const editingNewCustomProvider = ref(false)

const customProviderDraft = ref({ id: '', label: '', baseUrl: '', apiKey: '' })
const newModelDraft = ref({ name: '', value: '' })
const addingModelForProvider = ref('')


const uiParams = ref({
  fontFamily: 'system-ui, -apple-system, sans-serif',
  fontSize: 15,
  maxWidth: 820
})

const saveUIParams = () => {
  localStorage.setItem('ui_params', JSON.stringify(uiParams.value))
  applyUIParams()
}

const applyUIParams = () => {
  document.documentElement.style.setProperty('--chat-font-family', uiParams.value.fontFamily)
  document.documentElement.style.setProperty('--chat-font-size', uiParams.value.fontSize + 'px')
  document.documentElement.style.setProperty('--chat-max-width', uiParams.value.maxWidth + 'px')
}

const aiParams = ref({
  temperature: 0.8,
  top_p: 1.0,
  presence_penalty: 0.0,
  frequency_penalty: 0.0,
  system_prompt: '你是一位专业级的小说全能助手。我会向你提供剧情走向，请你参考左侧的设定词条(如果提供)进行回答。输出内容要连贯自然、不要带无关的闲聊。'
})

const isSavingKeys = ref(false)
const isSavingParams = ref(false)
const isExporting = ref(false)
const isImporting = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const recycleBooks = ref<any[]>([])

const fetchRecycleBooks = async () => {
  try {
    const res = await fetch('/api/books/recycle')
    const data = await res.json()
    recycleBooks.value = data.data || []
  } catch(e) {
    console.error('获取回收站失败', e)
  }
}

const restoreBook = async (id: number) => {
  try {
    const res = await fetch(`/api/books/${id}/restore`, { method: 'POST' })
    if(res.ok) {
      await fetchRecycleBooks()
      alert('恢复成功, 请刷新页面查看最新列表')
    }
  } catch(e) {
    alert('恢复失败')
  }
}

const hardDeleteBook = async (id: number) => {
  if(!confirm('确定要彻底删除这本小说吗？不可恢复！')) return
  try {
    const res = await fetch(`/api/books/${id}/hard`, { method: 'DELETE' })
    if(res.ok) {
      await fetchRecycleBooks()
    } else {
      alert('删除失败')
    }
  } catch(e) {
    alert('请求失败')
  }
}


const triggerFileInput = () => {
  fileInput.value?.click()
}

const exportData = async () => {
  if (isExporting.value) return
  isExporting.value = true
  try {
    const res = await fetch('/api/export')
    if (!res.ok) throw new Error('导出失败')
    
    const data = await res.json()
    const zip = new JSZip()
    
    // 将整个 JSON 存入 zip
    zip.file('ai_writer_backup.json', JSON.stringify(data, null, 2))
    
    const content = await zip.generateAsync({ type: 'blob' })
    const dateStr = new Date().toISOString().slice(0, 10).replace(/-/g, '')
    saveAs(content, `ai_writer_backup_${dateStr}.zip`)
    
    alert('导出成功！')
  } catch (err: any) {
    alert('导出报错：' + err.message)
  } finally {
    isExporting.value = false
  }
}

const importData = async (e: Event) => {
  const target = e.target as HTMLInputElement
  if (!target.files || target.files.length === 0) return
  
  const file = target.files[0]
  if (!confirm('警告：导入数据将清空并覆盖系统中现有的所有书籍和设定。是否继续？')) {
    target.value = ''
    return
  }

  isImporting.value = true
  try {
    const zip = await JSZip.loadAsync(file)
    const jsonFile = zip.file('ai_writer_backup.json')
    if (!jsonFile) {
      throw new Error('无效的备份文件（未找到 ai_writer_backup.json）')
    }
    
    const jsonContent = await jsonFile.async('string')
    const importData = JSON.parse(jsonContent)
    
    const res = await fetch('/api/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(importData)
    })
    
    if (!res.ok) {
      const errData = await res.json()
      throw new Error(errData.error || '导入失败')
    }
    
    alert('导入成功，即将刷新页面！')
    window.location.reload()
  } catch (err: any) {
    alert('导入报错：' + err.message)
  } finally {
    isImporting.value = false
    target.value = ''
  }
}

const toggleSidebar = () => {
  isSidebarOpen.value = !isSidebarOpen.value
  if (!isSidebarOpen.value) {
    setTimeout(() => {
      currentMenu.value = 'main'
    }, 300)
  }
}

const getProvidersData = () => {
  return {
    useGlobalProxy: useGlobalProxy.value,
    globalProxyProviderId: globalProxyProviderId.value,
    providers: providers.value.map(p => ({
      id: p.id,
      label: p.label,
      baseUrl: p.baseUrl,
      apiKey: p.apiKey,
      models: p.models,
      builtIn: p.builtIn
    }))
  }
}

const saveKeys = () => {
  localStorage.setItem('ai_keys', JSON.stringify(getProvidersData()))
  isSavingKeys.value = true
  setTimeout(() => isSavingKeys.value = false, 1500)
}

const openProviderModal = (provider: Provider) => {
  editingProvider.value = { ...provider }
  editingNewCustomProvider.value = !provider.builtIn
  showProviderModal.value = true
}

const closeProviderModal = () => {
  showProviderModal.value = false
  editingProvider.value = null
  editingNewCustomProvider.value = false
  addingModelForProvider.value = ''
  newModelDraft.value = { name: '', value: '' }
}

const saveProviderEdit = () => {
  if (!editingProvider.value) return
  const idx = providers.value.findIndex(p => p.id === editingProvider.value!.id)
  if (idx !== -1) {
    providers.value[idx] = { ...editingProvider.value }
  }
  saveKeys()
  closeProviderModal()
}

const addNewCustomProvider = () => {
  if (!customProviderDraft.value.label.trim() || !customProviderDraft.value.baseUrl.trim()) {
    alert('请填写显示名称和API地址')
    return
  }
  const id = 'custom_' + Date.now()
  providers.value.push({
    id,
    label: customProviderDraft.value.label.trim(),
    baseUrl: customProviderDraft.value.baseUrl.trim().replace(/\/chat\/completions\/?$/, '').replace(/\/+$/, ''),
    apiKey: customProviderDraft.value.apiKey,
    models: [{ name: '默认模型', value: 'default-model' }],
    builtIn: false
  })
  customProviderDraft.value = { id: '', label: '', baseUrl: '', apiKey: '' }
  saveKeys()
}

const removeProvider = (id: string) => {
  const p = providers.value.find(p => p.id === id)
  if (p?.builtIn) return
  if (!confirm(`确定要删除供应商"${p?.label}"吗？`)) return
  providers.value = providers.value.filter(p => p.id !== id)
  if (globalProxyProviderId.value === id) {
    globalProxyProviderId.value = ''
  }
  saveKeys()
}

const addModelToEditingProvider = () => {
  if (!newModelDraft.value.name.trim() || !newModelDraft.value.value.trim()) return
  if (!editingProvider.value) return
  editingProvider.value.models.push({
    name: newModelDraft.value.name.trim(),
    value: newModelDraft.value.value.trim()
  })
  newModelDraft.value = { name: '', value: '' }
}

const removeModelFromEditingProvider = (idx: number) => {
  if (!editingProvider.value) return
  editingProvider.value.models.splice(idx, 1)
}

const saveParams = () => {
  localStorage.setItem('ai_params', JSON.stringify(aiParams.value))
  isSavingParams.value = true
  setTimeout(() => isSavingParams.value = false, 1500)
}

const migrateOldKeysFormat = (old: any): Provider[] => {
  const result: Provider[] = BUILTIN_PROVIDER_DEFS.map(p => ({ ...p }))
  const builtinMap = new Map(result.map(p => [p.id, p]))
  if (old.deepseek) builtinMap.get('deepseek')!.apiKey = old.deepseek
  if (old.qwen) builtinMap.get('qwen')!.apiKey = old.qwen
  if (old.openai) builtinMap.get('openai')!.apiKey = old.openai
  if (old.anthropic) builtinMap.get('anthropic')!.apiKey = old.anthropic
  if (old.customModels) {
    for (const [providerId, models] of Object.entries(old.customModels)) {
      const p = builtinMap.get(providerId)
      if (p && Array.isArray(models) && models.length > 0) {
        p.models = models as any
      }
    }
  }
  if (old.customUrl || old.customKey) {
    result.push({
      id: 'custom',
      label: '自定义中转',
      baseUrl: old.customUrl || '',
      apiKey: old.customKey || '',
      models: [],
      builtIn: false
    })
  }
  return result
}

onMounted(() => {
  const savedKeys = localStorage.getItem('ai_keys')
  if (savedKeys) {
    try {
      const parsed = JSON.parse(savedKeys)
      if (parsed.providers && Array.isArray(parsed.providers)) {
        providers.value = parsed.providers
        useGlobalProxy.value = !!parsed.useGlobalProxy
        globalProxyProviderId.value = parsed.globalProxyProviderId || ''
      } else {
        providers.value = migrateOldKeysFormat(parsed)
        useGlobalProxy.value = !!parsed.useGlobalProxy
        globalProxyProviderId.value = ''
        localStorage.setItem('ai_keys', JSON.stringify(getProvidersData()))
      }
    } catch(e) {}
  }
  if (providers.value.length === 0) {
    providers.value = BUILTIN_PROVIDER_DEFS.map(p => ({ ...p, apiKey: '' }))
  }
  
  const savedUI = localStorage.getItem('ui_params')
  if (savedUI) {
    try {
      uiParams.value = { ...uiParams.value, ...JSON.parse(savedUI) }
    } catch(e) {}
  }
  applyUIParams()
  
  const savedParams = localStorage.getItem('ai_params')
  if (savedParams) {
    try {
      aiParams.value = { ...aiParams.value, ...JSON.parse(savedParams) }
    } catch(e) {}
  }
})
</script>

<style>
/* 全局 CSS 变量系统 */
:root {
  --bg-color: #f0f2f5;
  --primary-color: #4A90E2;
  --primary-hover: #357ABD;
  --surface-bg: #ffffff;
  --text-color: #2c3e50;
  --text-muted: #7f8c8d;
  --border-color: #e1e8ed;
  --hover-bg: #f8f9fa;
  --workspace-bg: #fdfdfd;
}

.dark {
  --bg-color: #121212;
  --surface-bg: #1e1e1e;
  --text-color: #e0e0e0;
  --text-muted: #9e9e9e;
  --border-color: #333333;
  --hover-bg: #2a2a2a;
  --workspace-bg: #121212;
}

body, html {
  margin: 0;
  padding: 0;
  height: 100%;
  font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
  transition: background-color 0.3s;
}

#app {
  height: 100%;
  background-color: var(--bg-color);
}
</style>

<style scoped>
.app-shell {
  height: 100%;
  width: 100%;
  position: relative;
  overflow: hidden;
  color: var(--text-color);
}

.app-main {
  height: 100%;
  transition: all 0.3s;
}

/* 全局面包层 */
.sidebar-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.5);
  backdrop-filter: blur(2px);
  z-index: 99;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

/* 设置侧边栏 */
.sidebar-global {
  position: fixed;
  top: 0; left: 0;
  width: 300px;
  height: 100%;
  background: var(--surface-bg);
  box-shadow: 4px 0 20px rgba(0,0,0,0.1);
  z-index: 100;
  transform: translateX(-100%);
  transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  display: flex;
  flex-direction: column;
}
.sidebar-global.open {
  transform: translateX(0);
}

.sidebar-header {
  padding: 1.5rem;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.sidebar-header h2 { margin: 0; font-size: 1.2rem; }
.close-btn { background: none; border: none; font-size: 1.2rem; cursor: pointer; color: var(--text-muted); }
.close-btn:hover { color: var(--text-color); }
.back-btn-sm {
  background: none; border: none; color: var(--text-muted); cursor: pointer;
  font-size: 0.9rem; padding: 0; margin-right: 10px; display: flex; align-items: center;
}
.back-btn-sm:hover { color: #4A90E2; }

.menu-list {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.menu-item {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 1rem;
  background: transparent;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  color: var(--text-color);
  text-align: left;
}
.menu-item:hover {
  background: var(--hover-bg);
  border-color: #4A90E2;
  transform: translateX(4px);
}
.menu-item .icon { font-size: 1.2rem; margin-right: 12px; }
.menu-item .text { flex: 1; font-size: 1rem; }
.menu-item .arrow { color: var(--text-muted); font-size: 1.2rem; }

.animate-slide-in {
  animation: slideInRight 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

@keyframes slideInRight {
  from { opacity: 0; transform: translateX(20px); }
  to { opacity: 1; transform: translateX(0); }
}

.sidebar-content {
  padding: 1.5rem;
  overflow-y: auto;
  flex: 1;
}

.settings-section {
  margin-bottom: 2rem;
}
.settings-section h3 {
  font-size: 0.9rem;
  text-transform: uppercase;
  color: var(--text-muted);
  letter-spacing: 1px;
  margin-bottom: 1rem;
}

.theme-switch-wrapper {
  display: flex;
  align-items: center;
  gap: 10px;
  justify-content: center;
  padding: 1rem;
  background: var(--hover-bg);
  border-radius: 8px;
  border: 1px solid var(--border-color);
}

.theme-switch {
  position: relative;
  display: inline-block;
  width: 50px;
  height: 26px;
}

.theme-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #ccc;
  transition: .4s;
}

.slider:before {
  position: absolute;
  content: "";
  height: 20px;
  width: 20px;
  left: 3px;
  bottom: 3px;
  background-color: white;
  transition: .4s;
}

input:checked + .slider {
  background-color: #2196F3;
}

input:checked + .slider:before {
  transform: translateX(24px);
}

.slider.round {
  border-radius: 26px;
}

.slider.round:before {
  border-radius: 50%;
}

.key-group {
  margin-bottom: 1rem;
}
.key-group label {
  display: block;
  font-size: 0.85rem;
  margin-bottom: 0.4rem;
  color: var(--text-color);
}
.key-group input {
  width: 100%;
  padding: 0.6rem;
  border: 1px solid var(--border-color);
  background: var(--bg-color);
  color: var(--text-color);
  border-radius: 6px;
  box-sizing: border-box;
}
.key-group input:focus { outline: none; border-color: #4A90E2; }

.save-btn {
  width: 100%;
  background: linear-gradient(135deg, #4A90E2, #357ABD);
  color: white;
  border: none;
  padding: 0.8rem;
  border-radius: 6px;
  font-weight: 500;
  cursor: pointer;
  margin-top: 0.5rem;
  transition: transform 0.1s;
}
.save-btn:hover { transform: scale(0.98); }

.outline-btn {
  width: 100%;
  background: transparent;
  border: 1px solid var(--border-color);
  color: var(--text-color);
  padding: 0.8rem;
  border-radius: 6px;
  cursor: pointer;
  font-size: 0.9rem;
}
.outline-btn:hover { background: var(--hover-bg); }
.mt-2 { margin-top: 0.5rem; }

.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.5);
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;
  animation: fadeIn 0.2s ease;
}
.modal-content {
  background: var(--surface-bg);
  padding: 1.5rem;
  border-radius: 12px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,0.3);
}
.modal-content h3 { margin-top: 0; }

.outline-btn-sm:hover { background: var(--hover-bg); }
</style>
