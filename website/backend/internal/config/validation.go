package config

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// ConfigRule 配置验证规则
// ---------------------------------------------------------------------------

// ConfigRule 定义单个配置项的验证规则。
//
// 字段说明：
//   - Key:       配置项名称（环境变量名）
//   - Required:  是否为必需项
//   - Type:      值类型（"string"、"int"、"bool"、"port"、"url"）
//   - Min:       最小值（数值类型）或最小长度（字符串类型）
//   - Max:       最大值（数值类型）或最大长度（字符串类型）
//   - Pattern:   正则表达式匹配规则
//   - Options:   枚举值列表，值必须为其中之一
//   - Sensitive: 是否为敏感字段（日志输出时需要掩码）
type ConfigRule struct {
	Key       string   `yaml:"key"`
	Required  bool     `yaml:"required"`
	Type      string   `yaml:"type"`
	Min       int      `yaml:"min"`
	Max       int      `yaml:"max"`
	Pattern   string   `yaml:"pattern"`
	Options   []string `yaml:"options"`
	Sensitive bool     `yaml:"sensitive"`
}

// ---------------------------------------------------------------------------
// 环境变量验证规则定义
// ---------------------------------------------------------------------------

// envValidationRules 所有已知环境变量的验证规则。
var envValidationRules = []ConfigRule{
	{
		Key:  "API_PORT",
		Type: "port",
		Min:  1024,
		Max:  65535,
	},
	{
		Key:  "API_HOST",
		Type: "string",
	},
	{
		Key:       "API_KEY",
		Type:      "string",
		Min:       32,
		Sensitive: true,
	},
	{
		Key:     "LOG_LEVEL",
		Type:    "string",
		Options: []string{"debug", "info", "warn", "error"},
	},
	{
		Key:  "SKILLS_DIR",
		Type: "string",
	},
	{
		Key:       "OPENAI_API_KEY",
		Type:      "string",
		Sensitive: true,
	},
}

// sensitiveKeySet 用于快速判断键是否为敏感字段。
var sensitiveKeySet map[string]bool

func init() {
	sensitiveKeySet = make(map[string]bool, len(envValidationRules))
	for _, rule := range envValidationRules {
		if rule.Sensitive {
			sensitiveKeySet[rule.Key] = true
		}
	}
}

// ---------------------------------------------------------------------------
// 验证函数
// ---------------------------------------------------------------------------

// ValidateEnvConfig 验证所有环境变量的值是否符合规则。
//
// 遍历 envValidationRules 中的每一条规则，读取当前环境变量值进行校验，
// 收集所有错误并一次性返回。
func ValidateEnvConfig() []error {
	var errs []error

	for _, rule := range envValidationRules {
		value := os.Getenv(rule.Key)
		if err := ValidateConfigValue(rule, value); err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

// ValidateConfigValue 根据规则验证单个配置值。
//
// 验证逻辑：
//   - 必要项为空时返回错误
//   - 根据 Type 字段执行类型特定的校验（port 范围、int 范围、bool 格式等）
//   - 非空字符串匹配正则表达式 Pattern
//   - 值必须在 Options 枚举列表中
func ValidateConfigValue(rule ConfigRule, value string) error {
	// 1) 必要项检查
	if rule.Required && value == "" {
		return fmt.Errorf("%s: 必需配置项不能为空", rule.Key)
	}

	// 2) 如果值为空且非必要项，跳过后续校验
	if value == "" {
		return nil
	}

	// 3) 类型特定校验
	switch rule.Type {
	case "string":
		if rule.Min > 0 && len(value) < rule.Min {
			return fmt.Errorf("%s: 长度不能小于 %d (当前: %d)", rule.Key, rule.Min, len(value))
		}
		if rule.Max > 0 && len(value) > rule.Max {
			return fmt.Errorf("%s: 长度不能大于 %d (当前: %d)", rule.Key, rule.Max, len(value))
		}

	case "int":
		num, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s: 不是有效的整数 (%s)", rule.Key, value)
		}
		if rule.Min > 0 && num < rule.Min {
			return fmt.Errorf("%s: 不能小于 %d (当前: %d)", rule.Key, rule.Min, num)
		}
		if rule.Max > 0 && num > rule.Max {
			return fmt.Errorf("%s: 不能大于 %d (当前: %d)", rule.Key, rule.Max, num)
		}

	case "port":
		port, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s: 不是有效的端口号 (%s)", rule.Key, value)
		}
		if port < rule.Min || port > rule.Max {
			return fmt.Errorf("%s: 端口号必须在 %d-%d 范围内 (当前: %d)", rule.Key, rule.Min, rule.Max, port)
		}

	case "bool":
		lower := strings.ToLower(value)
		if lower != "true" && lower != "false" && lower != "1" && lower != "0" {
			return fmt.Errorf("%s: 不是有效的布尔值 (期望 true/false/1/0, 当前: %s)", rule.Key, value)
		}

	case "url":
		// 简单 URL 格式检查：必须以 http:// 或 https:// 开头
		if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
			return fmt.Errorf("%s: 不是有效的 URL (必须以 http:// 或 https:// 开头)", rule.Key)
		}
	}

	// 4) 正则匹配
	if rule.Pattern != "" {
		matched, err := regexp.MatchString(rule.Pattern, value)
		if err != nil {
			return fmt.Errorf("%s: 正则表达式错误 (%s)", rule.Key, err.Error())
		}
		if !matched {
			return fmt.Errorf("%s: 格式不匹配正则 %s", rule.Key, rule.Pattern)
		}
	}

	// 5) 枚举选项检查
	if len(rule.Options) > 0 {
		valid := false
		for _, opt := range rule.Options {
			if value == opt {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("%s: 必须是以下值之一 [%s] (当前: %s)",
				rule.Key, strings.Join(rule.Options, ", "), value)
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// 敏感字段处理
// ---------------------------------------------------------------------------

// IsSensitiveKey 判断给定的环境变量键是否为敏感字段。
func IsSensitiveKey(key string) bool {
	return sensitiveKeySet[key]
}

// SanitizeEnvValue 对敏感字段的值进行掩码处理，用于安全日志输出。
//
// 掩码规则：
//   - 非敏感字段返回原始值
//   - 长度 <= 4 的敏感值统一返回 "***"
//   - 长度 > 4 的敏感值保留前 2 位和末 2 位，中间替换为 "***"
func SanitizeEnvValue(key, value string) string {
	if !IsSensitiveKey(key) || value == "" {
		return value
	}
	if len(value) <= 4 {
		return "***"
	}
	return value[:2] + "***" + value[len(value)-2:]
}
