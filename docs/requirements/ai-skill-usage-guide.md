# AI技能执行器 - 使用说明

## 概述

AI技能执行器是Ashen-Protocol的新功能，允许用户通过自然语言描述需求，系统自动调用云端大模型识别意图并执行匹配的本地技能。

## 功能特性

1. **自然语言交互**：用户通过多行文本框输入自然语言指令
2. **智能技能匹配**：调用云端大模型（OpenAI兼容）识别用户意图并匹配技能
3. **自动参数提取**：从用户指令中自动提取技能所需参数
4. **本地技能执行**：执行匹配的本地技能脚本并返回结果
5. **技能管理**：统一的技能目录结构和配置管理

## 安装与配置

### 1. 环境变量配置

复制`.env.example`文件为`.env`并配置：

```bash
cp .env.example .env
```

编辑`.env`文件：

```env
# 云端模型配置（必需）
OPENAI_API_KEY=your_openai_api_key
OPENAI_API_BASE=https://api.openai.com/v1
OPENAI_MODEL=gpt-4

# 本地技能目录（可选，默认./skills）
SKILLS_DIR=./skills

# API鉴权密钥（必需）
API_KEY=your-secret-key-here
```

### 2. 技能目录结构

每个技能需要按照以下结构组织：

```
skills/
├── skill-name/           # 技能目录（英文命名）
│   ├── SKILL.md          # LLM上下文说明（必需）
│   ├── skill.json        # 技能元数据（必需）
│   └── scripts/          # 脚本目录
│       └── main.py       # 执行脚本（或其他语言）
```

### 3. skill.json格式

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

## API接口

### 1. 获取技能列表

```
GET /api/ai/skills
Authorization: Bearer <API_KEY>
```

响应示例：

```json
{
  "code": 0,
  "message": "ok",
  "data": []
}
```

### 2. 执行AI技能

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

## 前端使用

1. 启动应用：`go run cmd/web/main.go`
2. 访问：`http://localhost:6622`
3. 点击右上角"🤖 AI技能"按钮
4. 在文本框中输入自然语言指令，如："同步顺丰物流轨迹，单号：SF1234567890，手机尾号：5678"
5. 点击"执行"按钮
6. 查看执行结果

## 错误处理

| 错误码 | 说明           | 解决方案           |
| ------ | -------------- | ------------------ |
| 401    | 未授权         | 检查API_KEY配置    |
| 400    | 参数错误       | 检查请求格式       |
| 404    | 技能不存在     | 检查技能名称       |
| 500    | 执行失败       | 查看错误详情       |
| 503    | AI功能未初始化 | 检查OpenAI API配置 |

## 技能开发指南

### 1. 创建新技能

```bash
mkdir -p skills/my-new-skill/scripts
```

### 2. 编写SKILL.md

```markdown
---
name: my-new-skill
description: 我的新技能描述
---

# 技能说明

详细说明技能的功能、触发条件和使用方法。
```

### 3. 编写skill.json

```json
{
  "name": "my-new-skill",
  "description": "我的新技能描述",
  "entry": "scripts/main.py",
  "runtime": "python3",
  "params": [
    {
      "name": "input_param",
      "description": "输入参数说明",
      "required": true
    }
  ]
}
```

### 4. 编写执行脚本

```python
#!/usr/bin/env python3
import argparse
import sys

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--input_param', required=True)
    args = parser.parse_args()

    # 业务逻辑
    result = f"处理完成: {args.input_param}"
    print(result)

if __name__ == "__main__":
    main()
```

### 5. 测试技能

```bash
# 直接测试
python3 skills/my-new-skill/scripts/main.py --input_param=test

# 通过API测试
curl -X POST http://localhost:6622/api/ai/skill \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"instruction": "使用我的新技能，输入参数：测试数据"}'
```

## 已实现的技能

目前项目中AI技能目录（`modules/skills/`）为空，但AI技能框架已就绪，支持以下技能开发：

1. **示例技能** - 技能描述

要添加新技能，请参考项目的技能开发文档。

## 注意事项

1. **API密钥安全**：不要将`.env`文件提交到版本控制
2. **技能权限**：确保技能脚本有执行权限
3. **错误处理**：技能脚本应返回适当的退出码和错误信息
4. **参数验证**：在skill.json中明确定义参数约束
5. **LLM提示**：SKILL.md文件应清晰描述技能用途，便于LLM理解

## 故障排除

### 1. 技能加载失败

- 检查skill.json格式是否正确
- 确认SKILL.md文件存在
- 验证脚本文件路径和权限

### 2. AI技能匹配失败

- 检查OpenAI API配置
- 确认SKILL.md描述清晰
- 查看LLM客户端日志

### 3. 技能执行失败

- 检查脚本执行权限
- 验证参数格式
- 查看执行器错误日志

## 后续优化

1. **技能缓存**：缓存技能列表和LLM匹配结果
2. **执行历史**：记录技能执行历史
3. **技能市场**：支持技能分享和导入
4. **多模型支持**：支持其他LLM提供商
5. **技能测试**：提供技能测试工具
