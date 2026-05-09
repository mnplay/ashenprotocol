# 工具新增指南

本文档详细说明如何在 Ashen Protocol 项目中添加新的 Go 工具。

## 整体流程

1. 创建 Go 工具源码
2. 添加工具到 Makefile
3. 在 manifest.ash 中添加菜单入口
4. 构建并测试

## 1. 创建 Go 工具源码

### 目录结构

```
modules/scripts/<tool-name>/
├── main.go          # 主程序文件
└── main_test.go     # 测试文件（可选）
```

### Go 程序模板

```go
package main

import (
    "fmt"
    "os"
    "strings"
)

func main() {
    // 参数解析格式必须为 -key=value
    var param1, param2 string
    for _, arg := range os.Args[1:] {
        if strings.HasPrefix(arg, "-param1=") {
            param1 = strings.TrimPrefix(arg, "-param1=")
        } else if strings.HasPrefix(arg, "-param2=") {
            param2 = strings.TrimPrefix(arg, "-param2=")
        }
    }

    if param1 == "" || param2 == "" {
        printUsage()
        os.Exit(1)
    }

    // 清理参数中的空格
    param1 = strings.TrimSpace(param1)
    param2 = strings.TrimSpace(param2)

    // 业务逻辑...
    fmt.Printf("处理参数: param1=%s, param2=%s\n", param1, param2)

    // 执行查询
    runQuery(param1, param2)
}

func printUsage() {
    fmt.Println("Usage: tool-name -param1=<value1> -param2=<value2>")
    fmt.Println("Example: tool-name -param1=value1 -param2=value2")
    fmt.Println("\n参数说明:")
    fmt.Println("  -param1: 参数1描述")
    fmt.Println("  -param2: 参数2描述")
}

func runQuery(param1, param2 string) {
    // 查询逻辑
    fmt.Println("✅ 查询完成")
}
```

### 关键注意事项

1. **参数格式必须为 `-key=value`**：系统会通过 `formatParams` 函数将参数转换为这种格式
2. **参数清理**：使用 `strings.TrimSpace()` 清理空格
3. **错误处理**：参数缺失时显示用法并退出
4. **输出格式**：成功使用 `✅`，错误使用 `❌`（与manifest.ash中配置匹配）

### 2. 更新 Makefile

在 `Makefile` 的 `build-scripts` 目标中添加新工具：

```makefile
build-scripts:
    @echo "火化炉预热中..."
    @mkdir -p dist/scripts
    @go build -o dist/scripts/tool-name ./modules/scripts/tool-name && echo "构建 tool-name 完成" || { echo "构建 tool-name 失败"; exit 1; }
    # ... 其他工具
    @echo "火化完成，灰烬就绪。"
```

## 3. 在 manifest.ash 中添加菜单入口

在 `website/config/manifest.ash` 文件的 `tools` 部分添加新工具：

```yaml
tools:
  # ... 其他工具配置

  - id: "tool-name"
    name: "工具显示名称"
    category: "tool"
    description: "工具功能描述"
    script: "tool-name"
    script_type: "go"
    params:
      - key: "param1"
        label: "参数1标签"
        type: "text"
        placeholder: "请输入参数1"
        required: true
      - key: "param2"
        label: "参数2标签"
        type: "textarea"
        placeholder: "请输入参数2，支持多行"
        required: false
    output:
      format: "text"
      success_patterns:
        - "✅"
      error_patterns:
        - "❌"
```

### 参数说明

- **id**: 必须与脚本文件名一致（小写字母、数字、连字符）
- **name**: 在界面上显示的工具名称（中文）
- **category**: 工具分类，通常为 "tool"
- **description**: 工具功能描述
- **script**: 编译后的二进制文件名
- **script_type**: 脚本类型，Go工具使用 "go"
- **params.key**: 必须与Go程序中解析的参数名一致（不含`-`前缀）
- **type**: 输入框类型，支持 "text"（单行）、"textarea"（多行）
- **required**: 是否为必填参数

## 4. 构建并测试

### 构建命令

```bash
# 构建单个工具
go build -o dist/scripts/tool-name ./modules/scripts/tool-name

# 构建所有工具
make build-scripts

# 完整构建（工具 + Web服务）
make build
```

### 测试命令

```bash
# 测试基本功能
./dist/scripts/tool-name --help

# 测试带参数运行
./dist/scripts/tool-name -param1=value1 -param2=value2
```

## 5. 常见问题与解决方案

### 问题1：工具在界面上不显示

- **检查清单**：
  1. 确认 `manifest.ash` 格式正确（YAML缩进）
  2. 确认 `script` 名称与编译后的二进制文件名一致
  3. 确认工具已重新构建：`make build-scripts`
  4. 重启Web服务：`make dev` 或重启运行中的服务

### 问题2：参数传递失败

- **检查清单**：
  1. 确认Go程序使用 `-key=value` 格式解析参数
  2. 确认manifest.ash中的 `params.key` 与Go程序中的参数名一致
  3. 检查Go程序的参数清理逻辑

### 问题3：构建失败

- **检查清单**：
  1. 检查Go语法错误：`go build ./modules/scripts/tool-name/`
  2. 检查模块导入：`go mod tidy`

### 问题4：权限问题

- **检查清单**：
  1. 确保 `dist/scripts/` 目录有执行权限
  2. 运行 `chmod +x dist/scripts/tool-name`

## 6. Git 忽略规则

编译后的二进制文件会自动被忽略，因为 `.gitignore` 文件中包含：

```
dist/
```

这意味着 `dist/scripts/` 目录下的所有文件都不会被提交到git仓库。

## 7. 代码规范

### 命名规范

1. **命名规范**：
   - 目录名：kebab-case（如 `tool-name`）
   - 文件名：小写字母，使用连字符

2. **错误处理**：
   - 使用明确的错误消息
   - 适当使用 `fmt.Println` 输出用户友好的提示

3. **日志输出**：
   - 成功时使用 `✅`
   - 错误时使用 `❌`
   - 信息性消息使用普通文本

4. **环境变量**：
   - 使用 `os.Getenv()` 获取环境变量
   - 提供默认值或合理的回退逻辑

## 8. 示例参考

参考现有工具的实现：

- `modules/scripts/es-result-parse/` - ES查询结果解析导出
- `modules/scripts/string-split-format/` - 字符串拆分格式化

## 9. 验证步骤

1. ✅ 代码编译通过
2. ✅ 帮助信息正确显示
3. ✅ 参数解析正常
4. ✅ 执行成功
5. ✅ manifest.ash配置正确
6. ✅ Web界面显示工具
7. ✅ 参数传递正常
8. ✅ 结果格式化正确

## 10. 维护说明

当工具需要更新时：

1. 修改Go源码
2. 重新构建：`make build-scripts`
3. 重启Web服务（如果正在运行）
4. 测试新功能

如需更新manifest.ash配置：

1. 修改 `website/config/manifest.ash`
2. 重启Web服务

## 总结

添加新工具的流程已经标准化，遵循上述步骤可以确保新工具正确集成到系统中。关键点是参数传递格式（`-key=value`）和manifest.ash配置的对应关系。如果遇到问题，参考常见问题部分进行排查。
