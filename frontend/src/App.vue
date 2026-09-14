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
        
        <h2 v-else-if="currentMenu === 'server'">服务器设置</h2>
        <h2 v-else-if="currentMenu === 'data'">数据管理</h2>
        <h2 v-else-if="currentMenu === 'repo'">全局仓库</h2>
        <h2 v-else-if="currentMenu === 'exportConfig'">导出设置</h2>
        <button class="close-btn" v-if="currentMenu === 'main'" @click="toggleSidebar" aria-label="关闭设置">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18"/><line x1="18" y1="6" x2="6" y2="18"/></svg>
        </button>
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
          <button class="menu-item" @click="currentMenu = 'server'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2" width="20" height="8" rx="2" ry="2"/><rect x="2" y="14" width="20" height="8" rx="2" ry="2"/><line x1="6" y1="6" x2="6.01" y2="6"/><line x1="6" y1="18" x2="6.01" y2="18"/></svg></span>
            <span class="text">服务器设置</span>
            <span class="arrow">></span>
          </button>
          <button class="menu-item" @click="currentMenu = 'data'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/></svg></span>
            <span class="text">本地数据管理</span>
            <span class="arrow">></span>
          </button>

          <button class="menu-item" @click="currentMenu='repo'; loadAllRepos()">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="16 3 21 3 21 8"/><line x1="4" y1="20" x2="21" y2="3"/><polyline points="21 16 21 21 16 21"/><line x1="15" y1="15" x2="21" y2="21"/><line x1="4" y1="4" x2="9" y2="9"/></svg></span>
            <span class="text">全局设定仓库</span>
            <span class="arrow">></span>
          </button>

          <button class="menu-item" @click="currentMenu = 'exportConfig'">
            <span class="icon"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg></span>
            <span class="text">TXT 导出设置</span>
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

          <div class="key-group" style="margin-bottom:15px; padding:10px; border-radius:6px; border:1px solid var(--primary-color); background: var(--bg-brand-popup);">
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
                  <span v-if="provider.apiKey" style="color:var(--status-success-default); margin-left:6px;">✓ Key 已设</span>
                  <span v-else style="color:var(--status-error-default); margin-left:6px;">未设置 Key</span>
                </span>
              </div>
              <div style="display:flex; gap:6px; flex-wrap:wrap;">
                <button class="outline-btn-sm" @click="openProviderModal(provider)" style="flex:1; min-width:60px; padding:5px 10px; border:1px solid var(--border-color); background:transparent; color:var(--text-color); border-radius:4px; cursor:pointer; font-size:12px;">编辑 Key / 模型</button>
                <button v-if="!provider.builtIn" class="outline-btn-sm" @click="removeProvider(provider.id)" style="padding:5px 10px; border:1px solid var(--status-error-default); background:transparent; color:var(--status-error-default); border-radius:4px; cursor:pointer; font-size:12px;">删除</button>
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

          <!-- 云端同步：独立组件，用同一串密钥在多台设备间共用一份 API 配置 -->
          <div class="sync-card">
            <div class="sync-card__head">
              <span class="sync-card__title">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 10h-1.26A8 8 0 1 0 9 20h9a5 5 0 0 0 0-10z"/></svg>
                云端同步
              </span>
              <span class="sync-card__badge" :class="isCryptoAvailable ? 'is-safe' : 'is-warn'">
                {{ isCryptoAvailable ? '端到端加密' : '需 HTTPS' }}
              </span>
            </div>
            <p class="sync-card__desc">
              用同一串同步密钥，在别的设备点「从云端拉取」，即可拿到全部供应商与 API Key，不用重新配置。
              配置在本地加密后才上传，服务器只保存密文，看不到你的 Key。
            </p>
            <div class="sync-card__field">
              <input
                v-model="syncKey"
                :type="showSyncKey ? 'text' : 'password'"
                placeholder="同步密钥（自定义，建议 16 位以上）"
                autocomplete="off"
                autocapitalize="off"
                spellcheck="false"
                @keyup.enter="pullVault"
              />
              <button type="button" class="sync-card__eye" :title="showSyncKey ? '隐藏密钥' : '显示密钥'" @click="showSyncKey = !showSyncKey">
                <svg v-if="showSyncKey" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>
                <svg v-else width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
              </button>
            </div>
            <div class="sync-card__actions">
              <button type="button" class="sync-btn sync-btn--primary" :disabled="syncBusy" @click="pushVault">
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5"/><polyline points="5 12 12 5 19 12"/></svg>
                上传到云端
              </button>
              <button type="button" class="sync-btn" :disabled="syncBusy" @click="pullVault">
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><polyline points="19 12 12 19 5 12"/></svg>
                从云端拉取
              </button>
              <button type="button" class="sync-btn sync-btn--ghost" :disabled="syncBusy" @click="generateSyncKey">生成随机密钥</button>
            </div>
            <p v-if="syncStatus" class="sync-card__status" :class="'is-' + syncStatusType">{{ syncStatus }}</p>
            <p v-else-if="syncLastAt" class="sync-card__status is-info">云端配置最后更新：{{ formatSyncTime(syncLastAt) }}</p>
          </div>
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
                <button v-if="editingProvider!.apiKey" @click="editingProvider!.apiKey = ''" style="padding:0 10px; border:none; border-radius:4px; background:var(--status-error-default); color:var(--text-onbrand); font-size:12px; cursor:pointer;">清除</button>
              </div>
            </div>

            <div class="key-group">
              <label>可用模型列表</label>
              <div v-for="(m, idx) in editingProvider?.models" :key="idx" style="display:flex; align-items:center; gap:6px; margin-bottom:4px;">
                <span style="flex:1; font-size:13px;">{{ m.name }} (<code style="background:var(--hover-bg); padding:1px 4px; border-radius:3px; font-size:12px;">{{ m.value }}</code>)</span>
                <button @click="removeModelFromEditingProvider(idx)" :aria-label="`移除模型 ${m.name}`" class="model-remove-btn">
                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18"/><line x1="18" y1="6" x2="6" y2="18"/></svg>
                </button>
              </div>
              <div style="display:flex; gap:6px; margin-top:6px;">
                <input v-model="newModelDraft.name" placeholder="模型名（如 GPT-4o）" style="flex:2; padding:0.4rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:4px; font-size:12px;" />
                <input v-model="newModelDraft.value" placeholder="模型ID（如 gpt-4o）" style="flex:2; padding:0.4rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:4px; font-size:12px;" />
                <button @click="addModelToEditingProvider" style="padding:0.4rem 0.8rem; border:1px solid var(--primary-color); background:var(--primary-color); color:var(--text-onbrand); border-radius:4px; cursor:pointer; font-size:12px;">添加</button>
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
                <button class="outline-btn" style="padding: 4px 8px; font-size: 12px; width: auto; color: var(--status-error-default); border-color: var(--status-error-default);" @click="hardDeleteBook(book.id)">彻底删除</button>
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

        <!-- 服务器设置 -->
        <section v-else-if="currentMenu === 'server'" class="settings-section animate-slide-in">
          <h3>服务器地址</h3>
          <div class="key-group">
            <label>你的服务器地址（手机 App 必填；网页版请留空）</label>
            <input v-model="serverUrl" type="text" placeholder="http://你的服务器IP:5173" @change="saveServerUrl" style="width:100%; padding:0.6rem; border:1px solid var(--border-color); background:var(--bg-color); color:var(--text-color); border-radius:6px; box-sizing:border-box;" />
            <p style="font-size:11px; color:var(--text-muted); margin:6px 0 0; line-height:1.5;">App 版连接到你自己部署的服务器，改完保存后立即生效。<br>网页版部署在服务器上，请保持留空（自动使用当前网站）。</p>
          </div>
          <button class="save-btn" @click="saveServerUrl">保存服务器地址</button>
        </section>

        <!-- 其他操作 -->
        <section v-else-if="currentMenu === 'data'" class="settings-section animate-slide-in">
          <h3>数据管理</h3>
          <button class="outline-btn" @click="exportData" :disabled="isExporting">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v12"/><polyline points="7 10 12 15 17 10"/><line x1="3" y1="21" x2="21" y2="21"/></svg>
            <span>{{ isExporting ? '导出中...' : '导出全部数据 (.zip)' }}</span>
          </button>
          <div style="position: relative; margin-top: 0.5rem;">
            <input type="file" ref="fileInput" accept=".zip" style="display: none" @change="importData" />
            <button class="outline-btn" @click="triggerFileInput" :disabled="isImporting">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21V9"/><polyline points="7 14 12 9 17 14"/><line x1="3" y1="3" x2="21" y2="3"/></svg>
              <span>{{ isImporting ? '导入中...' : '导入数据' }}</span>
            </button>
          </div>
          <p style="font-size: 12px; color: var(--text-muted); margin-top: 10px;">注意：导入数据会覆盖当前系统中的所有小说和设定，请谨慎操作。</p>
        </section>

        <!-- 全局设定仓库 -->
        <section v-else-if="currentMenu === 'repo'" class="settings-section animate-slide-in">
          <div class="sub-tab-bar" style="margin-bottom:1rem;">
            <button class="sub-tab-btn" :class="{ active: repoSubTab === 'presets' }" @click="repoSubTab = 'presets'">设定预设</button>
            <button class="sub-tab-btn" :class="{ active: repoSubTab === 'mods' }" @click="repoSubTab = 'mods'">MOD 仓库</button>
            <button class="sub-tab-btn" :class="{ active: repoSubTab === 'skills' }" @click="repoSubTab = 'skills'">技能卡仓库</button>
          </div>

          <!-- 设定预设仓库 -->
          <div v-if="repoSubTab === 'presets'">
            <div v-if="editingPreset && !editingPreset.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:2px solid var(--primary-color); border-radius:8px;">
              <div style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingPreset.keyword" class="edit-input" placeholder="词条名" style="padding:6px;" />
                <select v-model="editingPreset.category" class="mini-select" style="width:100%;">
                  <option value="character">角色</option>
                  <option value="location">地点</option>
                  <option value="lore">设定</option>
                  <option value="item">道具</option>
                  <option value="logic">逻辑</option>
                  <option value="style">风格</option>
                </select>
                <input v-model="editingPreset.extra_keys" class="edit-input" placeholder="额外触发关键词（逗号分隔）" style="padding:6px;" />
                <textarea v-model="editingPreset.content" rows="4" class="edit-input" placeholder="内容" style="padding:6px;"></textarea>
                <input v-model.number="editingPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="savePreset">创建</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingPreset = null">取消</button>
                </div>
              </div>
            </div>
            <div v-for="p in globalPresetList" :key="p.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:1px solid var(--border-color); border-radius:8px;">
              <div v-if="editingPreset && editingPreset.id === p.id" style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingPreset.keyword" class="edit-input" placeholder="词条名" style="padding:6px;" />
                <select v-model="editingPreset.category" class="mini-select" style="width:100%;">
                  <option value="character">角色</option>
                  <option value="location">地点</option>
                  <option value="lore">设定</option>
                  <option value="item">道具</option>
                  <option value="logic">逻辑</option>
                  <option value="style">风格</option>
                </select>
                <input v-model="editingPreset.extra_keys" class="edit-input" placeholder="额外触发关键词（逗号分隔）" style="padding:6px;" />
                <textarea v-model="editingPreset.content" rows="4" class="edit-input" placeholder="内容" style="padding:6px;"></textarea>
                <input v-model.number="editingPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="savePreset">保存</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingPreset = null">取消</button>
                </div>
              </div>
              <div v-else>
                <div style="display:flex;justify-content:space-between;align-items:center;">
                  <span style="font-weight:bold;font-size:13px;">[{{ categoryLabel(p.category) }}] {{ p.keyword }}</span>
                  <div style="display:flex;gap:6px;">
                    <button class="icon-btn sm" style="font-size:12px;padding:2px 8px;" @click="startEditPreset(p)">编辑</button>
                    <button style="color:var(--status-error-active);background:none;border:none;cursor:pointer;font-size:12px;" @click="deletePreset(p.id)">删除</button>
                  </div>
                </div>
                <div style="font-size:11px;color:var(--text-muted);margin-top:4px;white-space:pre-wrap;max-height:80px;overflow:hidden;">{{ p.content?.slice(0, 150) || '(无内容)' }}</div>
              </div>
            </div>
            <button class="add-item-btn" @click="createPreset">+ 新建预设条目</button>
          </div>

          <!-- MOD 仓库 -->
          <div v-if="repoSubTab === 'mods'">
            <div v-if="editingModPreset && !editingModPreset.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:2px solid var(--primary-color); border-radius:8px;">
              <div style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingModPreset.name" class="edit-input" placeholder="名称" style="padding:6px;" />
                <textarea v-model="editingModPreset.description" rows="2" class="edit-input" placeholder="描述" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.system_override" rows="4" class="edit-input" placeholder="System Prompt 覆写" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.banned_words" rows="2" class="edit-input" placeholder="违禁词" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.examples" rows="4" class="edit-input" placeholder="Few-Shot 示例" style="padding:6px;"></textarea>
                <input v-model="editingModPreset.sensory_override" class="edit-input" placeholder="感官覆写" style="padding:6px;" />
                <input v-model="editingModPreset.director_hints" class="edit-input" placeholder="导演提示" style="padding:6px;" />
                <input v-model.number="editingModPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="saveModPreset">创建</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingModPreset = null">取消</button>
                </div>
              </div>
            </div>
            <div v-for="m in modPresetList" :key="m.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:1px solid var(--border-color); border-radius:8px;">
              <div v-if="editingModPreset && editingModPreset.id === m.id" style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingModPreset.name" class="edit-input" placeholder="名称" style="padding:6px;" />
                <textarea v-model="editingModPreset.description" rows="2" class="edit-input" placeholder="描述" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.system_override" rows="4" class="edit-input" placeholder="System Prompt 覆写" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.banned_words" rows="2" class="edit-input" placeholder="违禁词" style="padding:6px;"></textarea>
                <textarea v-model="editingModPreset.examples" rows="4" class="edit-input" placeholder="Few-Shot 示例" style="padding:6px;"></textarea>
                <input v-model="editingModPreset.sensory_override" class="edit-input" placeholder="感官覆写" style="padding:6px;" />
                <input v-model="editingModPreset.director_hints" class="edit-input" placeholder="导演提示" style="padding:6px;" />
                <input v-model.number="editingModPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="saveModPreset">保存</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingModPreset = null">取消</button>
                </div>
              </div>
              <div v-else>
                <div style="display:flex;justify-content:space-between;align-items:center;">
                  <span style="font-weight:bold;font-size:13px;">{{ m.name }}</span>
                  <div style="display:flex;gap:6px;">
                    <button class="icon-btn sm" style="font-size:12px;padding:2px 8px;" @click="startEditModPreset(m)">编辑</button>
                    <button style="color:var(--status-error-active);background:none;border:none;cursor:pointer;font-size:12px;" @click="deleteModPreset(m.id)">删除</button>
                  </div>
                </div>
                <div style="font-size:11px;color:var(--text-muted);margin-top:4px;">{{ m.description || '无描述' }}</div>
              </div>
            </div>
            <button class="add-item-btn" @click="createModPreset">+ 新建 MOD 预设</button>
          </div>

          <!-- 技能卡仓库 -->
          <div v-if="repoSubTab === 'skills'">
            <div v-if="editingSkillPreset && !editingSkillPreset.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:2px solid var(--primary-color); border-radius:8px;">
              <div style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingSkillPreset.name" class="edit-input" placeholder="名称" style="padding:6px;" />
                <input v-model="editingSkillPreset.description" class="edit-input" placeholder="触发词" style="padding:6px;" />
                <textarea v-model="editingSkillPreset.content" rows="5" class="edit-input" placeholder="内容" style="padding:6px;"></textarea>
                <input v-model.number="editingSkillPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="saveSkillPreset">创建</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingSkillPreset = null">取消</button>
                </div>
              </div>
            </div>
            <div v-for="s in skillPresetList" :key="s.id" class="repo-item" style="margin-bottom:10px; padding:10px; border:1px solid var(--border-color); border-radius:8px;">
              <div v-if="editingSkillPreset && editingSkillPreset.id === s.id" style="display:flex;flex-direction:column;gap:8px;">
                <input v-model="editingSkillPreset.name" class="edit-input" placeholder="名称" style="padding:6px;" />
                <input v-model="editingSkillPreset.description" class="edit-input" placeholder="触发词" style="padding:6px;" />
                <textarea v-model="editingSkillPreset.content" rows="5" class="edit-input" placeholder="内容" style="padding:6px;"></textarea>
                <input v-model.number="editingSkillPreset.priority" type="number" class="edit-input" placeholder="优先级" style="padding:6px; width:80px;" />
                <div style="display:flex;gap:6px;">
                  <button class="save-btn" style="padding:4px 12px;font-size:12px;" @click="saveSkillPreset">保存</button>
                  <button style="background:var(--border-color);border:none;padding:4px 12px;border-radius:4px;cursor:pointer;font-size:12px;" @click="editingSkillPreset = null">取消</button>
                </div>
              </div>
              <div v-else>
                <div style="display:flex;justify-content:space-between;align-items:center;">
                  <span style="font-weight:bold;font-size:13px;">{{ s.name }}</span>
                  <div style="display:flex;gap:6px;">
                    <button class="icon-btn sm" style="font-size:12px;padding:2px 8px;" @click="startEditSkillPreset(s)">编辑</button>
                    <button style="color:var(--status-error-active);background:none;border:none;cursor:pointer;font-size:12px;" @click="deleteSkillPreset(s.id)">删除</button>
                  </div>
                </div>
                <div style="font-size:11px;color:var(--text-muted);margin-top:4px;">触发词：{{ s.description || '无' }}</div>
              </div>
            </div>
            <button class="add-item-btn" @click="createSkillPreset">+ 新建技能卡预设</button>
          </div>
        </section>

        <!-- TXT 导出设置 -->
        <section v-else-if="currentMenu === 'exportConfig'" class="settings-section animate-slide-in">
          <h3>TXT 导出内容选择</h3>
          <p style="font-size:12px;color:var(--text-muted);margin-bottom:12px;">勾选你希望导出到 TXT 的内容板块，选好后在任意书籍章节页点击「导出 TXT」即可。</p>

          <div v-for="item in exportSections" :key="item.key" class="form-group" style="display:flex;align-items:center;justify-content:space-between;padding:10px 0;border-bottom:1px solid var(--border-color);">
            <div>
              <label :for="'exp-'+item.key" style="font-size:14px;cursor:pointer;">{{ item.label }}</label>
              <span style="font-size:11px;color:var(--text-muted);margin-left:6px;">{{ item.desc }}</span>
            </div>
            <label class="switch-label" style="flex-shrink:0;">
              <span class="switch">
                <input :id="'exp-'+item.key" type="checkbox" v-model="item.enabled" @change="saveExportConfig" />
                <span class="slider"></span>
              </span>
            </label>
          </div>

          <button class="save-btn" style="margin-top:16px;" @click="saveExportConfig">保存导出设置</button>
        </section>
      </div>
    </aside>

    <!-- 动态路由视图 -->
    <main class="app-main">
      <router-view v-slot="{ Component }">
        <transition name="route" mode="out-in">
          <component :is="Component" @toggle-sidebar="toggleSidebar" />
        </transition>
      </router-view>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { isDarkMode } from './composables/theme'
import { saveAs } from 'file-saver'
import JSZip from 'jszip'
import { registerBackHandler } from './utils/backHandler'
import { Capacitor } from '@capacitor/core'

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

interface GlobalPreset {
  id?: number
  category: string
  keyword: string
  extra_keys: string
  content: string
  image: string
  priority: number
  load_type: string
  load_frequency: number
  is_active: boolean
}

interface ModPreset {
  id?: number
  name: string
  description: string
  system_override: string
  banned_words: string
  examples: string
  sensory_override: string
  director_hints: string
  priority: number
}

interface SkillPreset {
  id?: number
  name: string
  description: string
  content: string
  priority: number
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

// 服务器地址（App 版）：用户自行填写自己的服务器，网页版留空走同源
const serverUrl = ref(localStorage.getItem('server_url') || '')
const saveServerUrl = () => {
  localStorage.setItem('server_url', serverUrl.value.trim())
}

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

const repoSubTab = ref<'presets' | 'mods' | 'skills'>('presets')
const globalPresetList = ref<GlobalPreset[]>([])
const modPresetList = ref<ModPreset[]>([])
const skillPresetList = ref<SkillPreset[]>([])
const editingPreset = ref<GlobalPreset | null>(null)
const editingModPreset = ref<ModPreset | null>(null)
const editingSkillPreset = ref<SkillPreset | null>(null)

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

// ========== 全局仓库 ==========
const loadAllRepos = () => {
  fetchGlobalPresets()
  fetchModPresets()
  fetchSkillPresets()
}

const fetchGlobalPresets = async () => {
  try {
    const res = await fetch('/api/presets')
    const data = await res.json()
    globalPresetList.value = data.data || []
  } catch (_e) {}
}

const fetchModPresets = async () => {
  try {
    const res = await fetch('/api/mod-presets')
    const data = await res.json()
    modPresetList.value = data.data || []
  } catch (_e) {}
}

const fetchSkillPresets = async () => {
  try {
    const res = await fetch('/api/skill-presets')
    const data = await res.json()
    skillPresetList.value = data.data || []
  } catch (_e) {}
}

const categoryLabel = (cat: string) => {
  const map: Record<string, string> = { character: '角色', location: '地点', lore: '设定', item: '道具', logic: '逻辑', style: '风格' }
  return map[cat] || cat
}

// --- 设定预设 ---
const startEditPreset = (p: GlobalPreset) => {
  editingPreset.value = { ...p }
}

const createPreset = () => {
  editingPreset.value = {
    category: 'character',
    keyword: '',
    extra_keys: '',
    content: '',
    image: '',
    priority: 50,
    load_type: 'auto',
    load_frequency: 10,
    is_active: true,
  }
}

const savePreset = async () => {
  const p = editingPreset.value
  if (!p) return
  try {
    const res = await fetch('/api/presets', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(p),
    })
    if (!res.ok) throw new Error('保存失败')
    editingPreset.value = null
    await fetchGlobalPresets()
  } catch (_e) {
    alert('保存失败')
  }
}

const deletePreset = async (id: number | undefined) => {
  if (!id || !confirm('确定删除此预设条目？')) return
  try {
    await fetch(`/api/presets/${id}`, { method: 'DELETE' })
    await fetchGlobalPresets()
  } catch (_e) {
    alert('删除失败')
  }
}

// --- MOD 预设 ---
const startEditModPreset = (m: ModPreset) => {
  editingModPreset.value = { ...m }
}

const createModPreset = () => {
  editingModPreset.value = {
    name: '',
    description: '',
    system_override: '',
    banned_words: '',
    examples: '',
    sensory_override: '',
    director_hints: '',
    priority: 50,
  }
}

const saveModPreset = async () => {
  const m = editingModPreset.value
  if (!m) return
  try {
    const res = await fetch('/api/mod-presets', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(m),
    })
    if (!res.ok) throw new Error('保存失败')
    editingModPreset.value = null
    await fetchModPresets()
  } catch (_e) {
    alert('保存失败')
  }
}

const deleteModPreset = async (id: number | undefined) => {
  if (!id || !confirm('确定删除此 MOD 预设？')) return
  try {
    await fetch(`/api/mod-presets/${id}`, { method: 'DELETE' })
    await fetchModPresets()
  } catch (_e) {
    alert('删除失败')
  }
}

// --- 技能卡预设 ---
const startEditSkillPreset = (s: SkillPreset) => {
  editingSkillPreset.value = { ...s }
}

const createSkillPreset = () => {
  editingSkillPreset.value = {
    name: '',
    description: '',
    content: '',
    priority: 50,
  }
}

const saveSkillPreset = async () => {
  const s = editingSkillPreset.value
  if (!s) return
  try {
    const res = await fetch('/api/skill-presets', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(s),
    })
    if (!res.ok) throw new Error('保存失败')
    editingSkillPreset.value = null
    await fetchSkillPresets()
  } catch (_e) {
    alert('保存失败')
  }
}

const deleteSkillPreset = async (id: number | undefined) => {
  if (!id || !confirm('确定删除此技能卡预设？')) return
  try {
    await fetch(`/api/skill-presets/${id}`, { method: 'DELETE' })
    await fetchSkillPresets()
  } catch (_e) {
    alert('删除失败')
  }
}

// ========== TXT 导出设置 ==========
interface ExportSection {
  key: string
  label: string
  desc: string
  enabled: boolean
}

const exportSections = ref<ExportSection[]>([
  { key: 'bookInfo', label: '书名信息',    desc: '(书名/简介/大纲/开始节点)', enabled: false },
  { key: 'summary', label: '全书梗概',      desc: '',                           enabled: false },
  { key: 'worldbook', label: '世界书设定',   desc: '(角色/地点/设定/道具)',       enabled: false },
  { key: 'mods', label: '文风模块 (MOD)',     desc: '(System Prompt/违禁词/示例等)', enabled: false },
  { key: 'skills', label: '技能卡 (Skill)',  desc: '',                           enabled: false },
  { key: 'chapters', label: '章节正文',      desc: '',                           enabled: true },
  { key: 'snapshots', label: '章节快照',     desc: '',                           enabled: false },
  { key: 'chat', label: 'AI 对话 — 写作',     desc: '',                           enabled: false },
  { key: 'discuss', label: 'AI 对话 — 讨论',  desc: '',                           enabled: false },
])

const EXPORT_CONFIG_KEY = 'txtexport_config'

const loadExportConfig = () => {
  try {
    const saved = localStorage.getItem(EXPORT_CONFIG_KEY)
    if (saved) {
      const config = JSON.parse(saved) as Record<string, boolean>
      for (const item of exportSections.value) {
        if (config[item.key] !== undefined) {
          item.enabled = config[item.key]
        }
      }
    }
  } catch (_e) {}
}

const saveExportConfig = () => {
  const config: Record<string, boolean> = {}
  for (const item of exportSections.value) {
    config[item.key] = item.enabled
  }
  localStorage.setItem(EXPORT_CONFIG_KEY, JSON.stringify(config))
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

// ========== 云端同步：API 配置保险箱（端到端加密，多端共用一份 Key） ==========
const syncKey = ref('')
const showSyncKey = ref(false)
const syncBusy = ref(false)
const syncStatus = ref('')
const syncStatusType = ref<'info' | 'success' | 'error'>('info')
const syncLastAt = ref('')

/** 浏览器只在 HTTPS / localhost 等安全上下文下提供 WebCrypto，否则无法加密 */
const isCryptoAvailable = ref(typeof crypto !== 'undefined' && !!crypto.subtle)

const setSyncStatus = (msg: string, type: 'info' | 'success' | 'error' = 'info') => {
  syncStatus.value = msg
  syncStatusType.value = type
}

const formatSyncTime = (iso: string) => {
  const d = new Date(iso)
  return isNaN(d.getTime()) ? iso : d.toLocaleString()
}

const bufToBase64 = (buf: ArrayBuffer) => {
  const bytes = new Uint8Array(buf)
  let str = ''
  for (let i = 0; i < bytes.length; i++) str += String.fromCharCode(bytes[i])
  return btoa(str)
}

const base64ToBytes = (b64: string) => {
  const str = atob(b64)
  const bytes = new Uint8Array(str.length)
  for (let i = 0; i < str.length; i++) bytes[i] = str.charCodeAt(i)
  return bytes
}

/** 由同步密钥推导「保险箱 ID」与「AES-GCM 密钥」，密钥本身不上传 */
const deriveVaultCrypto = async (key: string) => {
  const enc = new TextEncoder()
  const idBuf = await crypto.subtle.digest('SHA-256', enc.encode('zougao-vault:' + key))
  const id = Array.from(new Uint8Array(idBuf)).map(b => b.toString(16).padStart(2, '0')).join('').slice(0, 40)
  const baseKey = await crypto.subtle.importKey('raw', enc.encode(key), 'PBKDF2', false, ['deriveKey'])
  const aesKey = await crypto.subtle.deriveKey(
    { name: 'PBKDF2', salt: enc.encode(id), iterations: 150000, hash: 'SHA-256' },
    baseKey,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt'],
  )
  return { id, aesKey }
}

const encryptVault = async (key: string, plain: string) => {
  const { id, aesKey } = await deriveVaultCrypto(key)
  const iv = crypto.getRandomValues(new Uint8Array(12))
  const cipher = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, aesKey, new TextEncoder().encode(plain))
  const merged = new Uint8Array(iv.length + cipher.byteLength)
  merged.set(iv, 0)
  merged.set(new Uint8Array(cipher), iv.length)
  return { id, payload: bufToBase64(merged.buffer) }
}

const decryptVault = async (key: string, payload: string) => {
  const { aesKey } = await deriveVaultCrypto(key)
  const raw = base64ToBytes(payload)
  const plain = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: raw.slice(0, 12) }, aesKey, raw.slice(12))
  return new TextDecoder().decode(plain)
}

const generateSyncKey = () => {
  const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789'
  const bytes = crypto.getRandomValues(new Uint8Array(24))
  syncKey.value = Array.from(bytes).map(b => alphabet[b % alphabet.length]).join('')
  showSyncKey.value = true
  setSyncStatus('已生成随机密钥，请复制保存好；其它设备填同一串才能拉到配置', 'success')
}

const requireSyncKey = () => {
  if (!isCryptoAvailable.value) {
    setSyncStatus('当前访问方式不支持加密同步：请改用 HTTPS 或 localhost 打开本应用', 'error')
    return false
  }
  if (syncKey.value.trim().length < 8) {
    setSyncStatus('同步密钥至少 8 位，建议 16 位以上', 'error')
    return false
  }
  return true
}

const pushVault = async () => {
  if (!requireSyncKey()) return
  syncBusy.value = true
  setSyncStatus('正在本地加密并上传...')
  try {
    const plain = JSON.stringify({ v: 1, savedAt: new Date().toISOString(), ...getProvidersData() })
    const { id, payload } = await encryptVault(syncKey.value.trim(), plain)
    const res = await fetch(`/api/sync/vault/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ data: payload }),
    })
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || '上传失败')
    const body = await res.json()
    syncLastAt.value = body?.data?.updated_at || new Date().toISOString()
    setSyncStatus('已加密上传到云端，其它设备用同一串密钥即可拉取', 'success')
  } catch (e: any) {
    setSyncStatus('上传失败：' + (e?.message || '请检查网络与服务器地址'), 'error')
  } finally {
    syncBusy.value = false
  }
}

const pullVault = async () => {
  if (!requireSyncKey()) return
  syncBusy.value = true
  setSyncStatus('正在从云端拉取...')
  try {
    const { id } = await deriveVaultCrypto(syncKey.value.trim())
    const res = await fetch(`/api/sync/vault/${id}`)
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || '云端没有该密钥对应的配置')
    const body = await res.json()
    const plain = await decryptVault(syncKey.value.trim(), body?.data?.data || '')
    const cfg = JSON.parse(plain)
    if (!Array.isArray(cfg.providers)) throw new Error('云端内容不是有效的 API 配置')
    providers.value = cfg.providers
    useGlobalProxy.value = !!cfg.useGlobalProxy
    globalProxyProviderId.value = cfg.globalProxyProviderId || ''
    saveKeys()
    syncLastAt.value = body?.data?.updated_at || ''
    setSyncStatus(`已拉取 ${providers.value.length} 个供应商配置并写入本机`, 'success')
  } catch (e: any) {
    const msg = String(e?.name === 'OperationError' ? '密钥不正确或云端配置已损坏' : (e?.message || '拉取失败'))
    setSyncStatus('拉取失败：' + msg, 'error')
  } finally {
    syncBusy.value = false
  }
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

  // 系统返回键：设置抽屉逐级返回（弹窗 → 二级菜单 → 收起抽屉）
  if (Capacitor.isNativePlatform()) {
    registerBackHandler(() => {
      if (isSidebarOpen.value) {
        // 三级：供应商编辑弹窗优先关闭，回到二级 API 管理
        if (showProviderModal.value) { closeProviderModal(); return true }
        // 二级：回到主菜单
        if (currentMenu.value !== 'main') { currentMenu.value = 'main'; return true }
        // 一级：收起抽屉，回到工作区
        isSidebarOpen.value = false
        return true
      }
      return false
    })
  }
  
  const savedParams = localStorage.getItem('ai_params')
  if (savedParams) {
    try {
      aiParams.value = { ...aiParams.value, ...JSON.parse(savedParams) }
    } catch(e) {}
  }
  loadExportConfig()
})
</script>

<style>
/* ========== 设计系统 Token（双主题） ==========
 * 暗色 = 新UI设计稿原始 token；亮色 = 同一设计语言的推导值。
 * 旧变量名（--bg-color/--surface-bg/--primary-color...）全部映射到新 token，
 * 保证现有组件平滑过渡。 */

/* ---------- 亮色主题 ---------- */
:root {
  color-scheme: light;
  /* bg */
  --bg-base-default: #f5f6f8;
  --bg-base-secondary: #ffffff;
  --bg-base-tertiary: #edeff2;
  --bg-overlay-l1: rgba(15, 16, 20, 0.04);
  --bg-overlay-l2: rgba(15, 16, 20, 0.06);
  --bg-overlay-l3: rgba(15, 16, 20, 0.09);
  --bg-overlay-l4: rgba(15, 16, 20, 0.13);
  --bg-menu: #ffffff;
  --bg-tooltip: #ffffff;

  /* brand */
  --bg-brand: #0fdc78;
  --bg-brand-hover: #0ab861;
  --bg-brand-disabled: rgba(15, 220, 120, 0.25);
  --bg-brand-popup: rgba(15, 220, 120, 0.12);
  --text-brand: #0fae66;
  --text-brand-hover: #0a9455;
  --border-brand: #0fdc78;

  /* text */
  --text-default: #1a1b1d;
  --text-default-hover: #0c0c0d;
  --text-default-active: #0c0c0d;
  --text-secondary: #5a5e66;
  --text-tertiary: #9aa0a8;
  --text-disabled: #b6bac2;
  --text-onbrand: #0c0c0d;
  --text-onaccent: #0c0c0d;

  /* icon */
  --icon-default: #1a1b1d;
  --icon-default-hover: #0c0c0d;
  --icon-default-active: #0c0c0d;
  --icon-secondary: #5a5e66;
  --icon-tertiary: #9aa0a8;
  --icon-disabled: #b6bac2;
  --icon-onbrand: #0c0c0d;
  --icon-onaccent: #0c0c0d;
  --icon-brand: #0fdc78;
  --icon-brand-hover: #0ab861;

  /* border */
  --border-neutral-l1: rgba(15, 16, 20, 0.08);
  --border-neutral-l2: rgba(15, 16, 20, 0.13);
  --border-neutral-l3: rgba(15, 16, 20, 0.18);
  --border-contrast: #ffffff;

  /* status */
  --status-primary-default: #387bff;
  --status-primary-hover: #4c88ff;
  --status-primary-active: #1759dd;
  --status-primary-surface-l1: rgba(53, 121, 255, 0.12);
  --status-primary-surface-l2: rgba(53, 121, 255, 0.22);
  --status-primary-surface-l3: rgba(53, 121, 255, 0.32);
  --status-success-default: #0fae66;
  --status-success-hover: #33c192;
  --status-success-active: #0a9455;
  --status-success-surface-l1: rgba(15, 220, 120, 0.12);
  --status-success-surface-l2: rgba(15, 220, 120, 0.22);
  --status-success-surface-l3: rgba(15, 220, 120, 0.32);
  --status-alert-default: #b8860b;
  --status-alert-hover: #d29d00;
  --status-alert-active: #8a6500;
  --status-alert-surface-l1: rgba(210, 157, 0, 0.12);
  --status-alert-surface-l2: rgba(210, 157, 0, 0.22);
  --status-alert-surface-l3: rgba(210, 157, 0, 0.32);
  --status-warning-default: #b46510;
  --status-warning-hover: #d27e24;
  --status-warning-active: #8f4c08;
  --status-warning-surface-l1: rgba(210, 126, 36, 0.12);
  --status-warning-surface-l2: rgba(210, 126, 36, 0.22);
  --status-warning-surface-l3: rgba(210, 126, 36, 0.32);
  --status-error-default: #e63737;
  --status-error-hover: #f65a5a;
  --status-error-active: #b33636;
  --status-error-surface-l1: rgba(246, 70, 70, 0.12);
  --status-error-surface-l2: rgba(246, 70, 70, 0.22);
  --status-error-surface-l3: rgba(246, 70, 70, 0.32);

  /* accent */
  --accent-teal: #0fae66;
  --accent-coral: #f65a5a;
  --accent-amber: #b8860b;
  --accent-lime: #6ca30c;
  --accent-cyan: #0a9dab;
  --accent-blue: #3b6fd6;
  --accent-magenta: #c64fd0;
  --accent-violet: #7d5fd0;
  --accent-slate: #5a5e66;

  /* spacing / radius 共用（暗色同值）
   * 视觉打磨：圆角阶梯整体上调一档，界面更柔和、更有呼吸感 */
  --radius-2: 6px;
  --radius-4: 8px;
  --radius-6: 10px;
  --radius-8: 12px;
  --radius-10: 16px;
  --radius-12: 18px;
  --radius-16: 22px;
  --radius-full: 9999px;
  --spacer-0: 0px;
  --spacer-4: 4px;
  --spacer-6: 6px;
  --spacer-8: 8px;
  --spacer-12: 12px;
  --spacer-16: 16px;
  --spacer-24: 24px;
  --spacer-32: 32px;
  --spacer-40: 40px;
  --special-white: #ffffff;
  --special-black: #000000;
  --special-bgtabsoverlay: rgba(0, 0, 0, 0.2);
  --bg-invert: #dadde5;
  --bg-invert-hover: #edeff2;
  --bg-invert-active: #979aa4;
  --bg-invert-disabled: rgba(224, 226, 242, 0.12);

  /* 旧变量映射 → 新 token */
  --bg-color: var(--bg-base-default);
  --surface-bg: var(--bg-base-secondary);
  --workspace-bg: var(--bg-base-default);
  --primary-color: var(--bg-brand);
  --primary-hover: var(--bg-brand-hover);
  --primary-light: var(--bg-brand-popup);
  --primary-glow: rgba(15, 220, 120, 0.18);
  --text-color: var(--text-default);
  --text-muted: var(--text-tertiary);
  --border-color: var(--border-neutral-l2);
  --border-light: var(--border-neutral-l1);
  --hover-bg: var(--bg-overlay-l2);
  --success-color: var(--status-success-default);
  --warning-color: var(--status-warning-default);
  --danger-color: var(--status-error-default);
  --danger-hover: var(--status-error-hover);
  --radius-sm: var(--radius-4);
  --radius-md: var(--radius-6);
  --radius-lg: var(--radius-8);
  --radius-xl: var(--radius-10);
  --shadow-sm: 0 1px 2px rgba(0, 0, 0, 0.05);
  --shadow-md: 0 4px 12px rgba(0, 0, 0, 0.07);
  --shadow-lg: 0 12px 32px rgba(0, 0, 0, 0.10);
  --shadow-xl: 0 20px 60px rgba(0, 0, 0, 0.15);
  --transition-fast: 0.15s cubic-bezier(0.4, 0, 0.2, 1);
  --transition-base: 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  --transition-slow: 0.35s cubic-bezier(0.4, 0, 0.2, 1);
  /* 视觉打磨：统一的动效曲线（柔和出场 / 弹性回弹 / 按压） */
  --ease-out-soft: cubic-bezier(0.22, 1, 0.36, 1);
  --ease-spring: cubic-bezier(0.34, 1.4, 0.64, 1);
  --t-press: 0.1s var(--ease-out-soft);
  --t-enter: 0.26s var(--ease-out-soft);
  --font-sans: "SF Pro Text", system-ui, -apple-system, "Segoe UI", sans-serif;
  --font-mono: "JetBrains Mono", ui-monospace, "Cascadia Code", Consolas, monospace;
  --font-family-default: "SF Pro Text", system-ui, -apple-system, sans-serif;
  --font-family-heading: "SF Pro", system-ui, -apple-system, sans-serif;
  --font-family-mono: "JetBrains Mono", system-ui, -apple-system, sans-serif;
}

/* ---------- 暗色主题（新UI设计稿原始值） ---------- */
.dark {
  color-scheme: dark;
  --bg-base-default: #1a1b1d;
  --bg-base-secondary: #222427;
  --bg-base-tertiary: #2a2d31;
  --bg-overlay-l1: rgba(224, 226, 242, 0.04);
  --bg-overlay-l2: rgba(224, 226, 242, 0.06);
  --bg-overlay-l3: rgba(224, 226, 242, 0.08);
  --bg-overlay-l4: rgba(224, 226, 242, 0.12);
  --bg-menu: #202123;
  --bg-tooltip: #1a1b1d;

  --bg-brand: #32f08c;
  --bg-brand-hover: #0fdc78;
  --bg-brand-disabled: rgba(50, 240, 140, 0.2);
  --bg-brand-popup: rgba(50, 240, 140, 0.12);
  --text-brand: #32f08c;
  --text-brand-hover: #0fdc78;
  --border-brand: #32f08c;

  --text-default: #d1d3db;
  --text-default-hover: #f5f9fe;
  --text-default-active: #f5f9fe;
  --text-secondary: #9599a6;
  --text-tertiary: #666b75;
  --text-disabled: #666b75;
  --text-onbrand: #0c0c0d;
  --text-onaccent: #0c0c0d;

  --icon-default: #d1d3db;
  --icon-default-hover: #f5f9fe;
  --icon-default-active: #f5f9fe;
  --icon-secondary: #9599a6;
  --icon-tertiary: #666b75;
  --icon-disabled: #666b75;
  --icon-onbrand: #0c0c0d;
  --icon-onaccent: #0c0c0d;
  --icon-brand: #32f08c;
  --icon-brand-hover: #0fdc78;

  --border-neutral-l1: rgba(224, 226, 242, 0.1);
  --border-neutral-l2: rgba(224, 226, 242, 0.16);
  --border-neutral-l3: rgba(224, 226, 242, 0.2);
  --border-contrast: #ffffff;

  --status-primary-default: #387bff;
  --status-primary-hover: #4c88ff;
  --status-primary-active: #1759dd;
  --status-primary-surface-l1: rgba(53, 121, 255, 0.18);
  --status-primary-surface-l2: rgba(53, 121, 255, 0.28);
  --status-primary-surface-l3: rgba(53, 121, 255, 0.36);
  --status-success-default: #33c192;
  --status-success-hover: #5ed4ad;
  --status-success-active: #27b082;
  --status-success-surface-l1: rgba(0, 165, 110, 0.18);
  --status-success-surface-l2: rgba(0, 165, 110, 0.28);
  --status-success-surface-l3: rgba(0, 165, 110, 0.36);
  --status-alert-default: #d29d00;
  --status-alert-hover: #dfb949;
  --status-alert-active: #ab8820;
  --status-alert-surface-l1: rgba(210, 157, 0, 0.16);
  --status-alert-surface-l2: rgba(210, 157, 0, 0.28);
  --status-alert-surface-l3: rgba(210, 157, 0, 0.36);
  --status-warning-default: #d27e24;
  --status-warning-hover: #d78b28;
  --status-warning-active: #b46510;
  --status-warning-surface-l1: rgba(210, 126, 36, 0.16);
  --status-warning-surface-l2: rgba(210, 126, 36, 0.28);
  --status-warning-surface-l3: rgba(210, 126, 36, 0.36);
  --status-error-default: #f65a5a;
  --status-error-hover: #f86262;
  --status-error-active: #b33636;
  --status-error-surface-l1: rgba(246, 70, 70, 0.18);
  --status-error-surface-l2: rgba(246, 70, 70, 0.28);
  --status-error-surface-l3: rgba(246, 70, 70, 0.36);

  --accent-teal: #2dd288;
  --accent-coral: #ff9392;
  --accent-amber: #dcb364;
  --accent-lime: #8acb3a;
  --accent-cyan: #04cbe5;
  --accent-blue: #7bb8ff;
  --accent-magenta: #ec93ff;
  --accent-violet: #bfa5ff;
  --accent-slate: #afb9cf;

  --bg-invert: #dadde5;
  --bg-invert-hover: #edeff2;
  --bg-invert-active: #979aa4;
  --bg-invert-disabled: rgba(224, 226, 242, 0.12);

  /* 旧变量映射 → 新 token */
  --bg-color: var(--bg-base-default);
  --surface-bg: var(--bg-base-secondary);
  --workspace-bg: var(--bg-base-default);
  --primary-color: var(--bg-brand);
  --primary-hover: var(--bg-brand-hover);
  --primary-light: var(--bg-brand-popup);
  --primary-glow: rgba(50, 240, 140, 0.2);
  --text-color: var(--text-default);
  --text-muted: var(--text-tertiary);
  --border-color: var(--border-neutral-l2);
  --border-light: var(--border-neutral-l1);
  --hover-bg: var(--bg-overlay-l2);
  --success-color: var(--status-success-default);
  --warning-color: var(--status-warning-default);
  --danger-color: var(--status-error-default);
  --danger-hover: var(--status-error-hover);
  --radius-sm: var(--radius-4);
  --radius-md: var(--radius-6);
  --radius-lg: var(--radius-8);
  --radius-xl: var(--radius-10);
  --shadow-sm: 0 1px 2px rgba(0, 0, 0, 0.2);
  --shadow-md: 0 4px 12px rgba(0, 0, 0, 0.25);
  --shadow-lg: 0 12px 32px rgba(0, 0, 0, 0.35);
  --shadow-xl: 0 20px 60px rgba(0, 0, 0, 0.45);
}

body, html {
  margin: 0; padding: 0; height: 100%;
  font-family: var(--font-sans);
  background: var(--bg-base-default);
  color: var(--text-default);
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

#app { height: 100%; background: var(--bg-base-default); }

* { box-sizing: border-box; }

*::-webkit-scrollbar { width: 6px; height: 6px; }
*::-webkit-scrollbar-track { background: transparent; }
*::-webkit-scrollbar-thumb { background: var(--border-neutral-l2); border-radius: 3px; }
*::-webkit-scrollbar-thumb:hover { background: var(--text-tertiary); }

/* ═══════════════════════════════════════════════════════════════
   视觉打磨层（Polish Layer）
   —— 更柔和的圆角 / 统一的按压反馈 / 轻微过场动画
   —— 仅覆盖通用组件类（ds-），不改动各页面自有布局
   ═══════════════════════════════════════════════════════════════ */

/* ── 1. 参与按压反馈的交互元素：统一过渡曲线 ── */
.ds-btn,
.ds-menu__item,
.ds-navlist__item,
.ds-filetree__row,
.ds-activityrail__btn,
.ds-composer__icon-btn,
.ds-composer__send,
.ds-composer__model,
.ds-tab,
.ds-pagination__item,
.ds-dialog__close,
.ds-settingrow__btn,
.ds-settingrow__select,
.ds-settingrow__iconbtn,
.ds-settingrow__btn--danger,
.ds-pagehead__btn,
.ds-editortab,
.ds-switch,
.ds-check,
.ds-radio {
  transition:
    transform var(--t-press),
    background-color var(--transition-fast),
    color var(--transition-fast),
    border-color var(--transition-fast),
    box-shadow var(--transition-base),
    opacity var(--transition-fast);
  -webkit-tap-highlight-color: transparent;
}

/* ── 2. 按压反馈：轻微缩放 + 底色加深，"点击痕迹"清晰可见 ── */
.ds-btn:not(:disabled):active,
.ds-menu__item:active,
.ds-navlist__item:active,
.ds-filetree__row:active,
.ds-pagehead__btn:active,
.ds-settingrow__btn:active,
.ds-settingrow__select:active,
.ds-editortab:active {
  transform: scale(0.955);
}
/* 图标型按钮：按压幅度更明显，更有"按下去"的手感 */
.ds-activityrail__btn:active,
.ds-composer__icon-btn:active,
.ds-dialog__close:active,
.ds-settingrow__iconbtn:active,
.ds-pagination__item:active {
  transform: scale(0.86);
}
.ds-composer__send:not(:disabled):active { transform: scale(0.86); }
.ds-composer__model:active { transform: scale(0.94); }
.ds-tab:active { transform: translateY(1px); }
/* 链接型按钮不下沉 */
.ds-btn--link:active { transform: none; }

/* 按下时底色加深（原设计按下比 hover 更浅，这里纠正为更深，点击更有实感） */
.ds-btn--secondary:active:not(:disabled) {
  background: var(--bg-overlay-l4);
  border-color: var(--border-neutral-l3);
}
.ds-btn--tertiary:active:not(:disabled),
.ds-btn--ghost:active:not(:disabled) { background: var(--bg-overlay-l3); }
.ds-btn--primary:active:not(:disabled) { background: var(--text-secondary); }
.ds-btn--danger:active:not(:disabled),
.ds-btn--danger-strong:active:not(:disabled) { filter: brightness(0.78); }
.ds-btn--brand:active:not(:disabled) { filter: brightness(0.86); }
.ds-activityrail__btn:active,
.ds-composer__icon-btn:active,
.ds-dialog__close:active { background: var(--bg-overlay-l3); }
.ds-menu__item:active,
.ds-navlist__item:active,
.ds-filetree__row:active { background: var(--bg-overlay-l3); }

/* 开关 / 勾选：按下时轻微回缩 */
.ds-switch:active,
.ds-check:active,
.ds-radio:active { transform: scale(0.94); }

/* ── 3. 统一键盘焦点环（可访问性） ── */
.ds-btn:focus-visible,
.ds-menu__item:focus-visible,
.ds-navlist__item:focus-visible,
.ds-activityrail__btn:focus-visible,
.ds-composer__icon-btn:focus-visible,
.ds-composer__send:focus-visible,
.ds-dialog__close:focus-visible,
.ds-tab:focus-visible,
.ds-pill:focus-visible {
  outline: 2px solid var(--border-brand);
  outline-offset: 2px;
}
.ds-input:focus-within,
.ds-select:focus,
.ds-textarea:focus {
  box-shadow: 0 0 0 3px var(--bg-brand-popup);
}

/* ── 4. 过场动画：弹窗 / 抽屉 / 遮罩 ── */
@keyframes ds-pop-in {
  from { opacity: 0; transform: translateY(10px) scale(0.97); }
  to   { opacity: 1; transform: translateY(0) scale(1); }
}
@keyframes ds-fade-in {
  from { opacity: 0; }
  to   { opacity: 1; }
}
@keyframes ds-rise-in {
  from { opacity: 0; transform: translateY(8px); }
  to   { opacity: 1; transform: translateY(0); }
}
.ds-dialog { animation: ds-pop-in var(--t-enter) backwards; }
.ds-backdrop { animation: ds-fade-in var(--transition-base) backwards; }

/* ── 5. 列表进场：子项依次淡入上浮（轻微错峰）
       fill-mode 用 backwards：延迟期间隐藏，动画结束回到自然状态，
       避免 forwards 常驻 transform 覆盖 hover 的位移效果 ── */
.ds-stagger > * { animation: ds-rise-in var(--t-enter) backwards; }
.ds-stagger > *:nth-child(1) { animation-delay: 0ms; }
.ds-stagger > *:nth-child(2) { animation-delay: 40ms; }
.ds-stagger > *:nth-child(3) { animation-delay: 80ms; }
.ds-stagger > *:nth-child(4) { animation-delay: 120ms; }
.ds-stagger > *:nth-child(5) { animation-delay: 160ms; }
.ds-stagger > *:nth-child(6) { animation-delay: 200ms; }
.ds-stagger > *:nth-child(n+7) { animation-delay: 240ms; }

/* ── 6. 细节修正：让新圆角在既有组件上更协调 ── */
.ds-btn--sm { border-radius: var(--radius-6); }
.ds-btn--lg { border-radius: var(--radius-6); }
/* 徽标：固定单行、不参与收缩，避免窄容器里文字被挤成两行 */
.ds-tag {
  border-radius: var(--radius-full);
  padding: 0 var(--spacer-8);
  white-space: nowrap;
  flex-shrink: 0;
}
.ds-dialog { box-shadow: var(--shadow-xl); }
.ds-input, .ds-select, .ds-textarea { transition: border-color var(--transition-fast), box-shadow var(--transition-fast), background-color var(--transition-fast); }
.ds-card { transition: transform var(--transition-base), box-shadow var(--transition-base), border-color var(--transition-base); }

/* ── 7. 尊重系统"减少动态效果"偏好 ── */
@media (prefers-reduced-motion: reduce) {
  .ds-dialog,
  .ds-backdrop,
  .ds-stagger > * {
    animation: none !important;
  }
  .ds-btn, .ds-menu__item, .ds-navlist__item, .ds-activityrail__btn,
  .ds-composer__icon-btn, .ds-composer__send, .ds-tab, .ds-dialog__close,
  .ds-settingrow__btn, .ds-settingrow__select, .ds-pagehead__btn {
    transition-duration: 0.01ms !important;
  }
}

/* ── 8. 路由过场：离开轻淡出、进入上浮淡入，避免页面硬切
        总时长约 0.3s，只做透明度 + 极小位移，不会让人觉得卡 ── */
.route-leave-active {
  transition: opacity 0.1s ease-in, transform 0.1s ease-in;
  pointer-events: none;
}
.route-enter-active {
  transition: opacity 0.22s var(--ease-out-soft), transform 0.22s var(--ease-out-soft);
}
.route-leave-to { opacity: 0; transform: translateY(-6px); }
.route-enter-from { opacity: 0; transform: translateY(10px); }
@media (prefers-reduced-motion: reduce) {
  .route-leave-active,
  .route-enter-active { transition: none !important; }
}
</style>

<style scoped>
.app-shell { height: 100%; width: 100%; position: relative; overflow: hidden; color: var(--text-color); }
.app-main { height: 100%; }

.sidebar-overlay {
  position: fixed; inset: 0; background: rgba(0,0,0,0.45);
  backdrop-filter: blur(3px); z-index: 99;
  animation: fadeIn var(--transition-base);
}
@keyframes fadeIn { from { opacity: 0; } to { opacity: 1; } }

.sidebar-global {
  position: fixed; top: 0; left: 0; width: 320px; height: 100%;
  background: var(--bg-base-secondary); border-right: 1px solid var(--border-neutral-l1);
  box-shadow: var(--shadow-xl);
  z-index: 100; transform: translateX(-100%);
  transition: transform var(--transition-slow);
  display: flex; flex-direction: column;
  /* 视觉打磨：抽屉右侧圆角，与整体柔和风格统一 */
  border-radius: 0 var(--radius-16) var(--radius-16) 0;
  overflow: hidden;
}
.sidebar-global.open { transform: translateX(0); }
@media (max-width: 480px) {
  .sidebar-global { width: 88vw; }
}

.sidebar-header {
  height: 56px; padding: 0 16px; border-bottom: 1px solid var(--border-neutral-l1);
  display: flex; justify-content: space-between; align-items: center;
  flex-shrink: 0;
}
.sidebar-header h2 { margin: 0; font-size: var(--heading-xs-font-size, 13px); font-weight: 600; color: var(--text-default); }
.close-btn {
  display: inline-flex; align-items: center; justify-content: center;
  background: none; border: none; line-height: 1; cursor: pointer;
  color: var(--text-muted); padding: 6px 8px; border-radius: var(--radius-6);
  transition: background-color var(--transition-fast), color var(--transition-fast), transform var(--t-press);
}
.close-btn:hover { color: var(--text-default); background: var(--bg-overlay-l2); }
.close-btn:active { transform: scale(0.86); }
.back-btn-sm {
  background: none; border: none; color: var(--text-secondary); cursor: pointer;
  font-size: 0.85rem; padding: 6px 10px; border-radius: var(--radius-6);
  display: flex; align-items: center; gap: 4px;
  transition: background-color var(--transition-fast), color var(--transition-fast), transform var(--t-press);
}
.back-btn-sm:hover { color: var(--text-brand); background: var(--bg-brand-popup); }
.back-btn-sm:active { transform: scale(0.94); }

.menu-list { display: flex; flex-direction: column; gap: 4px; }
.menu-item {
  display: flex; align-items: center; width: 100%;
  padding: 13px 14px; background: transparent;
  border: none; border-radius: var(--radius-10);
  cursor: pointer;
  transition: background-color var(--transition-fast), color var(--transition-fast),
              transform var(--t-press), box-shadow var(--transition-base);
  color: var(--text-default); text-align: left; font-size: var(--body-base-font-size, 13px);
}
.menu-item:hover {
  background: var(--bg-brand-popup); color: var(--text-default);
  transform: translateX(3px);
  box-shadow: 0 2px 10px -4px var(--primary-glow);
}
.menu-item:active { transform: translateX(3px) scale(0.975); }
.menu-item .icon {
  margin-right: 14px; display: flex; align-items: center; color: var(--icon-secondary);
  transition: color var(--transition-fast), transform var(--t-press);
}
.menu-item:hover .icon { color: var(--text-brand); }
.menu-item .text { flex: 1; }
.menu-item .arrow { color: var(--text-tertiary); transition: transform var(--t-enter), color var(--transition-fast); }
.menu-item:hover .arrow { color: var(--text-brand); transform: translateX(2px); }

/* 二级菜单面板：柔和的右侧滑入 */
.animate-slide-in { animation: slideInRight var(--t-enter) backwards; }
@keyframes slideInRight { from { opacity: 0; transform: translateX(16px); } to { opacity: 1; transform: translateX(0); } }

.sidebar-content { padding: 16px; overflow-y: auto; flex: 1; }
.sidebar-content > * { animation: ds-rise-in var(--t-enter) backwards; }

.settings-section { margin-bottom: 24px; }
.settings-section h3 {
  font-size: var(--body-xs-font-size, 10px); text-transform: uppercase; color: var(--text-tertiary);
  letter-spacing: 0.08em; margin-bottom: 14px; font-weight: 500;
}

.theme-switch-wrapper {
  display: flex; align-items: center; gap: 12px; justify-content: center;
  padding: 14px; background: var(--hover-bg); border-radius: var(--radius-10);
  border: 1px solid var(--border-color);
}
.theme-switch { position: relative; display: inline-block; width: 48px; height: 26px; }
.theme-switch input { opacity: 0; width: 0; height: 0; }

.switch-label { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.switch { position: relative; display: inline-block; width: 36px; height: 20px; }
.switch input { opacity: 0; width: 0; height: 0; }

.slider {
  position: absolute; cursor: pointer; inset: 0;
  background: var(--border-color); transition: var(--transition-fast);
  border-radius: 20px;
}
.slider:before {
  position: absolute; content: ""; height: 14px; width: 14px; left: 3px; bottom: 3px;
  background: #fff; transition: var(--transition-fast); border-radius: 50%;
  box-shadow: 0 1px 3px rgba(0,0,0,0.15);
}
input:checked + .slider { background: var(--primary-color); }
input:checked + .slider:before { transform: translateX(16px); }

.key-group { margin-bottom: 14px; }
.key-group label { display: block; font-size: 0.82rem; margin-bottom: 0.4rem; color: var(--text-secondary); font-weight: 500; }
.key-group input, .key-group select {
  width: 100%; padding: 10px 12px;
  border: 1px solid var(--border-color); border-radius: var(--radius-sm);
  background: var(--bg-color); color: var(--text-color);
  font-size: 0.88rem; transition: border-color var(--transition-fast);
}
.key-group input:focus, .key-group select:focus {
  outline: none; border-color: var(--primary-color);
  box-shadow: 0 0 0 3px var(--primary-light);
}

.save-btn {
  width: 100%; background: var(--bg-brand); color: var(--text-onbrand);
  border: none; padding: 11px; border-radius: var(--radius-10);
  font-weight: 600; font-size: var(--body-sm-font-size, 11px); cursor: pointer;
  margin-top: 8px;
  transition: background-color var(--transition-fast), transform var(--t-press), box-shadow var(--transition-base);
  box-shadow: 0 2px 12px -6px var(--primary-glow);
}
.save-btn:hover { background: var(--bg-brand-hover); transform: translateY(-1px); box-shadow: var(--shadow-md); }
.save-btn:active { transform: translateY(0) scale(0.98); }

.outline-btn {
  width: 100%; background: var(--bg-overlay-l2); border: 1px solid var(--border-neutral-l1);
  color: var(--text-default); padding: 11px; border-radius: var(--radius-10);
  cursor: pointer; font-size: var(--body-sm-font-size, 11px); font-weight: 500;
  display: inline-flex; align-items: center; justify-content: center; gap: 6px;
  transition: background-color var(--transition-fast), border-color var(--transition-fast),
              color var(--transition-fast), transform var(--t-press);
}
.outline-btn:hover { background: var(--bg-overlay-l3); border-color: var(--border-neutral-l2); color: var(--text-default); }
.outline-btn:active { transform: scale(0.98); background: var(--bg-overlay-l4); }
.outline-btn[disabled] { opacity: .6; cursor: not-allowed; }

/* 模型列表内的删除按钮：小图标 + 明确的悬停/按压反馈 */
.model-remove-btn {
  display: inline-flex; align-items: center; justify-content: center;
  width: 24px; height: 24px; flex-shrink: 0;
  padding: 0; border: 1px solid transparent; border-radius: var(--radius-6);
  background: transparent; color: var(--status-error-default); cursor: pointer;
  transition: background-color var(--transition-fast), border-color var(--transition-fast),
              color var(--transition-fast), transform var(--t-press);
}
.model-remove-btn:hover { background: var(--status-error-surface-l1); border-color: var(--status-error-surface-l2); }
.model-remove-btn:active { transform: scale(0.86); background: var(--status-error-surface-l2); }
.mt-2 { margin-top: 8px; }

.modal-overlay {
  position: fixed; inset: 0; background: var(--special-bgtabsoverlay);
  backdrop-filter: blur(3px); z-index: 200;
  display: flex; align-items: center; justify-content: center;
  animation: fadeIn var(--transition-base);
}
.modal-content {
  background: var(--bg-base-secondary); padding: 0; border-radius: var(--radius-16);
  width: 90%; max-height: 80vh; overflow-y: auto;
  box-shadow: var(--shadow-xl); border: 1px solid var(--border-neutral-l1);
  animation: modalPop var(--t-enter) backwards;
}
@keyframes modalPop {
  from { opacity: 0; transform: translateY(12px) scale(0.97); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}
.modal-content h3 { margin: 0; font-size: var(--heading-xs-font-size, 13px); font-weight: 600; padding: 16px 24px; border-bottom: 1px solid var(--border-neutral-l1); }
.modal-content .key-group { padding: 16px 24px; }
.modal-content .key-group:last-of-type { padding-bottom: 8px; }
.modal-content > div:last-child { padding: 12px 24px; border-top: 1px solid var(--border-neutral-l1); display: flex; gap: 8px; }

.sub-tab-bar { display: flex; gap: 4px; flex-wrap: wrap; }
.sub-tab-btn {
  padding: 8px 14px; font-size: var(--body-sm-font-size, 11px); font-weight: 500;
  border: 1px solid transparent; border-radius: var(--radius-full);
  background: transparent; cursor: pointer; color: var(--text-tertiary);
  transition: background-color var(--transition-fast), color var(--transition-fast), transform var(--t-press);
}
.sub-tab-btn.active { background: var(--bg-brand); color: var(--text-onbrand); border-color: var(--border-brand); }
.sub-tab-btn:hover:not(.active) { background: var(--bg-overlay-l2); color: var(--text-default); }
.sub-tab-btn:active { transform: scale(0.95); }

.edit-input {
  width: 100%; padding: 9px 12px;
  border: 1px solid var(--border-color); border-radius: var(--radius-4);
  background: var(--bg-color); color: var(--text-color);
  font-size: 0.84rem; font-family: inherit;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast); resize: vertical;
}
.edit-input:focus {
  outline: none; border-color: var(--primary-color);
  box-shadow: 0 0 0 3px var(--primary-light);
}

.mini-select {
  padding: 8px 10px; border: 1px solid var(--border-color);
  border-radius: var(--radius-4); background: var(--bg-color);
  color: var(--text-color); font-size: 0.8rem; cursor: pointer;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.add-item-btn {
  width: 100%; padding: 10px; border: 1.5px dashed var(--border-color);
  background: transparent; color: var(--text-muted);
  border-radius: var(--radius-10); cursor: pointer;
  font-size: 0.82rem; margin-top: 8px; font-weight: 500;
  transition: background-color var(--transition-fast), color var(--transition-fast),
              border-color var(--transition-fast), transform var(--t-press);
}
.add-item-btn:hover { color: var(--primary-color); border-color: var(--primary-color); background: var(--primary-light); }
.add-item-btn:active { transform: scale(0.98); }

.icon-btn.sm {
  display: inline-flex; align-items: center; padding: 5px 10px;
  border: 1px solid var(--border-color); border-radius: var(--radius-6);
  background: var(--bg-color); color: var(--text-secondary);
  cursor: pointer; font-size: 12px; font-weight: 500;
  transition: background-color var(--transition-fast), color var(--transition-fast),
              border-color var(--transition-fast), transform var(--t-press);
}
.icon-btn.sm:hover { background: var(--hover-bg); color: var(--text-color); border-color: var(--primary-color); }
.icon-btn.sm:active { transform: scale(0.95); }

/* ===== 云端同步：API 配置保险箱 ===== */
.sync-card {
  margin-top: var(--spacer-16);
  padding: var(--spacer-12);
  border: 1px solid var(--border-neutral-l1);
  border-radius: var(--radius-10);
  background: var(--bg-overlay-l1);
  display: flex; flex-direction: column; gap: var(--spacer-8);
}
.sync-card__head { display: flex; align-items: center; justify-content: space-between; gap: var(--spacer-8); }
.sync-card__title { display: inline-flex; align-items: center; gap: 6px; font-size: var(--body-base-font-size, 13px); font-weight: 600; color: var(--text-default); }
.sync-card__title svg { color: var(--text-brand); }
.sync-card__badge {
  padding: 2px 8px; border-radius: var(--radius-full);
  font-size: 10px; font-weight: 600; white-space: nowrap; flex-shrink: 0;
}
.sync-card__badge.is-safe { color: var(--status-success-default); background: var(--bg-brand-popup); }
.sync-card__badge.is-warn { color: var(--status-warning-default, #d97706); background: var(--status-warning-surface-l1, rgba(217, 119, 6, 0.12)); }
.sync-card__desc { margin: 0; font-size: 11px; line-height: 1.6; color: var(--text-tertiary); }

.sync-card__field { position: relative; display: flex; align-items: center; }
.sync-card__field input {
  width: 100%; height: 34px; padding: 0 34px 0 10px;
  border: 1px solid var(--border-neutral-l2);
  border-radius: var(--radius-6);
  background: var(--bg-base-secondary); color: var(--text-default);
  font-size: 12px; box-sizing: border-box;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}
.sync-card__field input:focus {
  outline: none; border-color: var(--border-brand);
  box-shadow: 0 0 0 3px var(--bg-brand-popup);
}
.sync-card__eye {
  position: absolute; right: 4px;
  display: inline-flex; align-items: center; justify-content: center;
  width: 26px; height: 26px; border: none; border-radius: var(--radius-4);
  background: transparent; color: var(--icon-secondary, var(--text-tertiary)); cursor: pointer;
  transition: background-color var(--transition-fast), color var(--transition-fast), transform var(--t-press);
}
.sync-card__eye:hover { color: var(--text-default); background: var(--bg-overlay-l2); }
.sync-card__eye:active { transform: scale(0.88); }

.sync-card__actions { display: flex; flex-wrap: wrap; gap: var(--spacer-6); }
.sync-btn {
  display: inline-flex; align-items: center; justify-content: center; gap: 5px;
  flex: 1; min-width: 104px; height: 32px; padding: 0 10px;
  border: 1px solid var(--border-neutral-l2); border-radius: var(--radius-6);
  background: var(--bg-base-secondary); color: var(--text-secondary);
  font-size: 12px; font-weight: 500; cursor: pointer; white-space: nowrap;
  transition: background-color var(--transition-fast), color var(--transition-fast),
              border-color var(--transition-fast), transform var(--t-press), opacity var(--transition-fast);
  -webkit-tap-highlight-color: transparent;
}
.sync-btn:hover:not(:disabled) { background: var(--bg-overlay-l2); color: var(--text-default); border-color: var(--border-neutral-l2); }
.sync-btn:active:not(:disabled) { transform: scale(0.96); }
.sync-btn:disabled { opacity: .55; cursor: not-allowed; }
.sync-btn--primary { background: var(--bg-brand); color: var(--text-onbrand); border-color: var(--border-brand); }
.sync-btn--primary:hover:not(:disabled) { background: var(--bg-brand); color: var(--text-onbrand); opacity: .9; }
.sync-btn--ghost { flex: 0 0 auto; min-width: 0; background: transparent; border-color: transparent; color: var(--text-tertiary); }
.sync-btn--ghost:hover:not(:disabled) { background: var(--bg-overlay-l2); color: var(--text-default); }

.sync-card__status { margin: 0; font-size: 11px; line-height: 1.6; }
.sync-card__status.is-info { color: var(--text-tertiary); }
.sync-card__status.is-success { color: var(--status-success-default); }
.sync-card__status.is-error { color: var(--status-error-default); }

@media (prefers-reduced-motion: reduce) {
  .sync-btn, .sync-card__eye { transition: none !important; }
}
</style>
