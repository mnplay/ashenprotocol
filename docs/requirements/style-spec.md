# 项目统一风格规范 - 基于现有 style.css

## 一、视觉风格体系

### 1.1 色彩系统（已有，需严格遵守）

```css
/* 核心色彩变量 - 不可新增其他色系 */
--color-void: #121212;      /* 主背景 - 虚空黑 */
--color-ash: #1e1e1e;       /* 表面背景 - 灰烬灰 */
--color-frost: #333333;     /* 浅分割线 */
--color-light-frost: #444444; /* 深分割线 */
--color-dust: #c0c0c0;      /* 主文字 - 尘白 */
--color-light-dust: #e0e0e0; /* 强调文字 */
--color-spark: #e67e22;     /* 强调色 - 火星橙 */
--color-spark-dark: #d35400; /* 强调色深色 */
```

**禁止使用的颜色**：任何蓝色、绿色、红色、紫色、粉色、渐变色

### 1.2 字体系统

```css
--font-mono: "JetBrains Mono", "Cascadia Code", "SF Mono", monospace;
```

- **强制**：所有文字必须使用 `var(--font-mono)`
- **行高**：1.5 - 1.6
- **字号**：12px, 14px, 16px, 18px, 20px, 24px, 36px

### 1.3 间距与圆角

- **圆角标准**：4px, 6px, 8px, 12px（禁止使用其他值）
- **过渡动画**：仅使用 `var(--transition-slow): 0.8s ease`
- **间距网格**：4px, 8px, 12px, 15px, 16px, 20px, 24px, 30px, 40px

### 1.4 组件样式标准

| 组件 | 背景 | 边框 | 悬浮效果 |
|------|------|------|----------|
| 按钮（主） | `--color-spark` | 无 | `--color-spark-dark` |
| 按钮（次） | `--color-void` | `1px solid --color-frost` | `border-color: --color-spark` |
| 输入框 | `--color-void` | `1px solid --color-frost` | `border-color: --color-spark` + 阴影 |
| 卡片 | `--color-ash` | `1px solid --color-frost/light-frost` | - |
| 标签页 | `--color-void` | `1px solid --color-frost` | `border-color: --color-spark` |

## 二、文案风格规范（新增）

所有面向用户的文案（提示、错误、成功、加载、空状态等）必须遵循以下风格：

### 2.1 语气基调

- 冷静、克制、极简
- 不使用感叹号（紧急错误除外）
- 不使用表情符号
- 不使用"亲"、"哦"、"啦"等语气词
- 不卖萌、不幽默、不热情

### 2.2 文案模板

#### 加载状态
```
[loading...]
正在初始化
处理中，请稍候
```

#### 成功反馈
```
操作成功
已保存
已完成
```

#### 错误反馈
```
操作失败：[具体原因]
请求超时，请重试
数据格式错误
权限不足
```

#### 空状态
```
暂无数据
未找到匹配结果
请选择一个工具
```

#### 确认/警告
```
确认执行此操作？
此操作不可撤销
```

#### 占位符文案
```
请输入...
请选择...
搜索...
```

### 2.3 禁止使用的文案风格

❌ "恭喜！操作成功啦～"  
❌ "哎呀，出错了呢"  
❌ "请稍后再试哦"  
❌ "加载中，请耐心等待..."  
❌ "暂无数据，快去添加吧～"  
❌ 任何中文感叹号后的语气词  
❌ 任何带有服务性质的词语（"客服"、"助手"、"小帮"等）

### 2.4 文案格式规范

- 中文文案使用全角标点（句号、逗号、冒号）
- 错误提示需包含具体失败原因
- 操作按钮文字使用动词：执行、取消、保存、删除、搜索
- 状态栏文案保持简洁，错误时添加 `.error` 类变红

## 三、代码生成约束

### 3.1 后端（Go + Gin）

#### API 响应格式
```go
type Response struct {
    Code    int         `json:"code"`    // 0:成功, 非0:错误
    Message string      `json:"message"` // 遵循文案风格规范
    Data    interface{} `json:"data"`
}
```

#### 错误码规范
- `0`: 成功
- `400`: 参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

#### 日志格式
```go
// 使用结构化日志，输出 JSON
log.Printf(`{"level":"error","msg":"%s","err":"%v"}`, msg, err)
```

### 3.2 前端（原生 JS + CSS）

#### DOM 元素 ID 命名
- 使用小驼峰：`toolForm`, `searchInput`, `resultContainer`
- 状态类名：`.active`, `.error`, `.loading`

#### 消息提示函数（示例）
```javascript
function showStatus(message, isError = false) {
    const statusBar = document.getElementById('status-bar');
    statusBar.textContent = message;
    statusBar.classList.toggle('error', isError);
    // 3秒后自动清除
    setTimeout(() => {
        if (statusBar.textContent === message) {
            statusBar.textContent = '';
            statusBar.classList.remove('error');
        }
    }, 3000);
}
```

## 四、新增组件/功能时的检查清单

在添加任何新 UI 组件或文案时，必须逐项确认：

1. 背景色是否使用了 `--color-void` 或 `--color-ash`
2. 文字颜色是否使用了 `--color-dust` 或 `--color-light-dust`
3. 强调元素是否只用了 `--color-spark`
4. 圆角是否为 4/6/8/12 px 之一
5. 过渡动画是否使用了 `var(--transition-slow)`
6. 按钮文字是否为动词（执行/保存/取消等）
7. 错误/成功提示是否符合文案规范（无表情、无语气词）
8. 输入框 focus 状态是否有边框变色 + 阴影
9. 是否添加了响应式支持（移动端 `@media`）