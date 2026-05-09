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

  - id: "string-split-format"
    name: "字符串拆分格式化"
    category: "tool"
    description: "拆分字符串并格式化为不同样式，支持多种分隔符和引号选项"
    script: "string-split-format"
    script_type: "go"
    params:
      - key: "input"
        label: "输入字符串"
        type: "textarea"
        placeholder: "请输入要拆分的字符串"
        required: true
      - key: "format"
        label: "输出格式"
        type: "select"
        placeholder: "选择格式化样式"
        required: false
        options:
          - "quoted-comma:逗号引号 \"A\",\"B\",\"C\""
          - "plain-comma:逗号 A,B,C"
          - "quoted-semicolon:分号引号 \"A\";\"B\";\"C\""
          - "plain-semicolon:分号 A;B;C"
          - "quoted-space:空格引号 \"A\" \"B\" \"C\""
          - "plain-space:空格 A B C"
          - "quoted-newline:换行引号 \"A\"\\n\"B\"\\n\"C\""
          - "plain-newline:换行 A\\nB\\nC"
          - "custom:|:竖线引号 \"A\"|\"B\"|\"C\""
          - "custom-plain:|:竖线 A|B|C"
    output:
      format: "text"
      success_patterns:
        - "✅"
      error_patterns:
        - "❌"
