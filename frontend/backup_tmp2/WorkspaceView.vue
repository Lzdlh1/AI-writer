<template>
  <div class="workspace-container">
    <!-- Global Toast -->
    <div v-if="toastMessage" class="global-toast">{{ toastMessage }}</div>
    <!-- 顶部操作栏 -->
    <header class="workspace-top">
      <div class="top-left">
        <button class="back-btn" @click="goHome">
          <i>←</i> 返回书架
        </button>
        <h2 class="book-title">《{{ bookTitle }}》</h2>
      </div>
      <div class="top-center">
        <!-- AI大模型选择器 -->
        <div class="model-selector">
          <label>当前大模型：</label>
          <input 
            class="model-input"
            type="text" 
            v-model="currentModel" 
            list="model-list" 
            placeholder="选择或输入模型名称..." 
          />
                      <datalist id="model-list">
              <option value="deepseek-reasoner">DeepSeek Reasoner (R1思考模型)</option>
              <option value="deepseek-chat">DeepSeek Chat (V3最新)</option>
              <option value="qwen-max-latest">通义千问 Max (最新版)</option>
              <option value="qwen-plus-latest">通义千问 Plus (最新版)</option>
              <option value="gpt-4o">GPT-4o (最新版)</option>
              <option value="gpt-4o-mini">GPT-4o mini (快速)</option>
              <option value="claude-3-7-sonnet-latest">Claude 3.7 Sonnet (最新)</option>
              <option value="claude-3-5-sonnet-latest">Claude 3.5 Sonnet (最新)</option>
              <option value="claude-3-opus-latest">Claude 3 Opus (最新)</option>
              <option value="moonshot-v1-auto">Kimi (自动)</option>
              <option value="glm-4-plus">智谱 GLM-4 Plus</option>
            </datalist>
        </div>
      </div>
    </header>

    <div class="workspace-body">
      <!-- 左/中侧：聊天/写作主体区域 -->
      <main class="chat-area">
        <div class="chat-history" ref="chatScrollRef">
          <div 
            class="message" 
            v-for="(msg, index) in chatMessages" 
            :key="index"
            :class="msg.role"
          >
            <div class="avatar">{{ msg.role === 'user' ? 'U' : (msg.role === 'system' ? '' : '') }}</div>
            <div class="content" :class="{ 'ai-content': msg.role === 'ai' }" v-html="formatMessage(msg.content)"></div>
            
            <div class="message-actions" v-if="msg.role === 'ai'">
              <button class="action-btn extract" @click="extractToChapter(msg.content)"><i class="icon">✨</i> 入库为正文</button>
              <button class="action-btn retry" @click="retryMessage(index)"><i class="icon">🔄</i> 重写</button>
            </div>
          </div>
          
          <!-- 加载动画 -->
          <div class="message ai" v-if="isTyping">
            <div class="avatar">?</div>
            <div class="content ai-content">
              <span class="typing-indicator">正在构思剧情...</span>
            </div>
          </div>
        </div>

        <div class="chat-input-wrapper">
          <textarea 
            v-model="inputForm"
            placeholder="指引接下来的剧情走向，如输入 '让主角在这里发现秘密'，AI会自动结合世界书撰写..." 
            rows="3"
            @keydown.enter.prevent="sendMessage"
          ></textarea>
          <div class="input-actions">
            <button class="send-btn" @click="sendMessage">发送</button>
          </div>
        </div>
      </main>

      <!-- 右侧二层：对应内容的伸缩面板 -->
      <aside 
        class="sidebar-tier2" 
        :class="{ 'open': rightSidebarOpen }" 
      >
        <div class="tier2-header">
          <h3>{{ getTier2Title() }}</h3>
          <button class="close-btn" @click="rightSidebarOpen = false">×</button>
        </div>
        <div class="right-content">
          <!-- 章节列表视图 -->
          <div v-if="rightSidebarTab === 'chapters'" class="tab-panel">
            <div class="chapter-list" v-if="chapters.length > 0">
              <div 
                class="chapter-item" 
                v-for="(chap, idx) in chapters" 
                :key="chap.id"
                :class="{ active: currentChapterId === chap.id }"
                @click="currentChapterId = chap.id"
                style="display: flex; justify-content: space-between; align-items: center;"
              >
                <span>第{{ idx + 1 }}章：{{ chap.title }}</span>
                <button class="icon-btn sm" @click.stop="openChapterModal(chap)" style="background:none;border:none;cursor:pointer;font-size:16px;" title="编辑正文">✏️</button>
              </div>
            </div>
            <div v-else class="empty-text">暂无章节</div>
            <button class="add-item-btn" @click="addChapter">+ 新增空章节</button>
          </div>

          <!-- 全局与章节快照视图 -->
          <div v-else-if="rightSidebarTab === 'summary'" class="tab-panel">
            <div class="summary-section">
              <h4> 全局梗概</h4>
              <textarea v-model="globalSummary" rows="6" class="edit-input" placeholder="这是整本书的核心骨架与长线记忆..."></textarea>
              <button class="save-btn" @click="saveGlobalSummary"> 保存全局设定</button>
            </div>
            
            <div class="summary-section" style="margin-top: 20px;" v-if="currentChapterId">
              <h4> 当前章节快照 (短线记忆)</h4>
              <div v-if="isSummarizing" class="typing-indicator" style="margin-bottom:10px;">AI 正在生成本章节小结...</div>
              <textarea v-model="activeChapterSnapshot" rows="5" class="edit-input" placeholder="本章正在发生的短线剧情快照..."></textarea>
              <button class="save-btn" @click="saveChapterSnapshot"> 保存快照</button>
              <button class="add-item-btn" style="margin-top:8px" @click="autoGenerateSnapshot"> AI 一键总结当前面板</button>
            </div>
          </div>

          <!-- 世界书视图 -->
          <div v-else-if="rightSidebarTab === 'lorebook'" class="tab-panel">
            <div 
              class="lorebook-item" 
              v-for="lore in lorebookList" 
              :key="lore.id"
              :class="{ 'inactive-card': !lore.is_active }"
              @click="openEntryModal(lore)"
            >
              <div class="lore-header">
                <span>{{ lore.category === 'logic' ? '' : (lore.category === 'style' ? '' : '') }} {{ lore.keyword }}</span>
                <span class="badge" :class="lore.load_type">{{ lore.load_type === 'always' ? '常驻' : '触发' }}</span>
              </div>
              <div class="lore-desc">{{ lore.content }}</div>
              <div class="lore-footer">
                <span class="lore-keys">PRI: {{ lore.priority }}</span>
                <span v-if="!lore.is_active" class="inactive-badge">已停用 </span>
              </div>
            </div>
            <div v-if="lorebookList.length === 0" class="empty-text">暂无世界设定</div>
            <button class="add-item-btn" @click="openEntryModal({ category: 'lore' })">+ 添加新设定</button>
          </div>
          
          <!-- 角色设定视图 -->
          <div v-else-if="rightSidebarTab === 'chars'" class="tab-panel">
            <div 
              class="character-card" 
              v-for="char in characterList" 
              :key="char.id"
              :class="{ 'inactive-card': !char.is_active }"
              @click="openEntryModal(char)"
            >
              <div class="char-avatar">{{ char.image ? '' : (char.is_active ? '' : '') }}</div>
              <div class="char-info">
                <div class="char-header">
                   <h4>{{ char.keyword }}</h4>
                   <span class="badge" :class="char.load_type">{{ char.load_type === 'always' ? '常驻' : '触发' }}</span>
                </div>
                <p>{{ char.content }}</p>
                <div class="char-footer">
                  <span class="lore-keys">PRI: {{ char.priority }}</span>
                </div>
              </div>
            </div>
            <div v-if="characterList.length === 0" class="empty-text">暂无角色</div>
            <button class="add-item-btn" @click="openEntryModal({ category: 'character' })">+ 新人物卡</button>
          </div>
          
          <!-- AI Persona Tab -->
          <div v-else-if="rightSidebarTab === 'persona'" class="tab-panel" style="padding-bottom: 300px;">
            <div class="summary-section">
              <h4> 底层人格 (全局)</h4>
              <p style="font-size: 0.8rem; color: #888; margin-bottom: 8px;">系统提示词基底，影响大模型基础文风：</p>
              <textarea v-model="basePersona" rows="6" class="edit-input" placeholder="..."></textarea>
              <button class="save-btn" @click="saveBasePersona">保存基础人设</button>
            </div>

            <div class="summary-section" style="margin-top: 20px;">
              <h4> 本书附加约束 (局部)</h4>
              <p style="font-size: 0.8rem; color: #888; margin-bottom: 8px;">本篇小说的特定要求：</p>
              <textarea v-model="bookPersona" rows="6" class="edit-input" placeholder="..."></textarea>
              <button class="save-btn" @click="saveBookPersona">保存规则</button>
            </div>
            
            <div class="summary-section" style="margin-top: 20px;">
              <h4> 常用禁止指令</h4>
              <div style="display: flex; flex-direction: column; gap: 8px; margin-top: 10px;">
                <button class="add-item-btn" @click="addConstraint('【附加约束：绝对禁止输出带有括号的神态描写，不要扮演。】')" style="text-align: left; opacity: 0.8">+ 禁用扮演与括号</button>
                <button class="add-item-btn" @click="addConstraint('【附加约束：必须要非常详细扩写，加入环境铺垫和各角色的微表情细节，回复必须长。】')" style="text-align: left; opacity: 0.8">+ 扩写增加字数</button>
              </div>
            </div>
          </div>
        </div>
      </aside>

      <!-- 右侧一层：固定停靠的功能栏 -->
      <nav class="sidebar-tier1">
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'chapters' }"
          @click="toggleRightTab('chapters')"
          title="章节大纲"
        >
          <span class="icon"></span><span class="label">大纲</span>
        </button>
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'summary' }"
          @click="toggleRightTab('summary')"
          title="记忆快照"
        >
          <span class="icon"></span><span class="label">快照</span>
        </button>
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'lorebook' }"
          @click="toggleRightTab('lorebook')"
          title="世界书"
        >
          <span class="icon"></span><span class="label">设定</span>
        </button>
        <button 
          class="tier1-btn" 
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'chars' }"
          @click="toggleRightTab('chars')"
          title="角色面板"
        >
          <span class="icon"></span><span class="label">角色</span>
        </button>
      </nav>
    </div>

    <!-- 章节编辑模态框 -->
    <div class="modal-overlay" v-if="showChapterModal" @click.self="closeChapterModal">
      <div class="modal-content entry-modal" style="max-width: 800px; height: 80vh; display: flex; flex-direction: column;">
        <h2>编辑章节内容</h2>
        <div class="form-group">
          <label>章节标题</label>
          <input type="text" v-model="editingChapter.title" />
        </div>
        <div class="form-group" style="flex: 1; display: flex; flex-direction: column;">
          <label>章节正文</label>
          <textarea v-model="editingChapter.content" style="flex: 1; resize: none; margin-bottom: 10px;" placeholder="在这里编辑小说正文..."></textarea>
        </div>
        <div class="modal-actions" style="margin-top: 15px;">
          <div class="spacer"></div>
          <button class="cancel-btn" @click="closeChapterModal">取消</button>
          <button class="primary-btn sm-btn" @click="saveEditedChapter">保存章节</button>
        </div>
      </div>
    </div>

            <!-- 世界书 / 角色 入库编辑模态框 -->
    <div class="modal-overlay" v-if="showEntryModal" @click.self="closeEntryModal">
      <div class="modal-content entry-modal" style="max-width: 650px;">
        <h2>{{ editingEntry.id ? '编辑设定' : '新增设定' }}</h2>
        
        <div class="form-row">
          <div class="form-group flex-1">
            <label>设定名称 <span class="required">*</span></label>
            <input type="text" v-model="editingEntry.keyword" placeholder="作为显示的名称、主触发词..." />
          </div>
          <div class="form-group flex-1">
            <label>设定类别</label>
            <select v-model="editingEntry.category">
              <option value="lore">世界设定 (Lore)</option>
              <option value="character">角色图鉴 (Character)</option>
              <option value="logic">底层逻辑 (Logic)</option>
              <option value="style">文笔要求 (Style)</option>
            </select>
          </div>
        </div>

        <div class="form-row">
          <div class="form-group flex-1">
             <label>状态 与 优先级</label>
             <div style="display:flex; gap:15px; align-items:center;">
               <label class="checkbox-label" title="关闭后AI将无法看到此词条" style="display:flex; align-items:center; cursor:pointer;">
                 <input type="checkbox" v-model="editingEntry.is_active" style="margin:0 5px 0 0;" />
                 <span style="font-weight:normal; font-size:14px;">启用</span>
               </label>
               <div style="display:flex; align-items:center; gap:5px;">
                 <span style="font-size:14px; font-weight:normal; color:#888;">优先级:</span>
                 <input type="number" v-model="editingEntry.priority" min="0" max="100" style="width: 70px; padding: 6px;" title="数字越小，优先级越高" />
               </div>
             </div>
          </div>
          <div class="form-group flex-1">
            <label>加载策略</label>
            <select v-model="editingEntry.load_type">
              <option value="auto">关键字触发 (Auto)</option>
              <option value="always">全局常驻 (Always)</option>
              <option value="periodic">轮询加载 (Periodic)</option>
            </select>
          </div>
        </div>
        
        <!-- 动态显隐面板 -->
        <div class="form-group" v-if="editingEntry.load_type === 'auto'" style="background: var(--hover-bg); padding: 10px 15px; border-radius: 6px; border: 1px dashed #4A90E2;">
           <label style="font-size:13px;">自定义触发关键词 (选填)</label>
           <input type="text" v-model="editingEntry.extra_keys" placeholder="输入更多触发词用逗号隔开，不写则只用设定名称触发" style="margin-top:5px; padding:8px;" />
        </div>
        <div class="form-group" v-if="editingEntry.load_type === 'periodic'" style="background: var(--hover-bg); padding: 10px 15px; border-radius: 6px; border: 1px dashed #8e44ad;">
           <label style="font-size:13px;">对话轮询间隔 (轮)</label>
           <input type="number" v-model="editingEntry.load_frequency" placeholder="默认 10 轮" style="margin-top:5px; padding:8px;" />
        </div>

        <div class="form-group" style="margin-top:5px;">
          <label>详细设定内容 <span class="required">*</span></label>
          <textarea v-model="editingEntry.content" rows="6" placeholder="输入该设定的详细描述，AI将严格遵守..."></textarea>
        </div>

        <div class="modal-actions" style="margin-top: 15px; border-top: 1px solid var(--border-color); padding-top: 15px;">
          <button v-if="editingEntry.id" class="delete-btn-danger" @click="deleteEntry(editingEntry.id)"> 删除词条</button>
          <div class="spacer" style="flex:1;"></div>
          <button class="cancel-btn" @click="closeEntryModal">取消</button>
          <button class="primary-btn sm-btn" @click="saveEntry">确认保存</button>
        </div>
      </div>
    </div></div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'

const getAiParams = () => {
  const rawParams = localStorage.getItem('ai_params')
  let params = {
    temperature: 0.8,
    top_p: 1.0,
    presence_penalty: 0.0,
    frequency_penalty: 0.0,
    system_prompt: '你是一位专业级的小说全能助手。我会向你提供剧情走向，请你参考左侧的设定词条(如果提供)进行回答。输出内容要连贯自然、不要带无关的闲聊。'
  }
  if (rawParams) {
    try {
      params = { ...params, ...JSON.parse(rawParams) }
    } catch(e) {}
  }
  return params
}
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()
const bookId = Number(route.params.id)

const bookTitle = ref('加载中...')
  const toastMessage = ref('')
  let toastTimeout: any = null
  const showToast = (msg: string) => {
    toastMessage.value = msg
    if(toastTimeout) clearTimeout(toastTimeout)
    toastTimeout = setTimeout(() => toastMessage.value = '', 3000)
  }
const currentModel = ref('deepseek-chat')

const rightSidebarTab = ref('chapters')
const rightSidebarOpen = ref(true)

// 数据状态
const chapters = ref<any[]>([])
const worldbookEntries = ref<any[]>([])
const currentChapterId = ref<number | null>(null)
  
  // 梗概/快照状态
  const globalSummary = ref('')
  const activeChapterSnapshot = ref('')
  const isSummarizing = ref(false)


  // 模态框状态
  
// ======= 章节编辑相关 =======
const showChapterModal = ref(false)
const editingChapter = ref({ id: 0, title: '', content: '' })

const openChapterModal = (chap: any) => {
  editingChapter.value = { ...chap }
  showChapterModal.value = true
}

const closeChapterModal = () => {
  showChapterModal.value = false
}

const saveEditedChapter = async () => {
  if (!editingChapter.value.id) return
  try {
    await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/chapters/` + editingChapter.value.id, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(editingChapter.value)
    })
    closeChapterModal()
    fetchChapters()
  } catch(e) { console.error('保存章节失败', e) }
}

const extractToChapter = async (text: string) => {
  if (!currentChapterId.value) {
    showToast('请先选择或新建一个章节')
    return
  }
  const chap = chapters.value.find(c => c.id === currentChapterId.value)
  if (!chap) return

  // 追加内容
  chap.content = (chap.content || '') + '\n\n' + text
  try {
    await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/chapters/` + chap.id, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title: chap.title,
        content: chap.content,
        snapshot: chap.snapshot
      })
    })
    showToast('已成功入库为正文！您可以点击右侧章节的编辑按钮进行修改。')
    // 可选：入库后自动生成快照
    // autoGenerateSnapshot()
  } catch(e) {
    console.error(e)
    showToast('入库失败')
  }
}


  const showEntryModal = ref(false)
  const editingEntry = ref<any>({
    id: 0,
    book_id: bookId,
    category: 'lore',
  keyword: '',
  content: '',
  priority: 50,
  load_type: 'auto',
        load_frequency: 10,
        extra_keys: '',
        is_active: true
})

// 计算属性过滤
const lorebookList = computed(() => {
  return worldbookEntries.value.filter(e => e.category !== 'character').sort((a,b) => a.priority - b.priority)
})
const characterList = computed(() => {
  return worldbookEntries.value.filter(e => e.category === 'character').sort((a,b) => a.priority - b.priority)
})

// 聊天状态
const chatMessages = ref<{role: string, content: string}[]>([
  { role: 'system', content: '连接成功！请输入剧情走向，我会自动匹配左侧的《世界书》设定来为你写书。' }
])
const inputForm = ref('')
const isTyping = ref(false)
const chatScrollRef = ref<HTMLElement | null>(null)

const goHome = () => {
  router.push('/')
}

const toggleRightTab = (tab: string) => {
  if (rightSidebarOpen.value && rightSidebarTab.value === tab) {
    rightSidebarOpen.value = false
  } else {
    rightSidebarTab.value = tab
    rightSidebarOpen.value = true
  }
}

  const basePersona = ref('')
  const bookPersona = ref(localStorage.getItem(`book_persona_${bookId}`) || '')

  onMounted(() => {
    const rawParams = localStorage.getItem('ai_params')
    if (rawParams) {
      try {
        const p = JSON.parse(rawParams)
        if(p.system_prompt) basePersona.value = p.system_prompt
      } catch(e) {}
    }
  })

  const saveBasePersona = () => {
    const rawParams = localStorage.getItem('ai_params')
    let params = { temperature: 0.8, top_p: 1.0, presence_penalty: 0.0, frequency_penalty: 0.0, system_prompt: basePersona.value }
    if (rawParams) {
      try { params = { ...params, ...JSON.parse(rawParams) } } catch(e) {}
    }
    params.system_prompt = basePersona.value
    localStorage.setItem('ai_params', JSON.stringify(params))
    showToast('�Ѹ��»����˸��趨')
  }

  const saveBookPersona = () => {
    localStorage.setItem(`book_persona_${bookId}`, bookPersona.value)
    showToast('�Ѹ��¸��ӹ����趨')
  }

  const addConstraint = (text: string) => {
    bookPersona.value = bookPersona.value ? bookPersona.value + '\n\n' + text : text
    saveBookPersona()
  }

  const getTier2Title = () => {
  if (rightSidebarTab.value === 'chapters') return '章节大纲'
  if (rightSidebarTab.value === 'summary') return '长线与短线记忆'
  if (rightSidebarTab.value === 'lorebook') return '世界设定 (世界书)'
  if (rightSidebarTab.value === 'chars') return '角色管理'
  return ''
}

// ------ API 请求方法 ------

const fetchBookData = async () => {
  try {
    const res = await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}`)
    if (res.ok) {
      const data = await res.json()
      bookTitle.value = data.data.title
    }
  } catch (e) {
    console.error('获取书籍详情失败', e)
  }
}

const addChapter = async () => {
  try {
    const res = await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/chapters`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ book_id: Number(bookId), title: '新章节', content: '' })
    })
    const data = await res.json()
    if (data.data) {
      chapters.value.push(data.data)
      currentChapterId.value = data.data.id
    }
  } catch(e) { console.error('添加章节失败', e) }
}

const fetchChapters = async () => {
  const res = await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/chapters`)
  const data = await res.json()
  chapters.value = data.data || []
  if (chapters.value.length > 0 && !currentChapterId.value) {
    currentChapterId.value = chapters.value[0].id
  }
}

const fetchWorldbook = async () => {
  try {
    const res = await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/worldbook`)
    if (res.ok) {
      const data = await res.json()
      worldbookEntries.value = data.data || []
    }
  } catch (e) {
    console.error('Failed to fetch worldbook', e)
  }
}

  const fetchGlobalSummary = async () => {
    try {
      const res = await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/summary`)
      if (res.ok) {
        const data = await res.json()
        globalSummary.value = data.data?.content || ''
      }
    } catch (e) {
      console.error('Failed to fetch global summary', e)
    }
  }

  const saveGlobalSummary = async () => {
    try {
      await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/summary`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content: globalSummary.value })
      })
      showToast('全局梗概保存成功')
    } catch (e) {
      console.error(e)
    }
  }

  const saveChapterSnapshot = async () => {
    if (!currentChapterId.value) return
    const chap = chapters.value.find(c => c.id === currentChapterId.value)
    if (!chap) return

    try {
      chap.snapshot = activeChapterSnapshot.value
      await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/chapters/${chap.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: chap.title,
          content: chap.content,
          snapshot: chap.snapshot
        })
      })
      showToast('章节快照保存成功')
    } catch (e) {
      console.error(e)
    }
  }

  const autoGenerateSnapshot = async () => {
    if (chatMessages.value.length < 2) {
      showToast("当前聊天记录太少，无法生成摘要")
      return
    }
    const { apiUrl, apiKey, modelName } = getApiConfig()
    if (!apiKey) {
      showToast("请先配置 API Key")
      return
    }
    
    isSummarizing.value = true
    
    // 组装用于总结的聊天文本
    const chatText = chatMessages.value
      .filter(m => m.role !== 'system')
      .map(m => `[${m.role}]: ${m.content}`)
      .join('\n\n')

    const summaryPrompt = `你是一个出色的网文剧情总结助手。请你根据以下最新的内容历史，提炼出一份精简的核心剧情快照（约100-200字即可）。
要求：
1. 只关注人物的最新状态、关键事件、新出现的线索。
2. 语言极其简练，纯干货，不要出现“在这段文本中”之类的废话。

【历史记录】：
${chatText}`

    try {
      const res = await fetch(apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${apiKey}`,
          // Claude 兼容性Header
          ...(modelName.toLowerCase().includes('claude') ? {'anthropic-version': '2023-06-01', 'x-api-key': apiKey} : {})
        },
        body: JSON.stringify({
          model: modelName,
          messages: [{ role: 'user', content: summaryPrompt }],
          max_tokens: 300,
          temperature: getAiParams().temperature,
            top_p: getAiParams().top_p,
            presence_penalty: getAiParams().presence_penalty,
            frequency_penalty: getAiParams().frequency_penalty
})
      })

      const data = await res.json()
      if (modelName.toLowerCase().includes('claude') && data.content) {
        activeChapterSnapshot.value = data.content[0].text
      } else if (data.choices && data.choices[0]) {
        activeChapterSnapshot.value = data.choices[0].message.content
      } else {
        throw new Error(JSON.stringify(data))
      }
      
      // 自动保存
      saveChapterSnapshot()
      
    } catch (e) {
      console.error("生成快照失败", e)
      showToast("总结失败，请检查网络或配置控制台信息")
    } finally {
      isSummarizing.value = false
    }
  }

  // 监听章节切换，载入该章节的快照
  watch(currentChapterId, (newId) => {
    if (newId) {
      const chap = chapters.value.find(c => c.id === newId)
      if (chap) {
        activeChapterSnapshot.value = chap.snapshot || ''
      }
    }
  })

const openEntryModal = (entry: any = null) => {
  if (entry && entry.id) {
    editingEntry.value = { ...entry }
      if(editingEntry.value.load_frequency === undefined) editingEntry.value.load_frequency = 10
      if(editingEntry.value.extra_keys === undefined) editingEntry.value.extra_keys = ''
  } else {
    editingEntry.value = {
      id: 0,
      book_id: Number(bookId),
      category: entry && entry.category ? entry.category : 'lore',
      keyword: '',
      content: '',
      priority: 50,
      load_type: 'auto',
        load_frequency: 10,
        extra_keys: '',
        is_active: true
    }
  }
  showEntryModal.value = true
}

const closeEntryModal = () => {
  showEntryModal.value = false
}

const saveEntry = async () => {
  if (!editingEntry.value.keyword.trim() || !editingEntry.value.content.trim()) {
    showToast('触发词和内容不能为空！')
    return
  }
  
  // 确保数据类型正确
  editingEntry.value.priority = Number(editingEntry.value.priority) || 50
  
  try {
    await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/worldbook`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(editingEntry.value)
    })
    closeEntryModal()
    fetchWorldbook()
  } catch (e) {
    showToast('保存失败')
  }
}

const deleteEntry = async (id: number) => {
  if (!confirm('确定彻底删除该设定吗？')) return
  try {
    await fetch(`${import.meta.env.DEV ? 'http://localhost:8080' : ''}/api/books/${bookId}/worldbook/${id}`, {
      method: 'DELETE'
    })
    closeEntryModal()
    fetchWorldbook()
  } catch (e) {
    showToast('删除失败')
  }
}

// ------ 聊天与 AI API 调用 ------

const scrollToBottom = () => {
  setTimeout(() => {
    if (chatScrollRef.value) {
      chatScrollRef.value.scrollTop = chatScrollRef.value.scrollHeight
    }
  }, 100)
}

const formatMessage = (text: string) => {
  // 把段落拆分加 p 标签，方便显示
  if (!text) return ''
  return text.split('\n').filter(p => p.trim()).map(p => `<p>${p}</p>`).join('')
}

const getApiConfig = () => {
  const rawKeys = localStorage.getItem('ai_keys')
  let aiKeys = { deepseek: '', qwen: '', openai: '', anthropic: '', customUrl: '', customKey: '' }
  if (rawKeys) {
    aiKeys = JSON.parse(rawKeys)
  }

  let apiUrl = ''
  let apiKey = ''
  let modelName = currentModel.value.trim()

  if (modelName.toLowerCase().includes('deepseek')) {
    apiUrl = 'https://api.deepseek.com/v1/chat/completions'
    apiKey = aiKeys.deepseek
  } else if (modelName.toLowerCase().includes('qwen')) {
    apiUrl = 'https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions'
    apiKey = aiKeys.qwen
  } else if (modelName.toLowerCase().includes('claude')) {
    apiUrl = 'https://api.anthropic.com/v1/messages'
    apiKey = aiKeys.anthropic
  } else if (modelName.toLowerCase().includes('gpt')) {
    apiUrl = 'https://api.openai.com/v1/chat/completions'
    apiKey = aiKeys.openai
  } else {
    apiUrl = aiKeys.customUrl || 'https://api.openai.com/v1/chat/completions'
    apiKey = aiKeys.customKey || aiKeys.openai
  }

  return { apiUrl, apiKey, modelName }
}

const buildSystemPrompt = (userInput: string) => {
  // 1. 基础系统设定
  let prompt = getAiParams().system_prompt + '\n当前书名是《' + bookTitle.value + '》。\n\n'
  
  // 注入长线记忆(全局梗概)
  if (globalSummary.value.trim()) {
    prompt += `【长线记忆：全局梗概】\n${globalSummary.value.trim()}\n\n`
  }
  
  // 注入短线记忆(章节快照)
  if (activeChapterSnapshot.value.trim()) {
    prompt += `【短线记忆：当前章节提要】\n${activeChapterSnapshot.value.trim()}\n\n`
  }

  // 2. 动态词条组装 (防误触、类型常驻与优先级)
  // 获取所有激活状态的词条
  const activeEntries = worldbookEntries.value.filter(entry => entry.is_active)
  
  const matchedEntries = activeEntries.filter(entry => {
    // 强制全局加载的卡片无视关键字
    if (entry.load_type === 'always') return true
    return userInput.includes(entry.keyword)
  })

  // 按优先级排序，数字越大优先级越高
  matchedEntries.sort((a, b) => b.priority - a.priority)

  if (matchedEntries.length > 0) {
    prompt += `【注意，请严格遵守以下核心世界设定】\n`
    matchedEntries.forEach(entry => {
      prompt += `${entry.category === 'character' ? '角色' : '设定'} [${entry.keyword}]：${entry.content}\n`
    })
  }

  return prompt
}

  const sendMessage = async () => {
  if (!inputForm.value.trim() || isTyping.value) return

  const userText = inputForm.value.trim()
  chatMessages.value.push({ role: 'user', content: userText })
  inputForm.value = ''
  isTyping.value = true
  scrollToBottom()

  // 1. 获取本地 Key 和模型配置
  const { apiUrl, apiKey, modelName } = getApiConfig()

  if (!apiKey) {
    chatMessages.value.push({ role: 'system', content: `【错误】未配置当前模型 ${modelName} 的 API Key。请在左侧边栏设置中填写验证！` })
    isTyping.value = false
    scrollToBottom()
    return
  }

  // 2. 提取最近系统设定的前几条上下文
  const sysPrompt = buildSystemPrompt(userText)
  const apiMessages = [
    { role: 'system', content: sysPrompt }
  ]

  // // 滑动窗口取历史
  const history = chatMessages.value.slice(-6).filter(m => m.role !== 'system').map(m => ({
    role: m.role === 'ai' ? 'assistant' : 'user',
    content: m.content
  }))
  apiMessages.push(...history)

  // 3. 开始发送请求
  try {
    const res = await fetch(apiUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${apiKey}`
      },
      body: JSON.stringify({
        model: modelName,
        messages: apiMessages,
        temperature: getAiParams().temperature,
          top_p: getAiParams().top_p,
          presence_penalty: getAiParams().presence_penalty,
          frequency_penalty: getAiParams().frequency_penalty,
})
    })

    if (!res.ok) {
      throw new Error(`API 请求抛出异常, 状态码: ${res.status}`)
    }

    const data = await res.json()
    const aiText = data.choices[0].message.content
    chatMessages.value.push({ role: 'ai', content: aiText })
  } catch (err: any) {
    chatMessages.value.push({ role: 'system', content: ` 请求失败：${err.message}` })
  } finally {
    isTyping.value = false
    scrollToBottom()
  }
}

const retryMessage = (index: number) => {
  // 简化版重试：把聊天记录倒退到 user 的一句话，然后重新发送
  // 实际开发中需要更精细的控制
  chatMessages.value.splice(index, 1)
  sendMessage()
}

onMounted(() => {
  fetchBookData()
  fetchChapters()
  fetchWorldbook()
  fetchGlobalSummary()
})
</script>

<style scoped>
.workspace-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100vw;
  background-color: var(--workspace-bg, #fafafa);
}
.dark .workspace-container {
  background-color: #121212;
}

/* 顶部操作栏 */
.workspace-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.8rem 1.5rem;
  background: var(--surface-bg);
  border-bottom: 1px solid var(--border-color);
  box-shadow: 0 2px 10px rgba(0,0,0,0.03);
  z-index: 10;
}

.top-left {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.back-btn {
  background: none;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 0.4rem 0.8rem;
  color: var(--text-color);
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  gap: 0.4rem;
}
.back-btn:hover {
  background: var(--hover-bg);
}

.book-title {
  font-size: 1.1rem;
  margin: 0;
  font-weight: 600;
  color: var(--text-color);
}

/* 模型选择器 */
.model-selector {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.9rem;
  color: var(--text-muted);
}
.model-selector .model-input {
  padding: 0.4rem 0.8rem;
  border-radius: 6px;
  border: 1px solid var(--border-color);
  background: var(--surface-bg);
  color: var(--text-color);
  outline: none;
  font-family: inherit;
  width: 200px;
}
.model-selector .model-input:focus {
  border-color: #4A90E2;
}

/* 页面主体内容 */
.workspace-body {
  display: flex;
  flex: 1;
  overflow: hidden;
  position: relative;
}

/* 主聊天区域 */
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  max-width: 1000px;
  margin: 0 auto; /* 居中阅读 */
  transition: max-width 0.3s ease;
  padding: 0 1rem;
  position: relative;
}

.chat-history {
  flex: 1;
  overflow-y: auto;
  padding: 2rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  scroll-behavior: smooth;
}

/* 气泡消息卡片 */
.message {
  display: flex;
  gap: 1rem;
  max-width: 85%;
}
.message.user {
  align-self: flex-end;
  flex-direction: row-reverse;
}
.message.system {
  margin: 0 auto;
  opacity: 0.7;
  font-size: 0.85rem;
  max-width: 90%;
  justify-content: center;
}
.message.system .content {
  background: var(--hover-bg);
  border: 1px dashed var(--border-color);
  padding: 0.5rem 1rem;
  border-radius: 12px;
}

.avatar {
  width: 38px;
  height: 38px;
  background: linear-gradient(135deg, #e0e0e0, #bdbdbd);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  color: #333;
  flex-shrink: 0;
}
.dark .avatar { background: linear-gradient(135deg, #424242, #212121); color: #fff; }
.message.user .avatar { background: linear-gradient(135deg, #4A90E2, #357ABD); color: white; }
.message.ai .avatar { background: linear-gradient(135deg, #8E54E9, #4776E6); color: white;}

.content {
  background: var(--surface-bg);
  padding: 1rem 1.2rem;
  border-radius: 12px;
  border: 1px solid var(--border-color);
  color: var(--text-color);
  line-height: 1.6;
  font-size: 0.95rem;
  box-shadow: 0 2px 8px rgba(0,0,0,0.02);
}
.message.user .content {
  background: #f0f7ff;
  border-color: #d6e8fa;
}
.dark .message.user .content {
  background: #1a2a3a;
  border-color: #2c445c;
}

.ai-content p {
  margin: 0 0 0.8rem 0;
  text-indent: 2em; /* 首行缩进 */
}
.ai-content p:last-child { margin-bottom: 0; }

.message-actions {
  margin-top: 1rem;
  display: flex;
  gap: 0.8rem;
  padding-top: 0.8rem;
  border-top: 1px dashed var(--border-color);
}
.action-btn {
  background: transparent;
  border: 1px solid var(--border-color);
  padding: 0.3rem 0.6rem;
  border-radius: 6px;
  font-size: 0.8rem;
  cursor: pointer;
  color: var(--text-muted);
  transition: all 0.2s;
}
.action-btn:hover { background: var(--hover-bg); color: var(--text-color); }
.action-btn.extract:hover { color: #4A90E2; border-color: #4A90E2; }

/* 底部输入框 */
.chat-input-wrapper {
  margin-bottom: 1.5rem;
  background: var(--surface-bg);
  border: 1px solid var(--border-color);
  border-radius: 16px;
  padding: 1rem;
  box-shadow: 0 -4px 15px rgba(0,0,0,0.02);
  display: flex;
  flex-direction: column;
  transition: box-shadow 0.2s;
}
.chat-input-wrapper:focus-within {
  box-shadow: 0 -4px 20px rgba(0,0,0,0.05);
  border-color: #4A90E2;
}
.chat-input-wrapper textarea {
  width: 100%;
  background: transparent;
  border: none;
  resize: none;
  font-size: 1rem;
  color: var(--text-color);
  outline: none;
  font-family: inherit;
  line-height: 1.5;
}
.input-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 0.8rem;
}
.send-btn {
  background: linear-gradient(135deg, #4A90E2, #357ABD);
  color: white;
  border: none;
  padding: 0.6rem 1.5rem;
  border-radius: 20px;
  cursor: pointer;
  font-weight: 500;
  transition: all 0.2s;
}
.send-btn:hover { transform: translateY(-1px); box-shadow: 0 4px 10px rgba(74, 144, 226, 0.4); }

/* 右侧二层：伸缩面板 */
.sidebar-tier2 {
  width: 320px;
  background: var(--surface-bg);
  border-left: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  transition: transform 0.3s ease, width 0.3s ease, opacity 0.2s ease;
  position: relative;
  z-index: 5;
  transform: translateX(100%);
  opacity: 0;
  width: 0;
  overflow: hidden;
}
.sidebar-tier2.open {
  transform: translateX(0);
  opacity: 1;
  width: 320px;
}

.tier2-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  border-bottom: 1px solid var(--border-color);
  background: var(--hover-bg);
}
.tier2-header h3 {
  margin: 0;
  font-size: 1rem;
  color: var(--text-color);
}
.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  color: var(--text-muted);
  cursor: pointer;
  line-height: 1;
}
.close-btn:hover {
  color: var(--text-color);
}

/* 右侧一层：固定停靠的功能栏 */
.sidebar-tier1 {
  width: 70px;
  background: var(--surface-bg);
  border-left: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 1rem;
  z-index: 6;
  flex-shrink: 0;
}

.tier1-btn {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 1rem 0;
  background: transparent;
  border: none;
  cursor: pointer;
  color: var(--text-muted);
  transition: all 0.2s;
  border-left: 3px solid transparent;
}
.tier1-btn:hover {
  background: var(--hover-bg);
  color: var(--text-color);
}
.tier1-btn.active {
  color: #4A90E2;
  border-left-color: #4A90E2;
  background: rgba(74, 144, 226, 0.05);
}
.tier1-btn .icon {
  font-size: 1.4rem;
  margin-bottom: 0.3rem;
}
.tier1-btn .label {
  font-size: 0.75rem;
}

.right-content {
  flex: 1;
  overflow-y: auto;
  padding: 1rem;
}

.tab-panel {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.chapter-item {
  padding: 0.8rem;
  background: var(--hover-bg);
  border-radius: 8px;
  border: 1px solid var(--border-color);
  cursor: pointer;
  font-size: 0.9rem;
  color: var(--text-color);
}
.chapter-item:hover { border-color: #4A90E2; }
.chapter-item.active { background: #f0f7ff; border-color: #4A90E2; color: #357ABD; }
.dark .chapter-item.active { background: #1a2a3a; color: #4A90E2; }

.lorebook-item {
  padding: 1rem;
  background: var(--hover-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
}
.lore-header { font-weight: bold; margin-bottom: 0.5rem; color: var(--text-color); }
.lore-desc { font-size: 0.85rem; color: var(--text-muted); margin-bottom: 0.5rem; line-height: 1.4; }
.lore-keys { font-size: 0.75rem; color: #8e44ad; background: rgba(142, 68, 173, 0.1); padding: 0.2rem 0.5rem; border-radius: 4px; display: inline-block; }

.empty-text {
  text-align: center;
  color: var(--text-muted);
  font-size: 0.9rem;
  padding: 1rem 0;
  opacity: 0.7;
}

.character-card {
  display: flex;
  gap: 1rem;
  padding: 1rem;
  background: var(--hover-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  align-items: center;
}
.char-avatar {
  width: 50px; height: 50px;
  background: #ddd;
  border-radius: 8px;
  display: flex; justify-content: center; align-items: center;
  font-size: 1.5rem;
}
.dark .char-avatar { background: #333; }
.char-info h4 { margin: 0 0 0.3rem 0; color: var(--text-color); }
.char-info p { margin: 0; font-size: 0.8rem; color: var(--text-muted); line-height: 1.4; }

.add-item-btn {
  background: transparent;
  border: 1px dashed var(--border-color);
  color: var(--text-muted);
  padding: 0.8rem;
  border-radius: 8px;
  cursor: pointer;
  width: 100%;
  margin-top: 0.5rem;
  transition: all 0.2s;
}
.add-item-btn:hover { border-color: var(--text-color); color: var(--text-color); }

.summary-section {
  display: flex;
  flex-direction: column;
}
.summary-section h4 { margin: 0 0 10px 0; color: var(--text-color); font-size: 1rem; }
.edit-input { 
  width: 100%; 
  padding: 10px; 
  border-radius: 6px; 
  border: 1px solid var(--border-color); 
  background: var(--bg-color); 
  color: var(--text-color);
  margin-bottom: 10px;
  resize: vertical;
  font-size: 0.9rem;
  box-sizing: border-box;
}
.save-btn {
  width: 100%;
  padding: 0.8rem;
  background: #4A90E2;
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.2s;
  font-weight: bold;
  box-sizing: border-box;
}
.save-btn:hover { background: #357ABD; }
.add-item-btn:hover { border-color: var(--text-color); color: var(--text-color); }
.global-toast {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  background-color: var(--text-color);
  color: var(--surface-bg);
  padding: 12px 24px;
  border-radius: 30px;
  z-index: 10000;
  box-shadow: 0 4px 15px rgba(0,0,0,0.2);
  font-weight: bold;
  animation: dropDown 0.3s ease;
}

@keyframes dropDown {
  from { opacity: 0; transform: translate(-50%, -20px); }
  to { opacity: 1; transform: translate(-50%, 0); }
}

.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 9999;
  animation: fadeIn 0.2s ease;
}

.modal-content {
  background: var(--surface-bg);
  border-radius: 12px;
  padding: 24px;
  width: 90%;
  max-width: 600px;
  max-height: 85vh;
  overflow-y: auto;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  display: flex;
  flex-direction: column;
  animation: slideUp 0.3s ease;
}

.modal-content h2 {
  margin-top: 0;
  margin-bottom: 20px;
  color: var(--text-color);
}

.form-row {
  display: flex;
  gap: 15px;
  margin-bottom: 15px;
}

.flex-1 {
  flex: 1;
}

.form-group {
  margin-bottom: 15px;
  display: flex;
  flex-direction: column;
}

.form-group label {
  font-weight: bold;
  margin-bottom: 6px;
  color: var(--text-color);
}

.form-group input, .form-group select, .form-group textarea {
  padding: 10px;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  background: var(--bg-color);
  color: var(--text-color);
  font-size: 14px;
}

.form-group input:focus, .form-group select:focus, .form-group textarea:focus {
  outline: none;
  border-color: #4A90E2;
}

.modal-actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
  justify-content: flex-end;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

@keyframes slideUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.typing-indicator {
  font-style: italic;
  color: var(--text-muted);
}
</style>


































