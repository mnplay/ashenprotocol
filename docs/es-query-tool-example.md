# ES查询结果解析导出工具使用指南

## 工具概述

**ES查询结果解析导出**工具用于解析Elasticsearch查询结果JSON，提取其中的`_source`字段数据，并导出为CSV格式。

## 使用场景

- 将ES查询结果转换为表格格式，方便在Excel中处理
- 提取ES文档中的特定字段进行分析
- 批量导出ES搜索结果

## 支持的ES响应格式

### 1. 标准ES响应格式
```json
{
  "hits": {
    "hits": [
      {
        "_source": {
          "field1": "value1",
          "field2": "value2"
        }
      },
      {
        "_source": {
          "field1": "value3",
          "field3": "value4"
        }
      }
    ]
  }
}
```

### 2. 简化数组格式
```json
[
  {
    "_source": {
      "field1": "value1"
    }
  },
  {
    "_source": {
      "field2": "value2"
    }
  }
]
```

## 功能特性

1. **自动字段发现**：自动识别所有记录中的字段名
2. **智能排序**：字段按字母顺序排序
3. **CSV格式输出**：支持逗号和引号转义
4. **多种数据类型支持**：
   - 字符串
   - 数字（整数和浮点数）
   - 布尔值
   - 数组（转换为JSON字符串）
   - 对象（转换为JSON字符串）
5. **错误处理**：
   - 参数缺失提示
   - JSON解析失败提示
   - 空结果提示

## 使用方法

### 命令行使用
```bash
# 基本用法
./dist/scripts/es-result-parse -json='{"hits":{"hits":[{"_source":{"name":"张三","age":25}}]}}'

# 使用文件内容
./dist/scripts/es-result-parse -json="$(cat result.json)"

# 查看帮助
./dist/scripts/es-result-parse --help
```

### Web界面使用
1. 启动Web服务：`make dev`
2. 访问 http://localhost:6622
3. 在"工具"分类中找到"ES查询结果解析导出"
4. 在文本框中粘贴ES查询结果JSON
5. 点击执行，获取CSV格式结果

## 输出示例

输入：
```json
{
  "hits": {
    "hits": [
      {
        "_source": {
          "id": 1001,
          "name": "张三",
          "age": 28,
          "score": 95.5,
          "active": true
        }
      },
      {
        "_source": {
          "id": 1002,
          "name": "李四",
          "age": 35,
          "score": 87.3,
          "active": false,
          "tags": ["tag1", "tag2"]
        }
      }
    ]
  }
}
```

输出：
```
✅ 解析完成，共 2 条记录，6 个字段
active,age,id,name,score,tags
true,28,1001,张三,95.5,
false,35,1002,李四,87.3,"[""tag1"",""tag2""]"
```

## CSV格式说明

1. **表头行**：包含所有字段名，按字母顺序排序
2. **数据行**：每行对应一个ES文档的`_source`字段
3. **字段值处理**：
   - 字符串：直接输出，包含逗号、引号或换行符时自动转义
   - 数字：整数去除小数部分，浮点数保留精度
   - 布尔值：转换为"true"/"false"
   - 数组/对象：转换为JSON字符串并转义
   - 空值：留空

## 常见错误

### 1. JSON格式错误
```
❌ 解析ES结果失败: 无法解析ES响应格式，请确认输入为标准ES搜索返回JSON
```
**解决方案**：检查JSON格式是否正确，确保是有效的JSON字符串

### 2. 空结果集
```
❌ 解析ES结果失败: ES响应中未找到数据记录（hits数组为空）
```
**解决方案**：确认ES查询有返回数据

### 3. 缺少_source字段
```
❌ 解析ES结果失败: ES响应中所有记录的_source字段都为空
```
**解决方案**：确认ES查询包含_source字段

### 4. 参数缺失
```
Usage: es-result-parse -json=<ES查询结果JSON>
Example: es-result-parse -json='{"hits":{"hits":[{"_source":{"field1":"value1"}}]}}'

参数说明:
  -json: ES查询结果JSON字符串，支持标准ES响应格式

输出格式:
  CSV格式，第一行为字段名，后续行为数据
```
**解决方案**：提供`-json`参数

## 高级用法

### 1. 处理嵌套对象
ES文档中的嵌套对象会被转换为JSON字符串：
```json
{
  "_source": {
    "user": {
      "name": "张三",
      "address": {
        "city": "北京",
        "street": "中关村"
      }
    }
  }
}
```
输出：`"{\"name\":\"张三\",\"address\":{\"city\":\"北京\",\"street\":\"中关村\"}}"`

### 2. 处理数组
ES文档中的数组会被转换为JSON字符串：
```json
{
  "_source": {
    "tags": ["tag1", "tag2", "tag3"]
  }
}
```
输出：`"[\"tag1\",\"tag2\",\"tag3\"]"`

### 3. 处理特殊字符
包含逗号、引号、换行符的字符串会自动转义：
```json
{
  "_source": {
    "description": "包含,逗号和\"引号\"的文本"
  }
}
```
输出：`"包含,逗号和""引号""的文本"`

## 与其他工具集成

### 与curl配合使用
```bash
# 查询ES并直接解析结果
curl -X GET "localhost:9200/my-index/_search" \
  -H 'Content-Type: application/json' \
  -d '{"query":{"match_all":{}}}' | \
  jq -c '.' | \
  ./dist/scripts/es-result-parse -json="$(cat)"
```

### 与jq配合使用
```bash
# 提取ES响应并格式化为标准格式
curl ... | jq '.hits.hits' | \
  ./dist/scripts/es-result-parse -json="$(cat)"
```

## 性能注意事项

1. **内存使用**：工具会加载整个JSON到内存，不适合处理非常大的结果集
2. **字段数量**：所有字段都会被提取，如果字段很多可能导致CSV表头很长
3. **数据量**：建议每次处理不超过10000条记录

## 开发说明

### 源码位置
`modules/scripts/es-result-parse/main.go`

### 构建命令
```bash
# 单独构建
go build -o dist/scripts/es-result-parse ./modules/scripts/es-result-parse

# 构建所有工具
make build-scripts
```

### 测试方法
```bash
# 基本测试
./dist/scripts/es-result-parse -json='{"hits":{"hits":[{"_source":{"test":"value"}}]}}'

# 复杂数据测试
cat test.json | ./dist/scripts/es-result-parse -json="$(cat)"
```

## 更新历史

- **v1.0** (2025-05-07)：初始版本，支持ES结果解析和CSV导出
- **主要功能**：
  - 支持标准ES响应格式
  - 支持简化数组格式
  - 自动字段发现和排序
  - CSV格式输出
  - 完善的错误处理

## 联系与支持

如有问题或建议，请查看项目文档或联系开发团队。