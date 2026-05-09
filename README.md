# Ashen-Protocol

一站式运维查询工作台，将分散的CLI脚本整合为可视化Web界面。

## 功能特性

- **零记忆成本**：不用记脚本名，看界面就知道能做什么
- **开箱即用**：输入参数即出结果，省去命令行拼写和格式记忆
- **可扩展架构**：新增脚本/功能只需配置文件，无需改代码
- **跨平台部署**：纯Go单二进制文件，随处运行
- **寂灭美学**：独特的视觉风格，符合技术极客审美
- **AI技能执行**：通过自然语言描述需求，AI自动匹配并执行技能

## 快速开始

### 1. 安装依赖

```bash
# 安装Go 1.21+
brew install go

# 安装Python 3.12+（用于技能脚本）
brew install python
```

### 2. 配置环境

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑.env文件，配置API密钥
vim .env
```

**重要安全配置**：

1. 在`.env`文件中设置安全的`API_KEY`（长度至少32位，包含字母、数字和特殊字符）
2. 不要使用默认的或硬编码的API密钥
3. 在生产环境中，确保`.env`文件权限为`600`，只有所有者可读写

### 3. 构建和运行

```bash
# 构建项目
make build

# 运行
./dist/Ashen-Protocol
```

访问 http://localhost:6622

## 项目结构

```
Ashen-Protocol/
├── .env                          # 全局配置文件（唯一）
├── .env.example                  # 配置模板
├── go.mod / go.sum               # Go模块定义
├── Makefile                      # 构建脚本
│
├── website/                      # 网站（前后端）
│   ├── backend/                  # 后端 Go/Gin
│   │   ├── cmd/web/main.go       # Web服务入口
│   │   └── internal/             # 内部包
│   │       ├── config/           # 配置加载
│   │       ├── executor/         # 脚本执行引擎
│   │       ├── skills/           # AI技能加载器和执行器
│   │       ├── llm/              # LLM客户端
│   │       └── middleware/       # 中间件
│   ├── frontend/                 # 前端
│   │   ├── index.html            # 主页面
│   │   ├── css/style.css         # 样式文件
│   │   └── js/app.js             # 前端逻辑
│   └── config/                   # 网站配置
│       └── manifest.ash          # 灰烬清单（YAML）
│
├── modules/                      # 功能点 + AI技能
│   ├── scripts/                  # Go工具脚本源码
│   ├── skills/                   # AI技能目录
│   └── .venv/                    # Python虚拟环境
│
├── requirements/                 # 项目需求文档
│   ├── product-plan.md           # 产品落地执行方案
│   ├── ai-skill-executor.md      # AI技能执行器需求
│   ├── ai-skill-usage-guide.md   # AI技能使用说明
│   ├── coding-guidelines.md      # 编码准则
│   ├── code-cleanup.md           # 代码清理任务
│   ├── code-review.md            # 代码审查规范
│   └── style-spec.md             # 风格规格
│
└── dist/                         # 构建产物
    ├── Ashen-Protocol            # Web主程序
    └── scripts/                  # 查询脚本二进制
```

## AI技能执行器

### 功能说明

AI技能执行器允许用户通过自然语言描述需求，系统自动调用云端大模型识别意图并执行匹配的本地技能。

### 使用方法

1. 点击右上角"AI技能"按钮
2. 在文本框中输入自然语言指令，如："同步顺丰物流轨迹，单号：SF1234567890，手机尾号：5678"
3. 点击"执行"按钮
4. 查看执行结果

### API接口

#### 获取技能列表

```
GET /api/ai/skills
Authorization: Bearer <API_KEY>
```

#### 执行AI技能

```
POST /api/ai/skill
Authorization: Bearer <API_KEY>
Content-Type: application/json

{
  "instruction": "同步顺丰物流轨迹，单号：SF1234567890，手机尾号：5678"
}
```

### 技能开发

#### 技能目录结构

```
modules/skills/
├── skill-name/           # 技能目录（英文命名）
│   ├── SKILL.md          # LLM上下文说明（必需）
│   ├── skill.json        # 技能元数据（必需）
│   └── scripts/          # 脚本目录
│       └── main.py       # 执行脚本
```

#### skill.json格式

```json
{
  "name": "skill-name",
  "description": "技能描述",
  "entry": "scripts/main.py",
  "runtime": "python3",
  "params": [
    {
      "name": "param1",
      "description": "参数描述",
      "required": true
    }
  ]
}
```

支持的运行时：`python3`、`go`、`node`、`bash`、`sh`

## 配置说明

### 环境变量 (.env)

所有配置统一在项目根目录的 `.env` 文件中管理：

```env
# 云端模型配置
OPENAI_API_KEY=your_api_key
OPENAI_API_BASE=https://api.openai.com/v1
OPENAI_MODEL=gpt-4

# 本地技能目录
SKILLS_DIR=./modules/skills

# API鉴权
API_KEY=your-secret-key
```

### 工具配置 (website/config/manifest.ash)

工具配置文件定义了Web界面上显示的工具和它们的参数。示例配置：

```yaml
version: "1.0"

categories:
  - id: "tool"
    name: "工具"
    icon: "🔧"

tools:
  - id: "es-result-parse"
    name: "ES查询结果解析导出"
    category: "tool"
    description: "解析ES查询结果JSON，提取字段并导出为CSV格式"
    script: "es-result-parse"
    script_type: "go"
    params:
      - key: "json"
        label: "ES查询结果JSON"
        type: "textarea"
        placeholder: "请输入ES查询结果JSON字符串"
        required: true
    output:
      format: "text"
      success_patterns:
        - "✅"
      error_patterns:
        - "❌"
```

## Python虚拟环境

虚拟环境位于 `modules/.venv/`，技能脚本可通过以下方式引用：

```bash
# 激活虚拟环境
source modules/.venv/bin/activate

# 或直接使用虚拟环境中的Python
modules/.venv/bin/python3 scripts/main.py
```

## 构建命令

```bash
# 编译所有查询脚本
make build-scripts

# 编译Web服务
make build-web

# 完整构建（脚本 + Web服务）
make build

# 清理构建产物
make clean

# 开发模式运行Web服务
make dev

# 列出可用AI技能
make list-skills

# 检查AI技能配置
make check-skills
```

## 部署方式

```bash
# 本地运行
./dist/Ashen-Protocol

# 后台运行 (Linux)
nohup ./dist/Ashen-Protocol > ashen.log 2>&1 &
```

## 开发指南

### 添加新工具

1. 在 `website/config/manifest.ash` 中添加工具配置
2. 在 `modules/scripts/` 下创建Go脚本
3. 在 `Makefile` 的 `build-scripts` 目标中添加构建命令
4. 重新构建：`make build`

详细步骤请参考：[工具新增指南](docs/usage/tool-addition-guide.md)

### 添加新AI技能

1. 在 `modules/skills/` 下创建技能目录
2. 编写 `SKILL.md` 和 `skill.json`
3. 在 `scripts/` 下创建执行脚本
4. 重启应用即可使用

### 前端开发

前端使用纯HTML/CSS/JavaScript，无需构建工具：

- `website/frontend/index.html` - 主页面
- `website/frontend/css/style.css` - 样式文件
- `website/frontend/js/app.js` - 前端逻辑

## 许可证

MIT License
