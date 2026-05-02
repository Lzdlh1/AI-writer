<template>
  <div class="workspace-container">
    <!-- Global Toast -->
    <div v-if="toastMessage" class="global-toast">{{ toastMessage }}</div>
    <!-- ���������� -->
    <header class="workspace-top">
      <div class="top-left">
        <button class="back-btn" @click="goHome">
          <i>��</i> �������
        </button>
        <h2 class="book-title">��{{ bookTitle }}��</h2>
      </div>
      <div class="top-center">
        <!-- AI��ģ��ѡ���� -->
        
      </div>
    </header>

    <div class="workspace-body">
      <!-- ��/�вࣺ����/д���������� -->
      <main class="chat-area">
        <div class="chat-history" ref="chatScrollRef">
          <div 
            class="message" 
            v-for="(msg, index) in chatMessages" 
            :key="index"
            :class="msg.role"
          >
            
            <div class="content" :class="{ 'ai-content': msg.role === 'ai' }" v-html="formatMessage(msg.content)"></div>
            
            <div class="message-actions" v-if="msg.role === 'ai'">
              <button class="action-btn extract" @click="extractToChapter(msg.content)"><i class="icon">?</i> ���Ϊ����</button>
              <button class="action-btn retry" @click="retryMessage(index)"><i class="icon">??</i> ��д</button>
            </div>
          </div>
          
          <!-- ���ض��� -->
          <div class="message ai" v-if="isTyping">
            
            <div class="content ai-content">
              <span class="typing-indicator">���ڹ�˼����...</span>
            </div>
          </div>
        </div>

        <div class="chat-input-wrapper">
          <textarea 
            v-model="inputForm"
            placeholder="ָ���������ľ������������� '�����������﷢������'��AI���Զ����������׫д..." 
            rows="3"
            @keydown.enter.prevent="sendMessage"
          ></textarea>
          <div class="input-actions">
            <button class="send-btn" @click="sendMessage">����</button>
          </div>
        </div>
      </main>

      <!-- �Ҳ���㣺��Ӧ���ݵ�������� -->
      <aside 
        class="sidebar-tier2" 
        :class="{ 'open': rightSidebarOpen }" 
      >
        <div class="tier2-header">
          <h3>{{ getTier2Title() }}</h3>
          <button class="close-btn" @click="rightSidebarOpen = false">��</button>
        </div>
        
            <!-- ģ���������ͼ -->
            <div class="right-content">
          <!-- ģ���������ͼ -->
          <div v-if="rightSidebarTab === 'params'" class="tab-panel">
              <div class="form-group" style="padding:1rem; background: var(--surface-bg); border-radius:8px;">
                <label>�鼮ר��ģ��</label>
                <input class="edit-input" type="text" v-model="bookParams.currentModel" list="model-list-sidebar" placeholder="ѡ�������ģ������..." />
                <datalist id="model-list-sidebar">
                  <option value="deepseek-reasoner">DeepSeek Reasoner (R1˼��ģ��)</option>
                  <option value="deepseek-chat">DeepSeek Chat (V3����)</option>
                  <option value="qwen-max-latest">ͨ��ǧ�� Max (���°�)</option>
                  <option value="qwen-plus-latest">ͨ��ǧ�� Plus (���°�)</option>
                  <option value="gpt-4o">GPT-4o (���°�)</option>
                  <option value="gpt-4o-mini">GPT-4o mini (����)</option>
                  <option value="claude-3-7-sonnet-latest">Claude 3.7 Sonnet (����)</option>
                </datalist>
              </div>
              <div class="form-group" style="padding:1rem; background: var(--surface-bg); border-radius:8px; margin-top:10px;">
                <div class="key-group">
                  <label style="display:flex; justify-content:space-between;"><span>����¶� (Temperature)</span> <span style="color:#4A90E2;">{{ bookParams.temperature }}</span></label>
                  <input type="range" v-model.number="bookParams.temperature" min="0.1" max="2.0" step="0.1" style="width:100%" />
                </div>
                <div class="key-group" style="margin-top: 15px">
                  <label style="display:flex; justify-content:space-between;"><span>�ʻ㷶Χ (Top P)</span> <span style="color:#4A90E2;">{{ bookParams.top_p }}</span></label>
                  <input type="range" v-model.number="bookParams.top_p" min="0" max="1" step="0.05" style="width:100%" />
                </div>
                <div class="key-group" style="margin-top: 15px">
                  <label style="display:flex; justify-content:space-between;"><span>话题新颖度 (Presence)</span> <span style="color:#4A90E2;">{{ bookParams.presence_penalty }}</span></label>
                  <input type="range" v-model.number="bookParams.presence_penalty" min="-2.0" max="2.0" step="0.1" style="width:100%" />
                </div>
                <div class="key-group" style="margin-top: 15px">
                  <label style="display:flex; justify-content:space-between;"><span>频率惩罚 (Frequency)</span> <span style="color:#4A90E2;">{{ bookParams.frequency_penalty }}</span></label>
                  <input type="range" v-model.number="bookParams.frequency_penalty" min="-2.0" max="2.0" step="0.1" style="width:100%" />
                </div>
              </div>
              <div class="form-group" style="padding:1rem; background: var(--surface-bg); border-radius:8px; margin-top:10px;">
                <label>ϵͳ��ʾ�� (System Prompt)</label>
                <textarea v-model="bookParams.system_prompt" rows="6" class="edit-input" placeholder="���ô�ģ�͵�ϵͳ������..."></textarea>
              </div>
              <button class="save-btn" style="margin-top:20px; padding: 10px; border-radius: 8px; font-weight: bold;" @click="saveBookParams">?? ����ר�������趨</button>
            </div>
          <!-- �½��б���ͼ -->
          <div v-else-if="rightSidebarTab === 'chapters'" class="tab-panel">
            <div class="chapter-list" v-if="chapters.length > 0">
              <div 
                class="chapter-item" 
                v-for="(chap, idx) in chapters" 
                :key="chap.id"
                :class="{ active: currentChapterId === chap.id }"
                @click="currentChapterId = chap.id"
                style="display: flex; justify-content: space-between; align-items: center;"
              >
                <span>��{{ idx + 1 }}�£�{{ chap.title }}</span>
                <button class="icon-btn sm" @click.stop="openChapterModal(chap)" style="background:none;border:none;cursor:pointer;font-size:16px;" title="�༭����">??</button>
              </div>
            </div>
            <div v-else class="empty-text">�����½�</div>
            <button class="add-item-btn" @click="addChapter">+ �������½�</button>
          </div>

          <!-- ȫ�����½ڿ�����ͼ -->
          <div v-else-if="rightSidebarTab === 'summary'" class="tab-panel">
            <div class="summary-section">
              <h4> ȫ�ֹ���</h4>
              <textarea v-model="globalSummary" rows="6" class="edit-input" placeholder="����������ĺ��ĹǼ��볤�߼���..."></textarea>
              <button class="save-btn" @click="saveGlobalSummary"> ����ȫ���趨</button>
            </div>
            
            <div class="summary-section" style="margin-top: 20px;" v-if="currentChapterId">
              <h4> ��ǰ�½ڿ��� (���߼���)</h4>
              <div v-if="isSummarizing" class="typing-indicator" style="margin-bottom:10px;">AI �������ɱ��½�С��...</div>
              <textarea v-model="activeChapterSnapshot" rows="5" class="edit-input" placeholder="�������ڷ����Ķ��߾������..."></textarea>
              <button class="save-btn" @click="saveChapterSnapshot"> �������</button>
              <button class="add-item-btn" style="margin-top:8px" @click="autoGenerateSnapshot"> AI һ���ܽᵱǰ���</button>
            </div>
          </div>

          <!-- ��������ͼ -->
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
                <span class="badge" :class="lore.load_type">{{ lore.load_type === 'always' ? '��פ' : '����' }}</span>
              </div>
              <div class="lore-desc">{{ lore.content }}</div>
              <div class="lore-footer">
                <span class="lore-keys">PRI: {{ lore.priority }}</span>
                <span v-if="!lore.is_active" class="inactive-badge">��ͣ�� </span>
              </div>
            </div>
            <div v-if="lorebookList.length === 0" class="empty-text">���������趨</div>
            <button class="add-item-btn" @click="openEntryModal({ category: 'lore' })">+ �������趨</button>
          </div>
          
          <!-- ��ɫ�趨��ͼ -->
          <div v-else-if="rightSidebarTab === 'chars'" class="tab-panel">
            <div 
              class="character-card" 
              v-for="char in characterList" 
              :key="char.id"
              :class="{ 'inactive-card': !char.is_active }"
              @click="openEntryModal(char)"
            >
              
              <div class="char-info">
                <div class="char-header">
                   <h4>{{ char.keyword }}</h4>
                   <span class="badge" :class="char.load_type">{{ char.load_type === 'always' ? '��פ' : '����' }}</span>
                </div>
                <p>{{ char.content }}</p>
                <div class="char-footer">
                  <span class="lore-keys">PRI: {{ char.priority }}</span>
                </div>
              </div>
            </div>
            <div v-if="characterList.length === 0" class="empty-text">���޽�ɫ</div>
            <button class="add-item-btn" @click="openEntryModal({ category: 'character' })">+ �����￨</button>
          </div>
          
          <!-- AI Persona Tab -->
          <div v-else-if="rightSidebarTab === 'persona'" class="tab-panel" style="padding-bottom: 300px;">
            <div class="summary-section">
              <h4> �ײ��˸� (ȫ��)</h4>
              <p style="font-size: 0.8rem; color: #888; margin-bottom: 8px;">ϵͳ��ʾ�ʻ��ף�Ӱ���ģ�ͻ����ķ磺</p>
              <textarea v-model="basePersona" rows="6" class="edit-input" placeholder="..."></textarea>
              <button class="save-btn" @click="saveBasePersona">�����������</button>
            </div>

            <div class="summary-section" style="margin-top: 20px;">
              <h4> ���鸽��Լ�� (�ֲ�)</h4>
              <p style="font-size: 0.8rem; color: #888; margin-bottom: 8px;">��ƪС˵���ض�Ҫ��</p>
              <textarea v-model="bookPersona" rows="6" class="edit-input" placeholder="..."></textarea>
              <button class="save-btn" @click="saveBookPersona">�������</button>
            </div>
            
            <div class="summary-section" style="margin-top: 20px;">
              <h4> ���ý�ָֹ��</h4>
              <div style="display: flex; flex-direction: column; gap: 8px; margin-top: 10px;">
                <button class="add-item-btn" @click="addConstraint('������Լ�������Խ�ֹ����������ŵ���̬��д����Ҫ���ݡ���')" style="text-align: left; opacity: 0.8">+ ���ð���������</button>
                <button class="add-item-btn" @click="addConstraint('������Լ��������Ҫ�ǳ���ϸ��д�����뻷���̵�͸���ɫ��΢����ϸ�ڣ��ظ����볤����')" style="text-align: left; opacity: 0.8">+ ��д��������</button>
              </div>
            </div>
          </div>
        </div>
      </aside>

      <!-- �Ҳ�һ�㣺�̶�ͣ���Ĺ����� -->
      <nav class="sidebar-tier1">
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'chapters' }"
          @click="toggleRightTab('chapters')"
          title="�½ڴ��"
        >
          <span class="icon"></span><span class="label">���</span>
        </button>
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'summary' }"
          @click="toggleRightTab('summary')"
          title="�������"
        >
          <span class="icon"></span><span class="label">����</span>
        </button>
        <button
          class="tier1-btn"
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'lorebook' }"
          @click="toggleRightTab('lorebook')"
          title="������"
        >
          <span class="icon"></span><span class="label">�趨</span>
        </button>
        <button 
          class="tier1-btn" 
          :class="{ active: rightSidebarOpen && rightSidebarTab === 'chars' }"
          @click="toggleRightTab('chars')"
          title="��ɫ���"
        >
          <span class="icon"></span><span class="label">��ɫ</span>
        </button>
          <button
            class="tier1-btn"
            :class="{ active: rightSidebarOpen && rightSidebarTab === 'params' }"
            @click="toggleRightTab('params')"
            title="ģ�Ͳ���"
          >
            <span class="icon">??</span><span class="label">ģ�Ͳ���</span>
          </button>

      </nav>
    </div>

    <!-- �½ڱ༭ģ̬�� -->
    <div class="modal-overlay" v-if="showChapterModal" @click.self="closeChapterModal">
      <div class="modal-content entry-modal" style="max-width: 800px; height: 80vh; display: flex; flex-direction: column;">
        <h2>�༭�½�����</h2>
        <div class="form-group">
          <label>�½ڱ���</label>
          <input type="text" v-model="editingChapter.title" />
        </div>
        <div class="form-group" style="flex: 1; display: flex; flex-direction: column;">
          <label>�½�����</label>
          <textarea v-model="editingChapter.content" style="flex: 1; resize: none; margin-bottom: 10px;" placeholder="������༭С˵����..."></textarea>
        </div>
        <div class="modal-actions" style="margin-top: 15px;">
          <div class="spacer"></div>
          <button class="cancel-btn" @click="closeChapterModal">ȡ��</button>
          <button class="primary-btn sm-btn" @click="saveEditedChapter">�����½�</button>
        </div>
      </div>
    </div>

            <!-- ������ / ��ɫ ���༭ģ̬�� -->
    <div class="modal-overlay" v-if="showEntryModal" @click.self="closeEntryModal">
      <div class="modal-content entry-modal" style="max-width: 650px;">
        <h2>{{ editingEntry.id ? '�༭�趨' : '�����趨' }}</h2>
        
        <div class="form-row">
          <div class="form-group flex-1">
            <label>�趨���� <span class="required">*</span></label>
            <input type="text" v-model="editingEntry.keyword" placeholder="��Ϊ��ʾ�����ơ���������..." />
          </div>
          <div class="form-group flex-1">
            <label>�趨���</label>
            <select v-model="editingEntry.category">
              <option value="lore">�����趨 (Lore)</option>
              <option value="character">��ɫͼ�� (Character)</option>
              <option value="logic">�ײ��߼� (Logic)</option>
              <option value="style">�ı�Ҫ�� (Style)</option>
            </select>
          </div>
        </div>

        <div class="form-row">
          <div class="form-group flex-1">
             <label>״̬ �� ���ȼ�</label>
             <div style="display:flex; gap:15px; align-items:center;">
               <label class="checkbox-label" title="�رպ�AI���޷������˴���" style="display:flex; align-items:center; cursor:pointer;">
                 <input type="checkbox" v-model="editingEntry.is_active" style="margin:0 5px 0 0;" />
                 <span style="font-weight:normal; font-size:14px;">����</span>
               </label>
               <div style="display:flex; align-items:center; gap:5px;">
                 <span style="font-size:14px; font-weight:normal; color:#888;">���ȼ�:</span>
                 <input type="number" v-model="editingEntry.priority" min="0" max="100" style="width: 70px; padding: 6px;" title="����ԽС�����ȼ�Խ��" />
               </div>
             </div>
          </div>
          <div class="form-group flex-1">
            <label>���ز���</label>
            <select v-model="editingEntry.load_type">
              <option value="auto">�ؼ��ִ��� (Auto)</option>
              <option value="always">ȫ�ֳ�פ (Always)</option>
              <option value="periodic">��ѯ���� (Periodic)</option>
            </select>
          </div>
        </div>
        
        <!-- ��̬������� -->
        <div class="form-group" v-if="editingEntry.load_type === 'auto'" style="background: var(--hover-bg); padding: 10px 15px; border-radius: 6px; border: 1px dashed #4A90E2;">
           <label style="font-size:13px;">�Զ��崥���ؼ��� (ѡ��)</label>
           <input type="text" v-model="editingEntry.extra_keys" placeholder="������ഥ�����ö��Ÿ�������д��ֻ���趨���ƴ���" style="margin-top:5px; padding:8px;" />
        </div>
        <div class="form-group" v-if="editingEntry.load_type === 'periodic'" style="background: var(--hover-bg); padding: 10px 15px; border-radius: 6px; border: 1px dashed #8e44ad;">
           <label style="font-size:13px;">�Ի���ѯ��� (��)</label>
           <input type="number" v-model="editingEntry.load_frequency" placeholder="Ĭ�� 10 ��" style="margin-top:5px; padding:8px;" />
        </div>

        <div class="form-group" style="margin-top:5px;">
          <label>��ϸ�趨���� <span class="required">*</span></label>
          <textarea v-model="editingEntry.content" rows="6" placeholder="������趨����ϸ������AI���ϸ�����..."></textarea>
        </div>

        <div class="modal-actions" style="margin-top: 15px; border-top: 1px solid var(--border-color); padding-top: 15px;">
          <button v-if="editingEntry.id" class="delete-btn-danger" @click="deleteEntry(editingEntry.id)"> ɾ������</button>
          <div class="spacer" style="flex:1;"></div>
          <button class="cancel-btn" @click="closeEntryModal">ȡ��</button>
          <button class="primary-btn sm-btn" @click="saveEntry">ȷ�ϱ���</button>
        </div>
      </div>
    </div></div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'

const bookParams = ref({
    currentModel: 'deepseek-chat',
    temperature: 0.8,
    top_p: 1.0,
    presence_penalty: 0.0,
    frequency_penalty: 0.0,
    system_prompt: '����һλרҵ����С˵ȫ�����֡��һ������ṩ������������ο������趨����(����ṩ)���лش��������Ҫ������Ȼ����Ҫ���޹ص����ġ�'
  })

  const saveBookParams = () => {
    localStorage.setItem('ai_writer_book_settings_' + bookId, JSON.stringify(bookParams.value))
    showToast('ר��������ģ���趨����ɹ���')
  }

  const loadBookParams = () => {
    const saved = localStorage.getItem('ai_writer_book_settings_' + bookId)
    if (saved) {
      try {
        const parsed = JSON.parse(saved)
        if (parsed) Object.assign(bookParams.value, parsed)
      } catch (e) {}
    }
  }

  const getAiParams = () => bookParams.value

  import { useRouter, useRoute } from 'vue-router'

  const router = useRouter()
  const route = useRoute()
  const bookId = Number(route.params.id)

  onMounted(() => {
    loadBookParams()
  })

const bookTitle = ref('������...')
  const toastMessage = ref('')
  let toastTimeout: any = null
  const showToast = (msg: string) => {
    toastMessage.value = msg
    if(toastTimeout) clearTimeout(toastTimeout)
    toastTimeout = setTimeout(() => toastMessage.value = '', 3000)
  }


const rightSidebarTab = ref('chapters')
const rightSidebarOpen = ref(true)

// ����״̬
const chapters = ref<any[]>([])
const worldbookEntries = ref<any[]>([])
const currentChapterId = ref<number | null>(null)
  
  // ����/����״̬
  const globalSummary = ref('')
  const activeChapterSnapshot = ref('')
  const isSummarizing = ref(false)


  // ģ̬��״̬
  
// ======= �½ڱ༭��� =======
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
    await fetch(`/api/books/${bookId}/chapters/` + editingChapter.value.id, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(editingChapter.value)
    })
    closeChapterModal()
    fetchChapters()
  } catch(e) { console.error('�����½�ʧ��', e) }
}

const extractToChapter = async (text: string) => {
    if (!currentChapterId.value) {
      showToast('����ѡ����½�һ���½�')
      return
    }
    const chap = chapters.value.find(c => c.id === currentChapterId.value)
    if (!chap) return

    // �������û������ǰ�����ݽ����޸���ȷ��
    editingChapter.value = {
      ...chap,
      content: (chap.content || '') + '\n\n' + text
    }
    showChapterModal.value = true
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

// �������Թ���
const lorebookList = computed(() => {
  return worldbookEntries.value.filter(e => e.category !== 'character').sort((a,b) => a.priority - b.priority)
})
const characterList = computed(() => {
  return worldbookEntries.value.filter(e => e.category === 'character').sort((a,b) => a.priority - b.priority)
})

// ����״̬
const chatMessages = ref<{role: string, content: string}[]>([
  { role: 'system', content: '���ӳɹ�����������������һ��Զ�ƥ�����ġ������顷�趨��Ϊ��д�顣' }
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
    showToast('????????????څ')
  }

  const saveBookPersona = () => {
    localStorage.setItem(`book_persona_${bookId}`, bookPersona.value)
    showToast('????????????څ')
  }

  const addConstraint = (text: string) => {
    bookPersona.value = bookPersona.value ? bookPersona.value + '\n\n' + text : text
    saveBookPersona()
  }

  const getTier2Title = () => {
    if (rightSidebarTab.value === 'params') return '�鼮ר���趨'

  if (rightSidebarTab.value === 'chapters') return '�½ڴ��'
  if (rightSidebarTab.value === 'summary') return '��������߼���'
  if (rightSidebarTab.value === 'lorebook') return '�����趨 (������)'
  if (rightSidebarTab.value === 'chars') return '��ɫ����'
  return ''
}

// ------ API ���󷽷� ------

const fetchBookData = async () => {
  try {
    const res = await fetch(`/api/books/${bookId}`)
    if (res.ok) {
      const data = await res.json()
      bookTitle.value = data.data.title
    }
  } catch (e) {
    console.error('��ȡ�鼮����ʧ��', e)
  }
}

const addChapter = async () => {
  try {
    const res = await fetch(`/api/books/${bookId}/chapters`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ book_id: Number(bookId), title: '���½�', content: '' })
    })
    const data = await res.json()
    if (data.data) {
      chapters.value.push(data.data)
      currentChapterId.value = data.data.id
    }
  } catch(e) { console.error('�����½�ʧ��', e) }
}

const fetchChapters = async () => {
  const res = await fetch(`/api/books/${bookId}/chapters`)
  const data = await res.json()
  chapters.value = data.data || []
  if (chapters.value.length > 0 && !currentChapterId.value) {
    currentChapterId.value = chapters.value[0].id
  }
}

const fetchWorldbook = async () => {
  try {
    const res = await fetch(`/api/books/${bookId}/worldbook`)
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
      const res = await fetch(`/api/books/${bookId}/summary`)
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
      await fetch(`/api/books/${bookId}/summary`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content: globalSummary.value })
      })
      showToast('ȫ�ֹ��ű���ɹ�')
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
      await fetch(`/api/books/${bookId}/chapters/${chap.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: chap.title,
          content: chap.content,
          snapshot: chap.snapshot
        })
      })
      showToast('�½ڿ��ձ���ɹ�')
    } catch (e) {
      console.error(e)
    }
  }

  const autoGenerateSnapshot = async () => {
    if (chatMessages.value.length < 2) {
      showToast("��ǰ�����¼̫�٣��޷�����ժҪ")
      return
    }
    const { apiUrl, apiKey, modelName } = getApiConfig()
    if (!apiKey) {
      showToast("�������� API Key")
      return
    }
    
    isSummarizing.value = true
    
    // ��װ�����ܽ�������ı�
    const chatText = chatMessages.value
      .filter(m => m.role !== 'system')
      .map(m => `[${m.role}]: ${m.content}`)
      .join('\n\n')

    const summaryPrompt = `����һ����ɫ�����ľ����ܽ����֡���������������µ�������ʷ��������һ�ݾ���ĺ��ľ�����գ�Լ100-200�ּ��ɣ���
Ҫ��
1. ֻ��ע���������״̬���ؼ��¼����³��ֵ�������
2. ���Լ�����������ɻ�����Ҫ���֡�������ı��С�֮��ķϻ���

����ʷ��¼����
${chatText}`

    try {
      const res = await fetch(apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${apiKey}`,
          // Claude ������Header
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
      
      // �Զ�����
      saveChapterSnapshot()
      
    } catch (e) {
      console.error("���ɿ���ʧ��", e)
      showToast("�ܽ�ʧ�ܣ�������������ÿ���̨��Ϣ")
    } finally {
      isSummarizing.value = false
    }
  }

  // �����½��л���������½ڵĿ���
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
    showToast('�����ʺ����ݲ���Ϊ�գ�')
    return
  }
  
  // ȷ������������ȷ
  editingEntry.value.priority = Number(editingEntry.value.priority) || 50
  
  try {
    await fetch(`/api/books/${bookId}/worldbook`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(editingEntry.value)
    })
    closeEntryModal()
    fetchWorldbook()
  } catch (e) {
    showToast('����ʧ��')
  }
}

const deleteEntry = async (id: number) => {
  if (!confirm('ȷ������ɾ�����趨��')) return
  try {
    await fetch(`/api/books/${bookId}/worldbook/${id}`, {
      method: 'DELETE'
    })
    closeEntryModal()
    fetchWorldbook()
  } catch (e) {
    showToast('ɾ��ʧ��')
  }
}

// ------ ������ AI API ���� ------

const scrollToBottom = () => {
  setTimeout(() => {
    if (chatScrollRef.value) {
      chatScrollRef.value.scrollTop = chatScrollRef.value.scrollHeight
    }
  }, 100)
}

const formatMessage = (text: string) => {
  // �Ѷ����ּ� p ��ǩ��������ʾ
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
  let modelName = bookParams.value.currentModel.trim()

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
  // 1. ����ϵͳ�趨
  let prompt = getAiParams().system_prompt + '\n��ǰ�����ǡ�' + bookTitle.value + '����\n\n'
  
  // ע�볤�߼���(ȫ�ֹ���)
  if (globalSummary.value.trim()) {
    prompt += `�����߼��䣺ȫ�ֹ��š�\n${globalSummary.value.trim()}\n\n`
  }
  
  // ע����߼���(�½ڿ���)
  if (activeChapterSnapshot.value.trim()) {
    prompt += `�����߼��䣺��ǰ�½���Ҫ��\n${activeChapterSnapshot.value.trim()}\n\n`
  }

  // 2. ��̬������װ (���󴥡����ͳ�פ�����ȼ�)
  // ��ȡ���м���״̬�Ĵ���
  const activeEntries = worldbookEntries.value.filter(entry => entry.is_active)
  
  const matchedEntries = activeEntries.filter(entry => {
    // ǿ��ȫ�ּ��صĿ�Ƭ���ӹؼ���
    if (entry.load_type === 'always') return true
    return userInput.includes(entry.keyword)
  })

  // �����ȼ���������Խ�����ȼ�Խ��
  matchedEntries.sort((a, b) => b.priority - a.priority)

  if (matchedEntries.length > 0) {
    prompt += `��ע�⣬���ϸ��������º��������趨��\n`
    matchedEntries.forEach(entry => {
      prompt += `${entry.category === 'character' ? '��ɫ' : '�趨'} [${entry.keyword}]��${entry.content}\n`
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

  // 1. ��ȡ���� Key ��ģ������
  const { apiUrl, apiKey, modelName } = getApiConfig()

  if (!apiKey) {
    chatMessages.value.push({ role: 'system', content: `������δ���õ�ǰģ�� ${modelName} �� API Key��������������������д��֤��` })
    isTyping.value = false
    scrollToBottom()
    return
  }

  // 2. ��ȡ���ϵͳ�趨��ǰ����������
  const sysPrompt = buildSystemPrompt(userText)
  const apiMessages = [
    { role: 'system', content: sysPrompt }
  ]

  // // ��������ȡ��ʷ
  const history = chatMessages.value.slice(-6).filter(m => m.role !== 'system').map(m => ({
    role: m.role === 'ai' ? 'assistant' : 'user',
    content: m.content
  }))
  apiMessages.push(...history)

  // 3. ��ʼ��������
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
      throw new Error(`API �����׳��쳣, ״̬��: ${res.status}`)
    }

    const data = await res.json()
    const aiText = data.choices[0].message.content
    chatMessages.value.push({ role: 'ai', content: aiText })
  } catch (err: any) {
    chatMessages.value.push({ role: 'system', content: ` ����ʧ�ܣ�${err.message}` })
  } finally {
    isTyping.value = false
    scrollToBottom()
  }
}

const retryMessage = (index: number) => {
  // �򻯰����ԣ��������¼���˵� user ��һ�仰��Ȼ�����·���
  // ʵ�ʿ�������Ҫ����ϸ�Ŀ���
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

/* ���������� */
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

/* ģ��ѡ���� */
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

/* ҳ���������� */
.workspace-body {
  display: flex;
  flex: 1;
  overflow: hidden;
  position: relative;
}

/* ���������� */
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  max-width: 1000px;
  margin: 0 auto; /* �����Ķ� */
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

/* ������Ϣ��Ƭ */
.message { display: flex; flex-direction: column; gap: 0.4rem; max-width: 85%; }
.message.user { align-self: flex-end; align-items: flex-end; }
.message.system {
  margin: 0 auto;
  opacity: 0.7;
  font-size: 0.85rem;
  max-width: 90%;
  justify-content: center;
}
.message.system .content { padding: 0.8rem 1rem; border-radius: 8px; line-height: 1.6; }
  .message.ai .content { background: transparent; padding: 0; }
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

  /* Modern Modal Styles */
  .modern-modal {
    max-width: 600px;
    width: 90%;
    border-radius: 12px;
    background: var(--surface-bg);
    box-shadow: 0 10px 40px rgba(0,0,0,0.2);
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }
  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.2rem 1.5rem;
    background: rgba(74, 144, 226, 0.05);
    border-bottom: 1px solid var(--border-color);
  }
  .modal-header h2 { margin: 0; font-size: 1.2rem; color: #4A90E2; }
  .modern-modal-body { padding: 1.5rem; }
  .form-row { display: flex; gap: 1rem; }
  .flex-1 { flex: 1; }
  .mt-3 { margin-top: 1.2rem; }
  .modern-input {
    width: 100%;
    padding: 0.8rem 1rem;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--bg-color);
    color: var(--text-color);
    font-size: 0.95rem;
    transition: all 0.2s;
  }
  .modern-input:focus {
    border-color: #4A90E2;
    outline: none;
    box-shadow: 0 0 0 3px rgba(74, 144, 226, 0.1);
  }
  .hint { display: block; color: var(--text-muted); font-size: 0.75rem; margin-top: 4px; }
  .required { color: #e74c3c; }
  .radio-card {
    flex: 1; display: flex; align-items: center; justify-content: center;
    padding: 0.5rem; border: 1px solid var(--border-color); border-radius: 8px; cursor: pointer;
  }
  .switch-label {
    display: flex; align-items: center; gap: 0.6rem; cursor: pointer; font-weight: bold;
  }


/* --- Modern Input & Sidebar Fixes --- */
.chat-input-wrapper {
  position: relative;
  margin: 20px auto;
  max-width: 900px;
  background: var(--surface-bg, #ffffff);
  border: 1px solid var(--border-color, #e0e0e0);
  border-radius: 16px;
  box-shadow: 0 4px 16px rgba(0,0,0,0.05);
  display: flex;
  flex-direction: column;
  padding: 12px;
  transition: border-color 0.3s, box-shadow 0.3s;
}

.chat-input-wrapper:focus-within {
  border-color: #4A90E2;
  box-shadow: 0 4px 20px rgba(74, 144, 226, 0.15);
}

.chat-input-wrapper textarea {
  border: none;
  background: transparent;
  resize: none;
  font-size: 15px;
  line-height: 1.5;
  color: var(--text-color, #333);
  padding: 4px 8px;
  outline: none;
  font-family: inherit;
}

.chat-input-wrapper textarea::placeholder {
  color: #999;
}

.input-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 8px;
  padding-right: 4px;
}

.send-btn {
  background: linear-gradient(135deg, #4A90E2, #357ABD);
  color: white;
  border: none;
  padding: 8px 20px;
  border-radius: 20px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(74, 144, 226, 0.3);
}

.send-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(74, 144, 226, 0.4);
}

.send-btn:active {
  transform: translateY(1px);
}

/* Tier 1 Button Modernization */
.sidebar-tier1 {
  width: 64px;
  background: var(--surface-bg, #fff);
  border-left: 1px solid var(--border-color, #e0e0e0);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 20px;
  gap: 16px;
  box-shadow: -2px 0 10px rgba(0,0,0,0.02);
}

.tier1-btn {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: transparent;
  border: none;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #666;
  transition: all 0.2s;
}

.tier1-btn:hover {
  background: #f5f7fa;
  color: #4A90E2;
}

.tier1-btn.active {
  background: #e3f2fd;
  color: #4A90E2;
}

.tier1-btn .icon {
  font-size: 20px;
  margin-bottom: 2px;
}

.tier1-btn .label {
  font-size: 10px;
  font-weight: 500;
}

</style>


































