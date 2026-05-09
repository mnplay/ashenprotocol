package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	var input, format string
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-input=") {
			input = strings.TrimPrefix(arg, "-input=")
			input = strings.TrimSpace(input)
		} else if strings.HasPrefix(arg, "-format=") {
			format = strings.TrimPrefix(arg, "-format=")
			format = strings.TrimSpace(format)
		}
	}

	if input == "" {
		printUsage()
		os.Exit(1)
	}

	if format == "" {
		format = "quoted-comma"
	}

	parts := splitByDelimiters(input)
	if len(parts) == 0 {
		fmt.Println("❌ 未识别到有效字符串")
		os.Exit(1)
	}

	result := formatParts(parts, format)
	fmt.Printf("✅ 格式化结果:\n%s\n", result)
}

func printUsage() {
	fmt.Println("Usage: string-split-format -input=<输入字符串> [-format=<格式>]")
	fmt.Println("Example: string-split-format -input=\"apple banana cherry\" -format=quoted-comma")
	fmt.Println("\n参数说明:")
	fmt.Println("  -input: 输入字符串（必需）")
	fmt.Println("  -format: 输出格式（可选，默认: quoted-comma）")
	fmt.Println("\n可用格式:")
	fmt.Println("  quoted-comma    : \"AAA\",\"BBB\",\"CCC\"")
	fmt.Println("  plain-comma     : AAA,BBB,CCC")
	fmt.Println("  quoted-semicolon: \"AAA\";\"BBB\";\"CCC\"")
	fmt.Println("  plain-semicolon : AAA;BBB;CCC")
	fmt.Println("  quoted-space    : \"AAA\" \"BBB\" \"CCC\"")
	fmt.Println("  plain-space     : AAA BBB CCC")
	fmt.Println("  quoted-newline  : \"AAA\"\n\"BBB\"\n\"CCC\"")
	fmt.Println("  plain-newline   : AAA\nBBB\nCCC")
	fmt.Println("  custom:<分隔符> : 自定义分隔符（带引号），例如：custom:| 表示用 | 分隔")
	fmt.Println("  custom-plain:<分隔符> : 自定义分隔符（无引号），例如：custom-plain:|")
	fmt.Println("\n示例:")
	fmt.Println("  string-split-format -input=\"苹果,香蕉,橙子\"")
	fmt.Println("  string-split-format -input=\"A B C\" -format=plain-semicolon")
	fmt.Println("  string-split-format -input=\"X,Y,Z\" -format=custom:|")
	fmt.Println("  string-split-format -input=\"X,Y,Z\" -format=custom-plain:|")
}

func splitByDelimiters(input string) []string {
	return strings.FieldsFunc(input, func(r rune) bool {
		switch r {
		case ' ', '\n', '\r', '\t', ',', '.', ';', ':', '!', '?':
			return true
		case '，', '。', '；', '：', '！', '？', '、':
			return true
		}
		return false
	})
}

func formatParts(parts []string, format string) string {
	switch format {
	case "quoted-comma":
		return formatQuoted(parts, ",")
	case "plain-comma":
		return strings.Join(parts, ",")
	case "quoted-semicolon":
		return formatQuoted(parts, ";")
	case "plain-semicolon":
		return strings.Join(parts, ";")
	case "quoted-space":
		return formatQuoted(parts, " ")
	case "plain-space":
		return strings.Join(parts, " ")
	case "quoted-newline":
		return formatQuoted(parts, "\n")
	case "plain-newline":
		return strings.Join(parts, "\n")
	default:
		if strings.HasPrefix(format, "custom:") && len(format) > 7 {
			separator := format[7:] // "custom:" 后面的字符作为分隔符
			return formatQuoted(parts, separator)
		}
		if strings.HasPrefix(format, "custom-plain:") && len(format) > 13 {
			separator := format[13:] // "custom-plain:" 后面的字符作为分隔符
			return strings.Join(parts, separator)
		}
		return formatQuoted(parts, ",")
	}
}

func formatQuoted(parts []string, separator string) string {
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = "\"" + p + "\""
	}
	return strings.Join(quoted, separator)
}