<template>
  <div class="home-container">
    <header class="top-nav">
      <div class="nav-left">
        <ThemeSwitch style="margin-right: 10px;" />
        <button class="icon-btn" @click="$emit('toggle-sidebar')">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align: middle;"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg> <span class="hide-on-mobile">设置</span>
        </button>
      </div>
      <h1 class="logo-title hide-on-mobile">我的书架 📚</h1>
      <h1 class="logo-title mobile-only">书架</h1>
      <div class="nav-right">
        <span class="status-badge" :class="apiStatusClass"><span class="status-dot"></span> <span class="hide-on-mobile">{{ apiMessage }}</span></span>
      </div>
    </header>
    
    <main class="bookshelf">
      <!-- 空状态 -->
      <div v-if="books.length === 0" class="empty-state">
        <div class="empty-icon">📖</div>
        <h2>还没有任何作品</h2>
        <p>开启你的第一篇 AI 辅助创作吧</p>
        <button class="primary-btn new-book-btn" @click="showCreateModal = true">+ 新建小说</button>
      </div>

      <!-- 书籍列表 -->
      <div class="book-grid" v-else>
        
        
        <div 
          class="book-card" 
          v-for="book in books" 
          :key="book.id"
          @click="openWorkspace(book.id)"
        >
          <div class="book-cover">
            <!-- 封面图占位 -->
            <span class="cover-text">{{ book.title.charAt(0) }}</span>
          </div>
          <div class="book-info">
            <div class="book-header-row">
              <h3 class="book-title">{{ book.title }}</h3>
              <button class="delete-btn" @click.stop="deleteBook(book.id)" title="移至回收站"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg></button>
            </div>
            <p class="book-summary">{{ book.summary }}</p>
            <small class="book-meta">最后更新: <br/> {{ book.last_updated }}</small>
                    </div>
        </div>
        
        <!-- 新建书籍卡片挪到末尾 -->
        <div class="book-card create-card" @click="showCreateModal = true">   
          <div class="add-icon">+</div>
          <p>新建作品</p>
        </div>
      </div>
    </main>

    <!-- 新建书籍模态框 -->
    <div class="modal-overlay" v-if="showCreateModal" @click.self="closeCreateModal">
      <div class="modal-content">
        <h2>✨ 创建新作品</h2>
        <div class="form-group">
          <label>小说书名</label>
          <input type="text" v-model="newBookForm.title" placeholder="输入炫酷的书名..." ref="titleInput" @keyup.enter="createNewBook" />
        </div>
        <div class="form-group">
          <label>作品简介 (可选)</label>
          <textarea v-model="newBookForm.summary" placeholder="简要描述一下你的故事..." rows="3"></textarea>
        </div>
        <div class="modal-actions">
          <button class="cancel-btn" @click="closeCreateModal">取消</button>
          <button class="primary-btn sm-btn" @click="createNewBook">确认创建</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const books = ref<any[]>([])
const apiMessage = ref('连接中...')
const showCreateModal = ref(false)
const newBookForm = ref({
  title: '',
  summary: ''
})

const closeCreateModal = () => {
  showCreateModal.value = false
  newBookForm.value.title = ''
  newBookForm.value.summary = ''
}

const apiStatusClass = computed(() => {
  if (apiMessage.value.includes('成功') || apiMessage.value.includes('已连接')) return 'success'
  if (apiMessage.value.includes('连接中')) return 'warning'
  return 'error'
})

const fetchBooks = async () => {
  try {
    const res = await fetch('/api/books')
    const data = await res.json()
    books.value = data.data || []
    apiMessage.value = '已连接'
  } catch (err) {
    apiMessage.value = '未连接'
  }
}

const openWorkspace = (id: number) => {
  router.push(`/workspace/${id}`)
}

const createNewBook = async () => {
  if (!newBookForm.value.title.trim()) {
    alert('书名不能为空哦！')
    return
  }
  
  try {
    const res = await fetch('/api/books', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title: newBookForm.value.title.trim(),
        summary: newBookForm.value.summary.trim()
      })
    })
    
    if (res.ok) {
      await fetchBooks() // 重新获取列表
      closeCreateModal()
    }
  } catch(e) {
    alert('创建失败，请检查后端状态')
  }
}

const deleteBook = async (id: number) => {
  if(!confirm('确定要将这本小说移至回收站吗？可以在设置中恢复。')) return
  try {
    const res = await fetch(`/api/books/${id}`, {
      method: 'DELETE'
    })
    if(res.ok) {
      await fetchBooks()
    } else {
      alert('移至回收站失败')
    }
  } catch(e) {
    alert('请求失败')
  }
}

onMounted(() => {
  fetchBooks()
})
</script>

<style scoped>
.home-container {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.nav-left { display: flex; align-items: center; }

.top-nav {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem 2rem;
  border-bottom: 1px solid var(--border-color);
  background-color: var(--surface-bg);
  box-shadow: 0 2px 10px rgba(0,0,0,0.02);
}

.logo-title {
  font-size: 1.5rem;
  font-weight: 600;
  margin: 0;
  background: linear-gradient(135deg, #4A90E2, #8E54E9);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.icon-btn {
  background: transparent;
  border: 1px solid var(--border-color);
  color: var(--text-color);
  padding: 0.5rem 1rem;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.95rem;
  transition: all 0.2s;
  box-shadow: 0 2px 4px rgba(0,0,0,0.02);
}

.icon-btn:hover {
  background: var(--hover-bg);
  transform: translateY(-1px);
}

.status-badge {
  font-size: 0.85rem;
  padding: 0.3rem 0.8rem;
  border-radius: 20px;
  font-weight: 500;
}
.status-badge.success {
  background: rgba(46, 204, 113, 0.1);
  color: #27ae60;
}
.status-badge.warning {
  background: rgba(241, 196, 15, 0.1);
  color: #f39c12;
}
.status-badge.error {
  background: rgba(231, 76, 60, 0.1);
  color: #c0392b;
}

.bookshelf {
  flex: 1;
  padding: 2.5rem;
  overflow-y: auto;
}

.book-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 2rem;
}

.book-card {
  background: var(--surface-bg);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  display: flex;
  flex-direction: column;
}

.book-card:hover {
  transform: translateY(-6px);
  box-shadow: 0 12px 24px rgba(0,0,0,0.08);
  border-color: #4A90E2;
}

.create-card {
  border: 2px dashed var(--border-color);
  background: transparent;
  align-items: center;
  justify-content: center;
  min-height: 280px;
  color: var(--text-muted);
}
.create-card:hover { border-color: #4A90E2; color: #4A90E2; }
.create-card .add-icon { font-size: 3rem; margin-bottom: 0.5rem; font-weight: 300; }

.book-cover {
  height: 140px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
}
.dark .book-cover { background: linear-gradient(135deg, #2c3e50 0%, #3498db 100%); }

.cover-text {
  font-size: 3rem;
  font-weight: bold;
  opacity: 0.3;
}

.book-info {
  padding: 1.2rem;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.book-header-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 0.5rem;
}

.book-title {
  margin: 0;
  font-size: 1.1rem;
  color: var(--text-color);
  flex: 1;
}

.delete-btn {
  background: none;
  border: none;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s;
  padding: 0 0 0 5px;
}
.book-card:hover .delete-btn {
  opacity: 0.6;
}
.delete-btn:hover {
  opacity: 1 !important;
  transform: scale(1.1);
}

.book-summary {
  margin: 0;
  font-size: 0.85rem;
  color: var(--text-muted);
  flex: 1;
  line-height: 1.4;
}

.book-meta {
  margin-top: 1rem;
  font-size: 0.75rem;
  color: var(--text-muted);
  opacity: 0.7;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 60vh;
  color: var(--text-muted);
}
.empty-icon { font-size: 4rem; margin-bottom: 1rem; opacity: 0.8; }
.empty-state h2 { margin: 0 0 0.5rem 0; color: var(--text-color); }

.primary-btn {
  background: linear-gradient(135deg, #4A90E2, #357ABD);
  color: white;
  border: none;
  padding: 0.8rem 1.8rem;
  font-size: 1rem;
  border-radius: 8px;
  cursor: pointer;
  margin-top: 1.5rem;
  box-shadow: 0 4px 12px rgba(74, 144, 226, 0.3);
  transition: all 0.2s;
}
.primary-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(74, 144, 226, 0.4);
}

/* Modal Styles */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(4px);
  z-index: 999;
  display: flex;
  align-items: center;
  justify-content: center;
  animation: fadeIn 0.2s ease-out;
}

.modal-content {
  background: var(--surface-bg);
  width: 90%;
  max-width: 460px;
  border-radius: 12px;
  padding: 2rem;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.2);
  transform: translateY(0);
  animation: slideUp 0.3s cubic-bezier(0.175, 0.885, 0.32, 1.275);
}

.modal-content h2 {
  margin: 0 0 1.5rem 0;
  font-size: 1.3rem;
  color: var(--text-color);
}

.form-group {
  margin-bottom: 1.2rem;
  display: flex;
  flex-direction: column;
}

.form-group label {
  font-size: 0.9rem;
  color: var(--text-muted);
  margin-bottom: 0.5rem;
}

.form-group input, 
.form-group textarea {
  width: 100%;
  padding: 0.8rem 1rem;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: var(--bg-color);
  color: var(--text-color);
  font-size: 1rem;
  transition: all 0.2s;
  box-sizing: border-box;
}

.form-group input:focus, 
.form-group textarea:focus {
  border-color: #4A90E2;
  box-shadow: 0 0 0 3px rgba(74, 144, 226, 0.1);
  outline: none;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

.cancel-btn {
  background: transparent;
  border: 1px solid var(--border-color);
  color: var(--text-color);
  padding: 0.6rem 1.2rem;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 0.95rem;
}

.cancel-btn:hover {
  background: var(--hover-bg);
}

.sm-btn {
  margin-top: 0;
  padding: 0.6rem 1.5rem;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

@keyframes slideUp {
  from { opacity: 0; transform: translateY(20px) scale(0.95); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

.status-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 4px;
}
.status-badge.success .status-dot { background-color: #27ae60; box-shadow: 0 0 5px #27ae60; }
.status-badge.warning .status-dot { background-color: #f39c12; box-shadow: 0 0 5px #f39c12; }
.status-badge.error .status-dot { background-color: #c0392b; box-shadow: 0 0 5px #c0392b; }

.mobile-only { display: none; }

@media (max-width: 768px) {
  .top-nav { padding: 1rem; }
  .hide-on-mobile { display: none !important; }
  .mobile-only { display: block !important; }
  .status-badge { padding: 0.4rem; border-radius: 50%; width: 28px; height: 28px; display: flex; align-items: center; justify-content: center; }
  .status-badge .status-dot { margin: 0; width: 12px; height: 12px; }
  
  .book-grid { gap: 0.8rem; grid-template-columns: repeat(2, 1fr); padding-bottom: 20px; }
    .book-card { min-height: 180px; }
    .create-card { min-height: 180px; }
    .book-cover { height: 90px; }
    .book-title { font-size: 1rem; }
    .book-info { padding: 0.8rem; }
    .book-summary { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
    .book-meta { margin-top: 0.5rem; font-size: 0.7rem; }
  .bookshelf { padding: 1rem; }
  .logo-title { font-size: 1.2rem; }
}
</style>
