# Capacitor App 无法连接后端服务器 —— 排查经验总结

> 背景：Vue3 + Vite + Go 后端项目「走稿」用 Capacitor 打包成 Android App。
> App 内填写服务器地址后始终「无法连接 / 网络错误」，但**手机浏览器访问同一地址完全正常**。
> 经过 5 轮排查最终定位并修复。本文沉淀完整根因与排查方法，供同类问题快速复用。

---

## 一、现象

| 场景 | 结果 |
|------|------|
| 手机浏览器访问 `http://<服务器>:5173` | ✅ 正常打开 |
| App 内填写同一地址，「保存并检测」 | ❌ 连接失败 / 无声挂起 |
| App 内点登录 | ❌ 「网络请求失败」 |

**关键特征：网页正常 ≠ App 正常。** 这是理解一切问题的起点。

---

## 二、为什么「网页正常 App 连不上」

网页版与 App 版有本质区别：

```
网页版：页面和 API 同源（都在同一台服务器）→ 不触发 CORS，无混合内容问题
App 版：页面在本地 WebView（http://localhost），API 在远程服务器 → 跨域 + 跨协议
```

WebView 对「本地页面 → 远程 http 服务器」的请求存在**多层安全限制**，任何一层拦截都会导致失败，而手机浏览器（直接访问 http 页面）完全不受影响。

---

## 三、五层根因（按实际排查顺序）

### 第 1 层：混合内容拦截（Mixed Content）

**问题**：Capacitor 默认用 `https://localhost` 加载本地页面。https 页面请求 `http://` 的服务器属于「混合内容」，WebView 默认策略 `MIXED_CONTENT_NEVER_ALLOW` 直接拦截。

**修复**（`capacitor.config.ts`）：
```ts
androidScheme: 'http',   // 页面改以 http://localhost 加载，http→http 不再触发混合内容
```

**经验**：Android 的 `usesCleartextTraffic="true"`（允许明文流量）和混合内容拦截是**两码事**，都要处理。

### 第 2 层：CORS 配置非法（* + credentials）

**问题**：后端返回
```
Access-Control-Allow-Origin: *
Access-Control-Allow-Credentials: true
```
按 CORS 规范，**Allow-Credentials 为 true 时 Allow-Origin 不允许用 `*`**，必须回显具体来源。这个非法组合会被 WebView 直接拒绝响应——请求到达了服务器，但 App 收不到响应。

**为什么网页正常**：网页版是同源请求，根本不触发 CORS 检查。

**修复**（后端 main.go）：
```go
origin := c.GetHeader("Origin")
if origin != "" {
    c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
    c.Writer.Header().Add("Vary", "Origin")
} else {
    c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
}
```

**验证方法**（服务器上）：
```bash
# GET（简单请求）
curl -s -i -H "Origin: http://localhost" http://127.0.0.1:5173/api/auth/check
# OPTIONS 预检（POST/PUT 等非简单请求必须测！）
curl -s -i -X OPTIONS -H "Origin: http://localhost" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: content-type" \
  http://127.0.0.1:5173/api/auth/login
```
**注意**：GET 和 OPTIONS 预检都要测。登录（POST + JSON）会触发预检，与 GET 路径不同。

### 第 3 层：服务器地址没保存成功

**问题**：输入框用 `@change` 触发保存（失焦/回车才触发）。用户填完地址**直接点登录**时地址还没写入 localStorage，请求走了相对路径 → 指向本地 WebView → 失败。

**修复**：`@input` 边输入边保存，点登录前地址必然已持久化：
```ts
const saveServerUrlSilent = () => {
  localStorage.setItem('server_url', serverUrl.value.trim())
}
```

### 第 4 层：fetch 无超时导致「无声挂起」

**问题**：连接检测的 fetch 没有超时。请求一旦挂起（网络被卡、DNS 慢等），UI 永远停在「检测中...」，用户以为「什么都不显示 / 没反应」，无法定位。

**修复**：AbortController 10 秒超时，明确报「超时」还是「失败」：
```ts
const controller = new AbortController()
const timer = setTimeout(() => controller.abort(), 10000)
try {
  const res = await fetch(url, { signal: controller.signal })
  ...
} catch (e) {
  if (e?.name === 'AbortError') { /* 超时提示 */ }
}
```

### 第 5 层：地址格式缺失协议

**问题**：用户漏写 `http://`（如 `129.204.12.80:5173`）→ 拼出的 URL 非法 → 请求失败。

**修复**：地址规范化，缺失协议自动补 `http://`，去掉末尾斜杠：
```ts
const normalizeBase = (raw: string): string => {
  let v = raw.trim().replace(/\/+$/, '')
  if (v && !/^https?:\/\//i.test(v)) v = 'http://' + v
  return v
}
```

### 终极方案：启用 CapacitorHttp 原生网络

**问题**：即使以上全修，WebView 的 fetch 仍可能因机型、WebView 版本差异出问题。

**一劳永逸**：启用 Capacitor 原生 HTTP，App 内所有 fetch 走 **Android 原生网络层（OkHttp）**，**彻底绕过 WebView 的 CORS / 混合内容 / cleartext 等全部限制**：
```ts
plugins: {
  CapacitorHttp: { enabled: true },
},
```
配合前端 fetch 前缀包装（把相对 `/api` 转成用户配置的绝对地址），App 内请求即不再受任何 WebView 网络策略约束。**这是解决 App 连不上服务器的最终手段。**

---

## 四、排查清单（下次遇到直接用）

按顺序检查，每层都可能单独致因：

- [ ] **手机浏览器先测**：`http://<服务器>:5173` 能否打开？不能 → 服务器/网络/防火墙问题，与 App 无关
- [ ] **混合内容**：Capacitor 页面 scheme 是否与服务器协议一致？`androidScheme: 'http'`（服务器是 http 时）
- [ ] **Cleartext**：`AndroidManifest.xml` 是否 `android:usesCleartextTraffic="true"`
- [ ] **CORS**：`Allow-Origin` 是否回显具体 Origin（不能是 `*` 且同时带 credentials）？GET 和 OPTIONS 预检都测
- [ ] **地址保存**：输入框是否边输入边保存？直接点登录时地址是否已写入？
- [ ] **超时提示**：连接检测是否有 10s 超时，避免无声挂起
- [ ] **地址规范化**：漏写 `http://` 是否自动补齐
- [ ] **终极手段**：启用 `CapacitorHttp.enabled=true` 走原生网络，绕开所有 WebView 限制

---

## 五、经验教训

1. **「网页正常」不能推导「App 正常」**——同源 vs 跨域是两个世界，App 的 WebView 有多层安全限制。
2. **排查要有「可见性」**：连接检测要显示**实际请求的完整 URL 和错误详情**，否则只能盲猜。
3. **CORS 是 Web 后端最常见的坑**：`*` + credentials 非法组合很隐蔽，且只有跨域请求才暴露。
4. **服务器端必须实测**：用 curl 模拟 App 的 Origin 验证 GET 与 OPTIONS 预检，不能只看网页能打开。
5. **多轮修改要追踪用户实际装的版本**：App 必须「卸载重装」才会清掉残留的 localStorage 旧数据（如错误的服务器地址）。
6. **尽早启用 CapacitorHttp**：如果产品形态是「用户自填服务器地址」的 App，原生 HTTP 从一开始就该启用，能省去大量 WebView 兼容性排查。
7. **给用户明确反馈**：任何网络操作都要有明确的「成功/失败/超时」三态，避免"无声"状态让人无法判断。

---

## 六、相关文件

| 文件 | 作用 |
|------|------|
| `frontend/capacitor.config.ts` | androidScheme、CapacitorHttp 配置 |
| `frontend/src/utils/api.ts` | 服务器地址读取与规范化 |
| `frontend/src/main.ts` | fetch 全局前缀包装 |
| `frontend/src/views/LoginView.vue` | 登录页连接检测与诊断 |
| `backend/main.go` | CORS 中间件（动态回显 Origin） |
| `frontend/android/app/src/main/AndroidManifest.xml` | usesCleartextTraffic |
