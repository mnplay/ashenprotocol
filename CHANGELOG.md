# 目录结构重构更新说明

## 变更概述

将项目目录结构从平铺式重组为三层分区：网站(`website/`)、功能模块(`modules/`)、需求文档(`requirements/`)，同时合并分散的配置文件为全局单一 `.env`。

## 目录变更映射

| 旧位置                | 新位置                        | 说明                                            |
| --------------------- | ----------------------------- | ----------------------------------------------- |
| `cmd/web/`            | `website/backend/cmd/web/`    | Web服务入口                                     |
| `internal/`           | `website/backend/internal/`   | Go内部包(config/executor/llm/middleware/skills) |
| `web/`                | `website/frontend/`           | 前端静态资源(HTML/CSS/JS)                       |
| `config/manifest.ash` | `website/config/manifest.ash` | 网站工具配置清单                                |
| `Crematorium/`        | `modules/scripts/`            | Go工具脚本源码                                  |
| `skills/`             | `modules/skills/`             | AI技能目录                                      |
| `.venv/`              | `modules/.venv/`              | Python虚拟环境                                  |
| `需求管理/`           | `requirements/`               | 需求文档(文件名改为英文)                        |
| 3个分散的`.env`       | 根目录`.env`                  | 合并为全局唯一配置文件                          |

## 需求文档重命名

| 旧文件名                   | 新文件名                  |
| -------------------------- | ------------------------- |
| `Ashen-Protocol.md`        | `product-plan.md`         |
| `AI技能执行器_20260424.md` | `ai-skill-executor.md`    |
| `AI技能执行器_使用说明.md` | `ai-skill-usage-guide.md` |
| `claude.md`                | `coding-guidelines.md`    |
| `clean.md`                 | `code-cleanup.md`         |
| `codeReview.md`            | `code-review.md`          |
| `项目风格规格.md`          | `style-spec.md`           |

## 代码修改

### 1. Go后端 - `website/backend/cmd/web/main.go`

- **import路径**: `ashen-protocol/internal/*` -> `ashen-protocol/website/backend/internal/*`
- **配置文件路径**: `config/manifest.ash` -> `website/config/manifest.ash`
- **技能目录默认值**: `./skills` -> `./modules/skills`
- **静态资源路径**: `web/css` -> `website/frontend/css`, `web/js` -> `website/frontend/js`
- **首页路径**: `web/index.html` -> `website/frontend/index.html`

## 构建脚本变更

## 配置文件变更

### `.env` (合并后)

将以下分散配置合并到根目录 `.env`:

- `SKILLS_DIR` 路径更新: `./skills` -> `./modules/skills`

删除的配置文件:

- `skills/.env`

- `.env.clean`

### `.env.example`

同步更新配置模板。

## 构建脚本变更

### `Makefile`

| 目标            | 旧路径                | 新路径                            |
| --------------- | --------------------- | --------------------------------- |
| `build-scripts` | `./Crematorium/count` | `./modules/scripts/count`         |
| `build-web`     | `./cmd/web`           | `./website/backend/cmd/web`       |
| `dev`           | `cmd/web/main.go`     | `website/backend/cmd/web/main.go` |
| `list-skills`   | `skills/*/`           | `modules/skills/*/`               |
| `check-skills`  | `skills/*/`           | `modules/skills/*/`               |

### `start.sh`

- `SKILLS_DIR`: `./skills` -> `./modules/skills`
- 启动命令: `go run cmd/web/main.go` -> `go run website/backend/cmd/web/main.go`

### `.gitignore`

新增忽略项:

- `modules/.venv/`
- `__pycache__/`
- `*.pyc`
- `node_modules/`
- `.codeartsdoer/`

## 删除的目录/文件

- `cmd/` (迁移至 `website/backend/cmd/`)
- `internal/` (迁移至 `website/backend/internal/`)
- `web/` (迁移至 `website/frontend/`)
- `config/` (迁移至 `website/config/`)
- `Crematorium/` (迁移至 `modules/scripts/`)
- `skills/` (迁移至 `modules/skills/`)
- `需求管理/` (迁移至 `requirements/`)
- `.venv/` (迁移至 `modules/.venv/`)
- `.env.clean`

## Python虚拟环境

新位置: `modules/.venv/`

技能脚本引用方式:

```bash
# 激活虚拟环境
source modules/.venv/bin/activate

# 或直接调用
modules/.venv/bin/python3 scripts/main.py
```

## 注意事项

1. **工作目录依赖**: Go后端所有路径基于CWD，必须从项目根目录启动
2. **技能脚本路径**: Python/JS技能脚本基于自身文件位置解析路径，不依赖CWD
3. **Go模块路径**: `go.mod` 模块名保持 `ashen-protocol` 不变，import路径更新为 `ashen-protocol/website/backend/internal/*`
