<template>
  <div class="home-container">
    <main class="min-h-screen flex flex-col" style="font-family: var(--font-family-default); font-size: var(--body-base-font-size, 13px); line-height: var(--body-base-line-height, 20px);">

      <!-- 顶部栏 -->
      <header class="flex items-center justify-between gap-4 px-4 sm:px-6 h-14 shrink-0" style="border-bottom: 1px solid var(--border-neutral-l1); background: var(--bg-base-default);">

        <!-- 左：主题切换 + 设置 -->
        <div class="flex items-center gap-3 shrink-0">
          <ThemeSwitch style="margin-right: 0;" />
          <button type="button" class="ds-btn ds-btn--secondary ds-btn--icon" aria-label="打开设置" @click="$emit('toggle-sidebar')">
            <img src="/assets/icons/gear.svg" width="16" height="16" alt="设置" class="icon">
          </button>
        </div>

        <!-- 中：渐变文字 Logo -->
        <h1 class="select-none min-w-0 truncate"
          style="font-size: var(--heading-sm-font-size, 16px); line-height: var(--heading-sm-line-height, 24px); font-weight: 600; background: linear-gradient(135deg, var(--bg-brand), var(--status-success-hover, #5ed4ad)); -webkit-background-clip: text; background-clip: text; color: transparent; -webkit-text-fill-color: transparent;">
          我的书架
        </h1>

        <!-- 右：API 状态徽章 -->
        <span class="ds-tag shrink-0" :class="apiStatusClass">
          <span style="width: 6px; height: 6px; border-radius: 50%; background: currentColor; display: inline-block; margin-right: 6px;"></span>{{ apiMessage }}
        </span>
      </header>

      <!-- 书架主体 -->
      <section class="flex-1 px-4 sm:px-6 py-6" style="overflow-y: auto; min-height: 0;">
        <!-- 空状态 -->
        <div v-if="books.length === 0" class="empty-state" style="display: flex; flex-direction: column; align-items: center; justify-content: center; height: 60vh; gap: var(--spacer-12);">
          <span data-icon style="width: 56px; height: 56px; -webkit-mask: url('/assets/icons/scroll-text.svg') center/contain no-repeat; mask: url('/assets/icons/scroll-text.svg') center/contain no-repeat; color: var(--text-tertiary);"></span>
          <h2 style="margin: 0; font-size: var(--heading-sm-font-size, 16px); color: var(--text-default);">还没有任何作品</h2>
          <p style="margin: 0; font-size: var(--body-sm-font-size, 11px); color: var(--text-tertiary);">开启你的第一篇 AI 辅助创作吧</p>
          <button type="button" class="ds-btn ds-btn--brand" @click="showCreateModal = true">
            <img src="/assets/icons/plus.0c0c0d.svg" width="14" height="14" alt="" class="icon">新建小说
          </button>
        </div>

        <!-- 书籍列表 -->
        <div v-else class="book-grid ds-stagger">

          <article v-for="book in books" :key="book.id"
            class="group ds-card relative flex flex-col overflow-hidden cursor-pointer transition-all duration-200 hover:-translate-y-1.5 hover:shadow-[0_16px_40px_rgba(0,0,0,0.35)] hover:[border-color:var(--border-brand)]"
            style="padding: 0;" @click="openWorkspace(book.id)">
            <div class="flex items-center justify-center shrink-0 book-cover"
              style="background: linear-gradient(135deg, var(--bg-base-secondary), var(--bg-overlay-l1)); border-bottom: 1px solid var(--border-neutral-l1);">
              <span class="select-none leading-none" style="font-size: 2.4rem; font-weight: 600; color: var(--text-secondary); opacity: 0.55;">{{ book.title.charAt(0) }}</span>
            </div>
            <div class="flex flex-col gap-1.5 p-3">
              <div class="flex items-start justify-between gap-2">
                <h3 class="min-w-0 truncate" style="font-size: var(--body-base-font-size, 13px); font-weight: 600; color: var(--text-default);">{{ book.title }}</h3>
                <button type="button" :aria-label="`删除 ${book.title}`"
                  class="shrink-0 flex items-center justify-center w-6 h-6 rounded cursor-pointer opacity-0 group-hover:opacity-100 transition-opacity duration-150 hover:bg-[color:var(--status-error-surface-l1)]"
                  style="color: var(--status-error-default); border-radius: var(--radius-4);" @click.stop="deleteBook(book.id)">
                  <img src="/assets/icons/x.svg" width="14" height="14" alt="">
                </button>
              </div>
              <p class="line-clamp-2" style="font-size: var(--body-sm-font-size, 11px); line-height: var(--body-sm-line-height, 16px); color: var(--text-secondary);">{{ book.summary }}</p>
              <p class="mt-1" style="font-size: var(--body-xs-font-size, 10px); color: var(--text-tertiary);">最后更新: {{ book.last_updated }}</p>
            </div>
          </article>

          <!-- 新建卡片 -->
          <button type="button"
            class="group flex flex-col items-center justify-center gap-3 cursor-pointer border border-dashed transition-all duration-200 hover:-translate-y-1.5 hover:[border-color:var(--border-brand)] hover:bg-[color:var(--bg-overlay-l2)]"
            style="border-radius: var(--radius-8); min-height: 190px; border-color: var(--border-neutral-l2); background: var(--bg-overlay-l1); color: var(--text-secondary);" @click="showCreateModal = true">
            <span class="select-none leading-none" style="font-size: 2.4rem; font-weight: 600; color: var(--text-secondary); opacity: 0.7;">+</span>
            <span style="font-size: var(--body-base-font-size, 13px); font-weight: 500;">新建作品</span>
          </button>

        </div>
      </section>
    </main>

    <!-- 新建书籍弹窗 -->
    <div v-if="showCreateModal" class="fixed inset-0 z-[60] overflow-y-auto" style="background: rgba(0, 0, 0, 0.5);" @click.self="closeCreateModal">
      <div class="flex min-h-full items-center justify-center p-4 sm:p-6">
        <div class="ds-dialog w-full" style="max-width: 460px;">
          <div class="ds-dialog__head">
            <span class="ds-dialog__title">创建新作品</span>
            <button type="button" class="ds-dialog__close" aria-label="关闭弹窗" @click="closeCreateModal">
              <img src="/assets/icons/x.svg" width="14" height="14" alt="关闭" class="icon">
            </button>
          </div>
          <div class="ds-dialog__body">
            <div class="flex flex-col gap-4">
              <div class="flex flex-col gap-2">
                <label for="new-book-title" style="font-size: var(--body-sm-font-size, 11px); font-weight: 500; color: var(--text-default);">书名</label>
                <div class="ds-input"><input id="new-book-title" v-model="newBookForm.title" placeholder="输入书名，按 Enter 快速创建" @keyup.enter="createNewBook" ref="titleInput"></div>
              </div>
              <div class="flex flex-col gap-2">
                <label for="new-book-desc" style="font-size: var(--body-sm-font-size, 11px); font-weight: 500; color: var(--text-default);">简介</label>
                <textarea id="new-book-desc" class="ds-textarea" rows="3" placeholder="一句话介绍你的新作品" style="min-height: 72px;" v-model="newBookForm.summary"></textarea>
              </div>
            </div>
          </div>
          <div class="ds-dialog__foot">
            <button type="button" class="ds-btn ds-btn--secondary" @click="closeCreateModal">取消</button>
            <button type="button" class="ds-btn ds-btn--brand" @click="createNewBook">
              <img src="/assets/icons/plus.0c0c0d.svg" width="14" height="14" alt="" class="icon">确认创建
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import ThemeSwitch from '../components/ThemeSwitch.vue'

const router = useRouter()
const books = ref<any[]>([])
const apiMessage = ref('连接中...')
const showCreateModal = ref(false)
const newBookForm = ref({
  title: '',
  summary: ''
})

const apiStatusClass = computed(() => {
  if (apiMessage.value.includes('成功') || apiMessage.value.includes('已连接')) return 'ds-tag--success'
  if (apiMessage.value.includes('连接中')) return 'ds-tag--warning'
  return 'ds-tag--danger'
})

const fetchBooks = async () => {
  try {
    const res = await fetch('/api/books')
    if (!res.ok) throw new Error('bad status')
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

const closeCreateModal = () => {
  showCreateModal.value = false
  newBookForm.value.title = ''
  newBookForm.value.summary = ''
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
      await fetchBooks()
      closeCreateModal()
    }
  } catch (e) {
    alert('创建失败，请检查后端状态')
  }
}

const deleteBook = async (id: number) => {
  if (!confirm('确定要将这本小说移至回收站吗？可以在设置中恢复。')) return
  try {
    const res = await fetch(`/api/books/${id}`, { method: 'DELETE' })
    if (res.ok) {
      await fetchBooks()
    } else {
      alert('移至回收站失败')
    }
  } catch (e) {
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

/* 书架网格：手机 2 列，桌面自适应 */
.book-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--spacer-12);
}
.book-cover {
  height: 110px;
}
@media (min-width: 768px) {
  .book-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--spacer-16); }
  .book-cover { height: 140px; }
}
@media (min-width: 1200px) {
  .book-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}

/* ── 视觉打磨：书籍卡片更柔和的大圆角 + 按压反馈 ── */
.book-grid > article.ds-card {
  border-radius: var(--radius-12);
  transition: transform var(--transition-base), box-shadow var(--transition-base), border-color var(--transition-base);
}
.book-grid > article.ds-card:active {
  transform: translateY(-2px) scale(0.975);
  border-color: var(--border-brand);
}
.book-cover {
  position: relative;
  overflow: hidden;
}
.book-cover::after {
  content: "";
  position: absolute; inset: 0;
  background: radial-gradient(120% 80% at 50% 0%, rgba(255, 255, 255, 0.06), transparent 70%);
  pointer-events: none;
}
/* 卡片右上角删除按钮：更圆润的反馈 */
.book-grid > article.ds-card button { border-radius: var(--radius-full) !important; }
</style>
