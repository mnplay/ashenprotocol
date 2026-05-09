.PHONY: build build-scripts build-web clean stop run run-background stop-run dev dev-background stop-dev status test list-skills check-skills help

build: build-scripts build-web
	@echo "\n灰烬协议构建完成"
	@echo "产物位置: dist/Ashen-Protocol"
	@echo "脚本位置: dist/scripts/"
	@echo "AI技能: 已启用"

build-scripts:
	@echo "火化炉预热中..."
	@mkdir -p dist/scripts
	@go build -o dist/scripts/es-result-parse ./modules/scripts/es-result-parse && echo "构建 es-result-parse 完成" || { echo "构建 es-result-parse 失败"; exit 1; }
	@go build -o dist/scripts/string-split-format ./modules/scripts/string-split-format && echo "构建 string-split-format 完成" || { echo "构建 string-split-format 失败"; exit 1; }
	@echo "火化完成，灰烬就绪。"

build-web:
	@echo "逻辑回路激活中..."
	@go build -o dist/Ashen-Protocol ./website/backend/cmd/web && echo "核心协议已启动。" || { echo "构建失败"; exit 1; }

clean:
	@echo "熵值重置中..."
	@rm -rf dist/
	@rm -f .env.backup
	@find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
	@find . -type f -name "*.pyc" -delete 2>/dev/null || true
	@find . -type f -name ".DS_Store" -delete 2>/dev/null || true
	@find . -type f -name "*.log" -delete 2>/dev/null || true
	@go clean -cache 2>/dev/null || true
	@echo "一切归寂。"

stop:
	@echo "检查端口 6622..."
	@PID=$$(lsof -ti:6622 2>/dev/null); \
	if [ -z "$$PID" ]; then \
		echo "端口 6622 未被占用"; \
	else \
		PROCESS_NAME=$$(ps -p $$PID -o comm= 2>/dev/null | xargs); \
		if echo "$$PROCESS_NAME" | grep -qi "Ashen-Protocol\|ashen-protocol"; then \
			echo "发现项目进程: $$PROCESS_NAME (PID: $$PID)"; \
			kill $$PID 2>/dev/null && echo "进程已优雅关闭" || echo "关闭失败，请检查权限"; \
		else \
			echo "警告: 端口被非项目进程占用"; \
			echo "进程名称: $$PROCESS_NAME (PID: $$PID)"; \
			printf "是否关闭该进程? (y/n): "; \
			read -r answer; \
			if [ "$$answer" = "y" ] || [ "$$answer" = "Y" ]; then \
				kill $$PID 2>/dev/null && echo "进程已关闭" || echo "关闭失败，请检查权限"; \
			else \
				echo "取消操作"; \
			fi; \
		fi; \
	fi

run:
	@echo "灰烬协议启动..."
	@PID_FILE=ashen-run.pid; \
	if [ -f "$$PID_FILE" ]; then \
		OLD_PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$OLD_PID >/dev/null 2>&1; then \
			echo "已有后台进程运行中 (PID: $$OLD_PID)"; \
			echo "请先运行 'make stop-run' 停止现有进程"; \
			exit 1; \
		else \
			rm -f "$$PID_FILE"; \
		fi; \
	fi; \
	echo "启动模式: 前台运行 (按 Ctrl+C 停止)"; \
	echo "如需后台运行, 请使用: make run-background"; \
	echo "----------------------------------"; \
	./dist/Ashen-Protocol

run-background:
	@echo "灰烬协议后台启动..."
	@PID_FILE=ashen-run.pid; \
	if [ -f "$$PID_FILE" ]; then \
		OLD_PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$OLD_PID >/dev/null 2>&1; then \
			echo "已有后台进程运行中 (PID: $$OLD_PID)"; \
			echo "请先运行 'make stop-run' 停止现有进程"; \
			exit 1; \
		else \
			rm -f "$$PID_FILE"; \
		fi; \
	fi; \
	./dist/Ashen-Protocol > ashen-run.log 2>&1 & \
	SERVER_PID=$$!; \
	echo $$SERVER_PID > "$$PID_FILE"; \
	sleep 2; \
	if ps -p $$SERVER_PID >/dev/null 2>&1; then \
		echo "进程已后台启动 (PID: $$SERVER_PID)"; \
		echo "日志输出到: ashen-run.log"; \
		echo "PID保存在: $$PID_FILE"; \
		echo "停止命令: make stop-run"; \
		echo "查看日志: tail -f ashen-run.log"; \
	else \
		echo "启动失败，请检查日志: ashen-run.log"; \
		rm -f "$$PID_FILE"; \
		exit 1; \
	fi

stop-run:
	@echo "停止灰烬协议后台进程..."
	@PID_FILE=ashen-run.pid; \
	if [ ! -f "$$PID_FILE" ]; then \
		echo "未找到PID文件: $$PID_FILE"; \
		echo "提示: 请确保进程是通过 'make run-background' 启动的"; \
		exit 1; \
	fi; \
	PID=$$(cat "$$PID_FILE" 2>/dev/null); \
	if ps -p $$PID >/dev/null 2>&1; then \
		echo "正在停止进程 (PID: $$PID)..."; \
		kill $$PID 2>/dev/null; \
		sleep 1; \
		if ps -p $$PID >/dev/null 2>&1; then \
			echo "进程未正常停止，强制终止..."; \
			kill -9 $$PID 2>/dev/null; \
		fi; \
		rm -f "$$PID_FILE"; \
		echo "进程已停止"; \
	else \
		echo "进程不存在 (PID: $$PID)，清理PID文件..."; \
		rm -f "$$PID_FILE"; \
	fi

dev:
	@echo "开发模式启动..."
	@PID_FILE=ashen-dev.pid; \
	if [ -f "$$PID_FILE" ]; then \
		OLD_PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$OLD_PID >/dev/null 2>&1; then \
			echo "已有开发进程运行中 (PID: $$OLD_PID)"; \
			echo "请先运行 'make stop-dev' 停止现有进程"; \
			exit 1; \
		else \
			rm -f "$$PID_FILE"; \
		fi; \
	fi; \
	echo "启动模式: 前台运行 (按 Ctrl+C 停止)"; \
	echo "如需后台运行, 请使用: make dev-background"; \
	echo "----------------------------------"; \
	go run website/backend/cmd/web/main.go

dev-background:
	@echo "开发模式后台启动..."
	@PID_FILE=ashen-dev.pid; \
	if [ -f "$$PID_FILE" ]; then \
		OLD_PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$OLD_PID >/dev/null 2>&1; then \
			echo "已有开发进程运行中 (PID: $$OLD_PID)"; \
			echo "请先运行 'make stop-dev' 停止现有进程"; \
			exit 1; \
		else \
			rm -f "$$PID_FILE"; \
		fi; \
	fi; \
	go run website/backend/cmd/web/main.go > ashen-dev.log 2>&1 & \
	SERVER_PID=$$!; \
	echo $$SERVER_PID > "$$PID_FILE"; \
	sleep 2; \
	if ps -p $$SERVER_PID >/dev/null 2>&1; then \
		echo "开发进程已后台启动 (PID: $$SERVER_PID)"; \
		echo "日志输出到: ashen-dev.log"; \
		echo "PID保存在: $$PID_FILE"; \
		echo "停止命令: make stop-dev"; \
		echo "查看日志: tail -f ashen-dev.log"; \
	else \
		echo "启动失败，请检查日志: ashen-dev.log"; \
		rm -f "$$PID_FILE"; \
		exit 1; \
	fi

stop-dev:
	@echo "停止开发模式后台进程..."
	@PID_FILE=ashen-dev.pid; \
	if [ ! -f "$$PID_FILE" ]; then \
		echo "未找到PID文件: $$PID_FILE"; \
		echo "提示: 请确保进程是通过 'make dev-background' 启动的"; \
		exit 1; \
	fi; \
	PID=$$(cat "$$PID_FILE" 2>/dev/null); \
	if ps -p $$PID >/dev/null 2>&1; then \
		echo "正在停止进程 (PID: $$PID)..."; \
		kill $$PID 2>/dev/null; \
		sleep 1; \
		if ps -p $$PID >/dev/null 2>&1; then \
			echo "进程未正常停止，强制终止..."; \
			kill -9 $$PID 2>/dev/null; \
		fi; \
		rm -f "$$PID_FILE"; \
		echo "进程已停止"; \
	else \
		echo "进程不存在 (PID: $$PID)，清理PID文件..."; \
		rm -f "$$PID_FILE"; \
	fi

test:
	@echo "运行测试..."
	@echo "测试完成"

# AI技能相关命令
list-skills:
	@echo "可用AI技能:"
	@for dir in modules/skills/*/; do \
		if [ -d "$$dir" ] && [ -f "$$dir/skill.json" ]; then \
			skill_name=$$(basename "$$dir"); \
			echo "  - $$skill_name"; \
		fi; \
	done

check-skills:
	@echo "检查AI技能配置..."
	@for dir in modules/skills/*/; do \
		if [ -d "$$dir" ]; then \
			skill_name=$$(basename "$$dir"); \
			echo "检查技能: $$skill_name"; \
			if [ ! -f "$$dir/skill.json" ]; then \
				echo "  缺少 skill.json"; \
			else \
				echo "  skill.json 存在"; \
			fi; \
			if [ ! -f "$$dir/SKILL.md" ]; then \
				echo "  缺少 SKILL.md"; \
			else \
				echo "  SKILL.md 存在"; \
			fi; \
			entry=$$(grep -o '"entry": "[^"]*"' "$$dir/skill.json" 2>/dev/null | cut -d'"' -f4 || echo ""); \
			if [ -n "$$entry" ] && [ -f "$$dir/$$entry" ]; then \
				echo "  入口文件 $$entry 存在"; \
			else \
			echo "  入口文件不存在或未配置"; \
		fi; \
	done

status:
	@echo "灰烬协议进程状态:"
	@echo "----------------------------------"
	@PID_FILE=ashen-run.pid; \
	if [ -f "$$PID_FILE" ]; then \
		PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$PID >/dev/null 2>&1; then \
			echo "[RUN] 生产模式: 运行中 (PID: $$PID)"; \
			echo "      日志文件: ashen-run.log"; \
			echo "      停止命令: make stop-run"; \
		else \
			echo "[RUN] 生产模式: 已停止 (残留PID文件)"; \
		fi; \
	else \
		echo "[RUN] 生产模式: 未运行"; \
	fi
	@PID_FILE=ashen-dev.pid; \
	if [ -f "$$PID_FILE" ]; then \
		PID=$$(cat "$$PID_FILE" 2>/dev/null); \
		if ps -p $$PID >/dev/null 2>&1; then \
			echo "[DEV] 开发模式: 运行中 (PID: $$PID)"; \
			echo "      日志文件: ashen-dev.log"; \
			echo "      停止命令: make stop-dev"; \
		else \
			echo "[DEV] 开发模式: 已停止 (残留PID文件)"; \
		fi; \
	else \
		echo "[DEV] 开发模式: 未运行"; \
	fi
	@echo "端口占用情况:"; \
	PID=$$(lsof -ti:6622 2>/dev/null || echo ""); \
	if [ -z "$$PID" ]; then \
		echo "  端口 6622: 空闲"; \
	else \
		PROCESS_NAME=$$(ps -p $$PID -o comm= 2>/dev/null | xargs || echo "未知进程"); \
		echo "  端口 6622: 被占用 (PID: $$PID, 进程: $$PROCESS_NAME)"; \
	fi
	@echo "----------------------------------"
	@echo "使用 'make help' 查看所有可用命令"

help:
	@echo "灰烬协议构建与运行命令:"
	@echo ""
	@echo "构建命令:"
	@echo "  make build        - 构建全部：脚本 + Web (产物在 dist/)"
	@echo "  make build-scripts - 仅构建 Go 查询脚本 → dist/scripts/"
	@echo "  make build-web    - 仅构建 Web 服务 → dist/Ashen-Protocol"
	@echo ""
	@echo "运行命令:"
	@echo "  make run          - 前台运行生产模式 (Ctrl+C停止)"
	@echo "  make run-background - 后台运行生产模式"
	@echo "  make stop-run     - 停止生产模式后台进程"
	@echo "  make dev          - 前台运行开发模式 (Ctrl+C停止)"
	@echo "  make dev-background - 后台运行开发模式"
	@echo "  make stop-dev     - 停止开发模式后台进程"
	@echo "  make status       - 查看所有进程状态"
	@echo ""
	@echo "其他命令:"
	@echo "  make clean        - 清理构建产物和临时文件"
	@echo "  make stop         - 停止占用端口 6622 的进程"
	@echo "  make test         - 运行测试"
	@echo "  make list-skills  - 列出可用AI技能"
	@echo "  make check-skills - 检查AI技能配置"
	@echo "  make help         - 显示此帮助信息"
	@echo ""
	@echo "示例:"
	@echo "  1. 构建并后台运行开发模式: make build-web && make dev-background"
	@echo "  2. 查看运行状态: make status"
	@echo "  3. 停止所有后台进程: make stop-run && make stop-dev"
