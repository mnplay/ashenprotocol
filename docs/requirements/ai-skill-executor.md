# AI 技能执行器 - 需求文档

## 一、需求背景

在 Ashen-Protocol 网站中新增一个功能点：用户通过自然语言描述需求，调用云端大模型（OpenAI 兼容）识别并匹配本地已安装的技能，返回执行结果。

## 二、功能要求

| 功能点           | 说明                                                   |
| ---------------- | ------------------------------------------------------ |
| **多行文本输入** | 用户在网页选择"AI 技能"功能，展示多行文本输入框        |
| **云端模型识别** | 用户输入指令后，调用云端大模型识别意图                 |
| **技能匹配**     | 云端模型返回技能名称和参数，后端直接执行匹配的本地技能 |
| **结果展示**     | 执行结果返回给前端展示                                 |

## 三、技术方案

### 3.1 云端模型配置

通过 `.env` 文件配置，支持 OpenAI 兼容模式（后续可扩展多厂商）：

```env
# 云端模型配置
OPENAI_API_KEY=your_api_key
OPENAI_API_BASE=https://api.openai.com/v1
OPENAI_MODEL=gpt-4

# 本地技能目录
SKILLS_DIR=./skills

# API 鉴权
API_KEY=your-secret-key
```

### 3.2 权限控制

采用 **方案 A：API Key 简单鉴权**

- 前端调用时携带 `Authorization: Bearer <key>`
- 后端中间件统一校验
- 实现成本低，满足基本安全需求

### 3.3 技能格式规范

统一技能目录结构：

```
skills/
├── skill-name/           # 技能目录（英文命名）
│   ├── SKILL.md          # LLM 上下文说明
│   ├── skill.json        # 技能元数据（必须）
│   └── scripts/          # 脚本目录
│       └── main.py       # 执行脚本
```

**skill.json 规范**：

```json
{
  "name": "example-skill",
  "description": "技能描述",
  "entry": "scripts/main.py",
  "runtime": "python3",
  "params": [
    {
      "name": "param1",
      "description": "参数1描述",
      "required": true
    }
  ]
}
```

### 3.4 LLM 调用流程

```
用户输入指令 → 前端 POST /api/ai/skill → 后端校验 API_KEY
                                              ↓
                                       调用云端模型，传入：
                                       1. 用户指令
                                       2. 已安装技能列表（含 SKILL.md 内容）
                                              ↓
                                       模型返回 JSON：
                                       {
                                         "skill": "example-skill",
                                         "params": {
                                           "param1": "value1"
                                         }
                                       }
                                              ↓
                                       执行本地技能脚本
                                              ↓
                                       返回执行结果
```

### 3.5 Prompt 设计

系统 Prompt 包含：

1. 技能列表（从 `SKILL.md` 读取）
2. 返回格式要求（JSON）
3. 意图不明时的处理方式

## 四、变更范围

### 4.1 新增文件

| 文件路径                      | 说明                        |
| ----------------------------- | --------------------------- |
| `internal/skills/loader.go`   | 技能加载器，解析 skill.json |
| `internal/skills/executor.go` | 技能执行器，执行本地脚本    |
| `internal/llm/client.go`      | OpenAI 兼容客户端           |
| `internal/middleware/auth.go` | API Key 鉴权中间件          |
| `.env.example`                | 环境变量模板                |

### 4.2 修改文件

| 文件路径          | 说明                 |
| ----------------- | -------------------- |
| `cmd/web/main.go` | 新增路由和中间件     |
| `web/index.html`  | 新增"AI 技能"页面    |
| `web/js/app.js`   | 新增 AI 技能交互逻辑 |

## 五、API 设计

### 5.1 AI 技能执行

```
POST /api/ai/skill
Authorization: Bearer <API_KEY>
Content-Type: application/json

{
  "instruction": "执行技能描述"
}
```

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "skill": "example-skill",
    "params": {
      "param1": "value1"
    },
    "result": "✅ 执行成功"
  }
}
```

### 5.2 获取已安装技能列表

```
GET /api/ai/skills
Authorization: Bearer <API_KEY>

Response:
{
  "code": 0,
  "message": "ok",
  "data": []
}
```

## 六、错误处理

| 场景         | 返回                                                                 |
| ------------ | -------------------------------------------------------------------- |
| API_KEY 无效 | `{ "code": 401, "message": "未授权" }`                               |
| 指令无法识别 | `{ "code": 400, "message": "无法理解指令，请重新描述" }`             |
| 技能不存在   | `{ "code": 404, "message": "未找到匹配技能" }`                       |
| 技能执行失败 | `{ "code": 500, "message": "执行失败", "data": { "error": "..." } }` |

## 七、验收标准

- [ ] 用户可通过多行文本框输入自然语言指令
- [ ] 云端模型能识别用户意图并返回技能名称和参数
- [ ] 后端能执行匹配的本地技能并返回结果
- [ ] API Key 鉴权生效，无效请求被拒绝
- [ ] 所有技能目录符合统一格式规范
- [ ] `.env.example` 模板文件存在并可参考
