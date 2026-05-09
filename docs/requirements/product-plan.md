# 📋 灰烬协议 (Ashen-Protocol) 产品落地执行方案

## 一、核心价值主张

**一站式运维查询工作台** —— 将分散的 CLI 脚本整合为可视化 Web 界面,实现:
- **零记忆成本**: 不用记脚本名,看界面就知道能做什么
- **开箱即用**: 输入参数即出结果,省去命令行拼写和格式记忆
- **可扩展架构**: 新增脚本/功能只需配置文件,无需改代码
- **跨平台部署**: 纯 Go 单二进制文件,随处运行
- **寂灭美学**: 独特的视觉风格,符合技术极客审美

---

## 二、最小可行性产品 (MVP) 功能列表

### ✅ 第一版必须具备的核心功能

| 模块 | 功能点 | 优先级 | 说明 |
|------|--------|--------|------|
| **系统框架** | 启动加载序列 | P0 | 展示“熵值收敛中...”等加载文案 |
| **系统框架** | 就绪状态展示 | P0 | 显示“灰烬协议”欢迎语和副标题 |
| **界面布局** | Banner 大类筛选 | P0 | 顶部展示分类标签 |
| **界面布局** | 左侧功能列表 | P0 | 按分类展示工具列表 |
| **界面布局** | 右侧操作区 | P0 | 表单输入和结果展示 |
| **功能展示** | 卡片式工具列表 | P0 | 展示所有可用工具 |
| **功能展示** | 分类导航 | P0 | 物流同步 / 交易 / 风控 等分类 |
| **功能展示** | 关键词搜索 | P1 | 输入框实时过滤功能卡片 |
| **参数输入** | 动态表单渲染 | P0 | 根据工具配置自动生成输入框 |
| **参数输入** | 参数校验 | P1 | 前端正则校验(单号格式/手机号等) |
| **结果展示** | 格式化输出 | P0 | 结构化展示返回结果 |
| **结果展示** | 一键复制 | P1 | 复制结果到剪贴板 |
| **结果展示** | 自毁式缓存 | P1 | 关闭窗口后清除结果 |
| **脚本管理** | 配置文件驱动 | P0 | YAML 配置工具元数据 |
| **系统功能** | 执行日志 | P2 | 记录每次查询的参数和结果状态 |
| **系统功能** | 静默报错 | P1 | 脚本报错时在状态栏显示 |

### ❌ MVP 阶段剔除的伪需求

| 功能 | 剔除原因 | 替代方案 |
|------|----------|----------|
| 页面配置新增脚本 | MVP 过度设计,改配置文件即可 | 编辑 YAML 配置文件 |
| 多用户权限系统 | 个人工具,无需权限隔离 | 基础 HTTP Auth 即可 |
| 历史记录数据库存储 | 与“自毁式缓存”理念冲突 | 仅内存存储,关闭即清除 |
| 实时进度推送 | 查询脚本通常秒级完成 | 简单 loading 状态 |
| 导出 Excel/PDF | 非核心场景,复制文本即可 | 后续按需迭代 |

---

## 三、用户路径设计

```
┌─────────────────────────────────────────────────────────┐
│                    完整用户链路                           │
└─────────────────────────────────────────────────────────┘

[1] 启动应用
    │
    ├─ 显示加载序列
    │  “熵值收敛中... 正在剥离冗余信息...”
    │  “火种熄灭，灰烬沉降。”
    │
[2] 就绪状态
    │
    ├─ 显示欢迎界面
    │  Ashen-Protocol // 灰烬协议
    │  “万物终将燃尽，唯有真相永存。”
    │  欢迎回来，余烬守望者。
    │  逻辑回路已冰封，指令集随时待命。请指引你的最后一道微光。
    │
[3] 选择分类
    │
    ├─ 点击 Banner 上的分类标签
    │  [全部] [物流同步] [交易] [风控] [会员]
    │
[4] 选择工具
    │
    ├─ 点击左侧功能列表中的工具
    │  ▼ 物流同步
    │    ○ 中通物流同步
    │    ○ 顺丰物流同步
    │
[5] 输入参数
    │
    ├─ 在右侧操作区填写表单
    │  ┌─────────────────────────────┐
    │  │ 物流单号                     │
    │  │ ┌─────────────────────┐    │
    │  │ │ 75501234567890     │    │
    │  │ └─────────────────────┘    │
    │  └─────────────────────────────┘
    │
[6] 执行查询
    │
    ├─ 点击“执行”按钮 (橙色高亮)
    │  🚀 执行查询
    │
[7] 查看结果
    │
    ├─ 结果展示在右侧区域
    │  ✅ 初始同步成功 (共2个单号)
    │  ✅ 订阅成功 (手机尾号: 5678)
    │  ┌─────────────────────────────┐
    │  │  📋 复制结果                  │
    │  └─────────────────────────────┘
    │
[8] 关闭窗口
    │
    ├─ 自毁式缓存生效
    │  结果数据被物理抹除,不留痕迹
```

---

## 四、技术可行性评估

### 技术栈选型

```
┌─────────────────────────────────────────────────────────┐
│                    技术架构                               │
└─────────────────────────────────────────────────────────┘

前端层:
  ├─ 纯 HTML + CSS + 原生 JavaScript (零构建工具)
  ├─ 等宽字体: JetBrains Mono 或 Cascadia Code
  └─ 响应式设计,支持移动端

后端层:
  ├─ Go 1.21+
  ├─ Gin Web Framework (轻量级路由)
  └─ 标准库:
      ├─ net/http (HTTP 客户端调用外部 API)
      ├─ encoding/yaml (配置解析)
      ├─ os/exec (执行脚本)
      └─ log (日志记录)

配置层:
  └─ manifest.ash (YAML 格式,工具元数据配置)

脚本层:
  └─ Go 编写的可执行文件 (编译后)
```

### 关键技术实现

#### 1. 配置驱动架构 (manifest.ash)

```yaml
# config/manifest.ash
version: "1.0"

categories:
  - id: "logistics"
    name: "物流同步"
    icon: "🚚"
  - id: "trade"
    name: "交易"
    icon: "💳"
  - id: "risk"
    name: "风控"
    icon: "🛡️"
  - id: "member"
    name: "会员"
    icon: "👤"

tools:
  - id: "zto_sync"
    name: "中通物流同步"
    category: "logistics"
    description: "同步中通物流轨迹并订阅推送通知"
    script: "scripts/sync_zto"
    script_type: "go"
    params:
      - key: "tracking_numbers"
        label: "物流单号"
        type: "textarea"
        placeholder: "多个单号用逗号或换行分隔"
        required: true
        validation:
          pattern: "^\d{12,15}$"
          message: "单号格式错误,应为12-15位数字"
          split_by: [",", "\n"]
      - key: "mobile_phone"
        label: "手机号后4位"
        type: "text"
        placeholder: "选填,用于订阅通知"
        required: false
        validation:
          pattern: "^\d{4}$"
          message: "请输入4位数字"
    output:
      format: "text"
      success_patterns:
        - "✅"
        - "成功"
      error_patterns:
        - "❌"
        - "失败"
```

#### 2. 脚本执行引擎

```go
// internal/executor/executor.go
type ScriptExecutor struct {
    BaseDir string
}

func (e *ScriptExecutor) Execute(toolConfig ToolConfig, params map[string]string) (string, error) {
    var cmd *exec.Cmd
    
    switch toolConfig.ScriptType {
    case "go":
        // Go 脚本编译为独立二进制后直接调用
        args := paramsToArgs(params)
        cmd = exec.Command(filepath.Join(e.BaseDir, toolConfig.Script), args...)
    case "python":
        // 兼容现有 Python 脚本
        args := paramsToArgs(params)
        cmd = exec.Command("python3", filepath.Join(e.BaseDir, toolConfig.Script))
        cmd.Args = append(cmd.Args, args...)
    }
    
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    
    err := cmd.Run()
    if err != nil {
        return stderr.String(), err
    }
    
    return stdout.String(), nil
}
```

#### 3. 前端自毁式缓存

```javascript
// web/js/app.js
// 自毁式缓存: 关闭窗口时清除所有结果数据
window.addEventListener('beforeunload', function() {
    // 清除 localStorage 中的结果数据
    localStorage.removeItem('ashen_results');
    localStorage.removeItem('ashen_history');
    
    // 清除内存中的数据
    window.ashenResults = null;
    window.ashenHistory = null;
});

// 静默报错处理
function handleError(message) {
    // 在状态栏显示错误信息
    const statusBar = document.getElementById('status-bar');
    statusBar.textContent = '逻辑坍塌，火种熄灭。';
    statusBar.dataset.error = message;
    statusBar.classList.add('error');
    
    // 3秒后自动清除
    setTimeout(() => {
        statusBar.textContent = '';
        statusBar.classList.remove('error');
    }, 3000);
}

// 点击状态栏查看详细错误
statusBar.addEventListener('click', function() {
    if (this.dataset.error) {
        alert(this.dataset.error);
    }
});
```

#### 4. 前端样式实现 (CSS)

```css
/* web/css/style.css */
:root {
    /* 余烬与死寂配色方案 */
    --color-void: #121212;     /* 主背景 - 接近纯黑 */
    --color-ash: #1E1E1E;       /* 次级背景 - 灰烬色 */
    --color-dust: #A0A0A0;       /* 主文字 - 尘埃灰 */
    --color-spark: #E67E22;      /* 装饰/高亮 - 枯叶橘 */
    --color-frost: #333333;      /* 边框线 - 深灰色 */
    
    /* 字体 */
    --font-mono: 'JetBrains Mono', 'Cascadia Code', monospace;
    
    /* 动效 */
    --transition-slow: 0.8s ease;
}

* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: var(--font-mono);
    background-color: var(--color-void);
    color: var(--color-dust);
    line-height: 1.6;
}

/* 启动加载序列 */
.loading-screen {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: var(--color-void);
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    z-index: 9999;
    transition: opacity var(--transition-slow);
}

.loading-text {
    font-size: 18px;
    margin-bottom: 20px;
    animation: fadeInOut 3s ease-in-out infinite;
}

@keyframes fadeInOut {
    0%, 100% { opacity: 0.3; }
    50% { opacity: 1; }
}

/* 就绪状态 */
.welcome-screen {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: var(--color-void);
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    z-index: 9998;
    transition: opacity var(--transition-slow);
}

.welcome-title {
    font-size: 36px;
    color: var(--color-spark);
    margin-bottom: 20px;
    font-weight: bold;
}

.welcome-subtitle {
    font-size: 16px;
    margin-bottom: 40px;
    text-align: center;
    max-width: 600px;
    line-height: 1.8;
}

/* 主布局 */
.app-container {
    display: grid;
    grid-template-rows: auto 1fr;
    grid-template-columns: 250px 1fr;
    height: 100vh;
    gap: 1px;
    background-color: var(--color-frost);
}

/* Banner 区域 */
.banner {
    grid-column: 1 / -1;
    background-color: var(--color-ash);
    padding: 20px;
    border-bottom: 1px solid var(--color-frost);
}

.category-tabs {
    display: flex;
    gap: 10px;
    margin-top: 15px;
}

.category-tab {
    padding: 8px 16px;
    background-color: var(--color-void);
    border: 1px solid var(--color-frost);
    border-radius: 4px;
    color: var(--color-dust);
    cursor: pointer;
    transition: all var(--transition-slow);
}

.category-tab:hover {
    border-color: var(--color-spark);
}

.category-tab.active {
    background-color: var(--color-spark);
    color: var(--color-void);
}

/* 左侧功能列表 */
.sidebar {
    background-color: var(--color-ash);
    padding: 20px;
    overflow-y: auto;
}

.tool-category {
    margin-bottom: 20px;
}

.category-header {
    font-size: 14px;
    font-weight: bold;
    margin-bottom: 10px;
    color: var(--color-spark);
    text-transform: uppercase;
    letter-spacing: 1px;
}

.tool-item {
    padding: 10px 15px;
    margin-bottom: 5px;
    background-color: var(--color-void);
    border: 1px solid var(--color-frost);
    border-radius: 4px;
    cursor: pointer;
    transition: all var(--transition-slow);
}

.tool-item:hover {
    border-color: var(--color-spark);
}

.tool-item.active {
    border-color: var(--color-spark);
    background-color: rgba(230, 126, 34, 0.1);
}

/* 右侧操作区 */
.main-content {
    background-color: var(--color-void);
    padding: 20px;
    overflow-y: auto;
}

.tool-form {
    background-color: var(--color-ash);
    padding: 20px;
    border-radius: 8px;
    margin-bottom: 20px;
}

.form-group {
    margin-bottom: 20px;
}

.form-label {
    display: block;
    margin-bottom: 8px;
    font-size: 14px;
    color: var(--color-dust);
}

.form-input,
.form-textarea {
    width: 100%;
    padding: 10px;
    background-color: var(--color-void);
    border: 1px solid var(--color-frost);
    border-radius: 4px;
    color: var(--color-dust);
    font-family: var(--font-mono);
    font-size: 14px;
    transition: border-color var(--transition-slow);
}

.form-input:focus,
.form-textarea:focus {
    outline: none;
    border-color: var(--color-spark);
}

.form-textarea {
    min-height: 100px;
    resize: vertical;
}

.execute-btn {
    padding: 12px 24px;
    background-color: var(--color-spark);
    color: var(--color-void);
    border: none;
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 14px;
    font-weight: bold;
    cursor: pointer;
    transition: all var(--transition-slow);
}

.execute-btn:hover {
    background-color: #d35400;
}

.execute-btn:disabled {
    background-color: var(--color-frost);
    cursor: not-allowed;
}

/* 结果展示 */
.result-container {
    background-color: var(--color-ash);
    padding: 20px;
    border-radius: 8px;
}

.result-header {
    font-size: 16px;
    font-weight: bold;
    margin-bottom: 15px;
    color: var(--color-spark);
}

.result-content {
    background-color: var(--color-void);
    padding: 15px;
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 14px;
    white-space: pre-wrap;
    line-height: 1.5;
}

.result-actions {
    margin-top: 15px;
    display: flex;
    gap: 10px;
}

.action-btn {
    padding: 8px 16px;
    background-color: var(--color-void);
    border: 1px solid var(--color-frost);
    border-radius: 4px;
    color: var(--color-dust);
    font-family: var(--font-mono);
    font-size: 12px;
    cursor: pointer;
    transition: all var(--transition-slow);
}

.action-btn:hover {
    border-color: var(--color-spark);
}

/* 状态栏 */
.status-bar {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    background-color: var(--color-ash);
    padding: 10px 20px;
    border-top: 1px solid var(--color-frost);
    font-size: 12px;
    color: var(--color-dust);
    text-align: center;
    cursor: pointer;
    transition: all var(--transition-slow);
}

.status-bar.error {
    color: var(--color-spark);
}

/* 响应式设计 */
@media (max-width: 768px) {
    .app-container {
        grid-template-columns: 1fr;
        grid-template-rows: auto auto 1fr;
    }
    
    .sidebar {
        grid-row: 2;
        max-height: 200px;
    }
    
    .main-content {
        grid-row: 3;
    }
}
```

### 技术可行性评估结果

| 功能 | 技术实现 | 可行性 | 备注 |
|------|----------|--------|------|
| 启动加载序列 | CSS 动画 + JavaScript | ✅ 可行 | 纯 CSS 动画实现 |
| 就绪状态展示 | HTML + CSS | ✅ 可行 | 静态内容渲染 |
| 界面布局 | CSS Grid + Flexbox | ✅ 可行 | 响应式设计 |
| 动态表单 | JavaScript + CSS | ✅ 可行 | 根据配置生成表单 |
| 结果展示 | HTML + CSS | ✅ 可行 | 格式化文本展示 |
| 自毁式缓存 | JavaScript | ✅ 可行 | beforeunload 事件 |
| 静默报错 | JavaScript + CSS | ✅ 可行 | 状态栏显示 |
| 脚本执行 | Go os/exec | ✅ 可行 | 执行编译后的二进制文件 |
| 配置解析 | Go encoding/yaml | ✅ 可行 | YAML 配置文件解析 |
| 跨平台编译 | Go 交叉编译 | ✅ 可行 | GOOS/GOARCH 环境变量 |

**结论**: 所有功能均可通过纯 CSS + JavaScript + Go 实现,无需额外第三方库。

---

## 五、项目结构设计

```
Ashen-Protocol/                  # 项目根目录
├── cmd/                         # 可执行程序入口
│   ├── web/                     # Web 服务
│   │   └── main.go              # 主入口
│   └── Crematorium/             # 火化炉 (脚本源码)
│       ├── sync_zto/            # 中通物流同步
│       │   └── main.go
│       ├── sync_sf/             # 顺丰物流同步
│       │   └── main.go
│       ├── sync_kuaidi100/      # 快递100同步
│       │   └── main.go
│       ├── risk_control/        # 风控查询
│       │   └── main.go
│       └── member_downgrade/    # 会员降级查询
│           └── main.go
├── internal/                    # 内部共享代码
│   ├── executor/                # 脚本执行引擎
│   │   └── executor.go
│   ├── config/                  # 配置加载
│   │   └── loader.go
│   └── middleware/              # 中间件
│       └── middleware.go
├── web/                         # 前端静态资源
│   ├── index.html               # 主页面
│   ├── css/
│   │   └── style.css            # 样式文件
│   └── js/
│       └── app.js               # 前端逻辑
├── config/                      # 配置文件
│   └── manifest.ash             # 灰烬清单 (YAML)
├── dist/                        # 构建产物 (gitignore)
│   ├── Ashen-Protocol           # Web 主程序
│   └── scripts/                 # 查询脚本二进制
│       ├── sync_zto
│       ├── sync_sf
│       ├── sync_kuaidi100
│       ├── risk_control
│       └── member_downgrade
├── Makefile                     # 构建脚本
├── go.mod                       # Go 模块文件
└── README.md                    # 项目说明
```

---

## 六、构建与部署

### 构建流程

```bash
# 编译所有查询脚本
make build-scripts

# 编译 Web 服务
make build-web

# 完整构建
make build

# 清理
make clean
```

### Makefile 示例

```makefile
.PHONY: build build-scripts build-web clean

# 编译所有查询脚本
build-scripts:
	@echo "火化炉预热中..."
	mkdir -p dist/scripts
	go build -o dist/scripts/sync_zto ./cmd/Crematorium/sync_zto
	go build -o dist/scripts/sync_sf ./cmd/Crematorium/sync_sf
	go build -o dist/scripts/sync_kuaidi100 ./cmd/Crematorium/sync_kuaidi100
	go build -o dist/scripts/risk_control ./cmd/Crematorium/risk_control
	go build -o dist/scripts/member_downgrade ./cmd/Crematorium/member_downgrade
	@echo "火化完成，灰烬就绪。"

# 编译 Web 服务
build-web:
	@echo "逻辑回路激活中..."
	go build -o dist/Ashen-Protocol ./cmd/web
	@echo "核心协议已启动。"

# 完整构建
build: build-scripts build-web
	@echo "\n🧪 灰烬协议构建完成 🧪"
	@echo "产物位置: dist/Ashen-Protocol"
	@echo "脚本位置: dist/scripts/"

# 清理
clean:
	@echo "熵值重置中..."
	rm -rf dist/
	@echo "一切归寂。"
```

### 交叉编译

```bash
# macOS 编译
GOOS=darwin GOARCH=amd64 make build

# Linux 编译
GOOS=linux GOARCH=amd64 make build

# Windows 编译
GOOS=windows GOARCH=amd64 make build

# ARM 平台 (树莓派等)
GOOS=linux GOARCH=arm64 make build
```

### 部署方式

```bash
# 本地运行
./dist/Ashen-Protocol

# 后台运行 (Linux)
nohup ./dist/Ashen-Protocol > ashen.log 2>&1 &

# 系统服务 (Linux)
# 创建 systemd 服务文件
```

---

## 七、MVP 实施路线图

| 阶段 | 周期 | 交付物 | 关键点 |
|------|------|--------|--------|
| **P0: 基础框架** | 2-3天 | Go+Gin 项目骨架 + 前端基础 | 配置文件解析,路由设计,启动序列 |
| **P1: 核心功能** | 3-4天 | 2个工具可用 (物流+查询) | 脚本执行引擎,参数传递,结果展示 |
| **P2: 前端完善** | 2-3天 | 完整 UI + 所有工具接入 | 表单生成,自毁式缓存,静默报错 |
| **P3: 体验优化** | 1-2天 | 搜索/复制/动画/错误处理 | 防抖,脱敏,超时控制,响应式 |
| **P4: 部署测试** | 1天 | 跨平台编译 + 部署脚本 | 交叉编译,启动脚本,README |

---

## 八、风险与应对策略

### 🚨 风险 1: Go 脚本编译失败

**场景**: 新脚本编译时依赖缺失或语法错误
**应对**: 
- Makefile 增加编译检查
- 提供编译失败的详细错误信息
- 保留 Python 脚本作为 fallback

### 🚨 风险 2: 外部 API 限流

**场景**: 批量查询时触发外部 API 频率限制
**应对**:
- 实现请求间隔控制 (200ms)
- 指数退避重试机制
- 前端显示排队状态

### 🚨 风险 3: 配置文件格式错误

**场景**: 手动编辑 manifest.ash 时格式错误
**应对**:
- 启动时配置校验
- 提供配置错误的详细提示
- 配置热更新失败时回滚到旧配置

### 🚨 风险 4: 脚本权限问题

**场景**: 编译后的脚本没有执行权限
**应对**:
- Makefile 自动设置执行权限
- 启动时检查脚本权限
- 提供权限修复提示

### 🚨 风险 5: 前端缓存清理失败

**场景**: 自毁式缓存在某些浏览器中不生效
**应对**:
- 多浏览器测试
- 提供手动清理按钮
- 定期清理 localStorage

---

## 九、未来扩展计划

| 阶段 | 功能 | 说明 |
|------|------|------|
| **V2.0** | 脚本管理界面 | 可视化配置新增脚本 |
| **V2.0** | 历史记录 | 可选的持久化历史记录 |
| **V2.1** | 批量操作 | 同时执行多个工具 |
| **V2.1** | 自定义主题 | 支持明亮/暗黑模式 |
| **V2.2** | API 接口 | 提供 REST API 供其他系统调用 |
| **V2.2** | 插件系统 | 支持第三方插件扩展 |

---

## 十、总结

**灰烬协议 (Ashen-Protocol)** 是一个专为技术极客设计的运维工具平台,通过配置驱动的架构和独特的视觉风格,为用户提供一站式的脚本管理和执行体验。

**核心优势**:
- **零依赖部署**: Go 单二进制文件,跨平台支持
- **配置驱动**: YAML 配置文件,无需改代码即可扩展
- **寂灭美学**: 独特的视觉风格,符合技术极客审美
- **自毁式缓存**: 保护隐私,不留痕迹
- **纯原生实现**: 纯 CSS + JavaScript + Go,无第三方依赖

**实施建议**:
1. 按照 MVP 路线图逐步实现功能
2. 优先完成核心的脚本执行和前端界面
3. 重点测试跨平台编译和部署
4. 保持代码简洁,符合“寂灭”主题

---

**🔥 灰烬协议，准备就绪。万物终将燃尽，唯有真相永存。 🔥**