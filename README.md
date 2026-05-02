# AI Writer —— 智能小说创作助手

> 一款基于大语言模型的专业级长篇小说写作工具。深度融合 DeepSeek / OpenAI / Claude / 通义千问等多供应商 AI，提供世界书管理、文风 Mod 注入、角色图鉴、插画生成、记录官自动摘要等完整创作流水线。

---

## ✨ 核心特色

### 🧠 多供应商 AI 引擎

支持 **DeepSeek** / **OpenAI** / **Anthropic Claude** / **通义千问** / **自定义 API**，可同时配置多供应商 API Key，一键切换。

* **思考模式（Reasoning / Extended Thinking）**：按供应商原生格式注入
  * DeepSeek：`thinking` + `reasoning_effort`
  * Anthropic：`thinking` + `output_config.effort` + `budget_tokens`
  * OpenAI：`reasoning_effort`
  * Qwen：`enable_thinking` + `reasoning_effort`
  * 三档强度控制（中/高/极），自动兼容映射 `low/medium→high`、`xhigh→max`
* **前缀续写（Prefill）**：按供应商原生格式注入（DeepSeek `prefix` 参数 / 其他通过 assistant 消息）
* **独立快捷模型**：记录官可配置不同于主模型的 AI

### 📚 大一统世界书（Worldbook）

将 **世界设定 / 角色图鉴 / 地图地点 / 底层逻辑 / 文笔要求** 统一为世界书条目管理：

* **PRI 优先级注入**：数字越小优先级越高，自动排序注入上下文
* **三种加载方式**：关键字触发 / 全局常驻 / 轮询加载
* **设定仓库**：条目存入全局仓库，跨书一键导入
* **触发词扩展**：支持多个同义词作为触发条件
* **插画配图**：本地上传 + AI 生图，卡片左图右文布局，全局开关控制

### 🎭 MOD 文风控制系统

独立的侧边栏功能区，通过 **三明治注入策略** 精确控制 AI 输出：

```
┌─────────────────────────────────┐
│  ① System Prompt                │  ← Jailbreak + Persona + Mod 覆盖 + 违禁词 + Worldbook
├─────────────────────────────────┤
│  ② Few-Shot 范例（伪装历史）      │  ← 解析 [User]/[Assistant] 格式的范例对话
├─────────────────────────────────┤
│  ③ 真实对话历史                  │
├─────────────────────────────────┤
│  ④ Author's Note + 导演提示      │  ← 关键词匹配触发场景导演提示
├─────────────────────────────────┤
│  ⑤ 用户输入 + 感官覆盖           │
├─────────────────────────────────┤
│  ⑥ Pre-fill 引导词              │
└─────────────────────────────────┘
```

每个 Mod 六个字段：文风覆盖指令 / 违禁词 / 范例对话 / 感官覆盖 / 导演提示 / 优先级。一键导出到全局预设仓库，跨书复用。

### 📝 记录官（Recorder）

自动化章节管理助手：

* **章节快照**：自动生成时间、地点、出场人物、梗概、伏笔等结构化总结
* **人物自动提取**：从新章节识别新角色并生成详情卡片入库
* **人物状态更新**：追踪已有角色章节中状态变化并追加更新记录
* **地图智能更新**：自动识别地点状态变化并更新地图卡
* **全局梗概精炼**：AI 深度提炼超长线剧情核心纲要
* **可自定义更新模板**：人物/地图的状态更新提取模板、字数上限均可自由编辑，适配不同书籍风格

---

## 🏗️ 技术架构

| 层级 | 技术栈 |
|------|--------|
| 后端 | **Go** + Gin + GORM + SQLite (Glebarez 纯 Go) |
| 前端 | **Vue 3** + TypeScript + Vite 8 + Vue Router |
| AI 协议 | OpenAI-compatible Chat Completions API |
| 数据库 | SQLite（单文件，零配置，便携） |

* 单二进制部署 + 前端静态资源
* 前后端分离开发，Vite 代理到 Go 后端
* 完整 JSON 导入导出灾备

---

## 🚀 快速开始

### 环境要求

* **Go** ≥ 1.25
* **Node.js** ≥ 18（仅开发/构建前端时）

### 开发模式

```bash
# 后端
cd backend
go run main.go            # → http://localhost:5173

# 前端
cd frontend
npm install && npm run dev  # → http://localhost:5174
```

### 生产构建

```bash
# 前端
cd frontend && npm run build

# 后端
cd backend
go build -o aiwriter.exe .                        # Windows
GOOS=linux GOARCH=amd64 go build -o aiwriter .    # Linux
```

将 `aiwriter` + `frontend/dist/` 上传服务器即可。

---

## 📁 项目结构

```
AI WRITER/
├── backend/               # Go 后端
│   ├── main.go            # 主入口
│   └── deployment/        # 部署脚本
├── frontend/              # Vue 3 前端
│   └── src/views/
│       ├── WorkspaceView.vue  # 核心工作区
│       ├── HomeView.vue       # 书架首页
│       └── LoginView.vue      # 登录页
├── deploy/                # 编译产物
│   ├── aiwriter           # Linux 可执行
│   ├── aiwriter.exe       # Windows 可执行
│   └── dist/              # 前端构建
└── README.md
```

---

## 📋 功能一览

| 模块 | 功能 |
|------|------|
| **模型** | 多供应商切换、快捷模型、思考模式（三档强度）、创作参数调节 |
| **章节** | 章节管理、剧情大纲、开始节点、章节快照 |
| **梗概** | 全局梗概、AI 精炼剧情纲要、快照展示 |
| **世界书** | 世界设定 / 角色图鉴 / 地图地点 / 底层逻辑 / 文笔要求 |
| **人设** | 越狱层、基础人设、本书约束、作者注、预填内容 |
| **文风 Mod** | Few-Shot 范例、违禁词、感官覆盖、导演提示、全局预设 |
| **记录官** | 自动快照、角色提取、状态更新、地图更新、梗概精炼、可定义更新模板 |
| **插画** | 本地上传、AI 生图、卡片缩略图、全局开关 |
| **数据** | JSON 导出/导入、预设仓库、跨书复用 |

---

## 🎯 设计理念

* **写作为核心**：围绕长篇小说创作流程，不做通用聊天
* **三明治注入**：系统提示词顶层 → 伪装历史 → Author's Note 底层的分层策略
* **跨书复用**：世界书条目、Mod 均可存入全局仓库
* **便携优先**：SQLite 单文件数据库，即开即用
* **隐私至上**：API Key 存浏览器 localStorage，后端仅代理转发

---

## 📄 License

MIT License
