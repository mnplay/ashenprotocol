package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadEnvFile 加载.env文件到环境变量
func LoadEnvFile(envPath string) error {
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		return fmt.Errorf(".env文件不存在: %s", envPath)
	}

	file, err := os.Open(envPath)
	if err != nil {
		return fmt.Errorf("打开.env文件失败: %w", err)
	}
	defer file.Close()

	var loadedVars []string
	scanner := bufio.NewScanner(file)
	lineNum := 0
	
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		
		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析键值对
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 移除值中的引号
		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			value = value[1 : len(value)-1]
		}

		// 验证键名
		if !isValidEnvKey(key) {
			continue
		}

		// 设置环境变量
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("设置环境变量 %s 失败: %w", key, err)
		}
		
		loadedVars = append(loadedVars, key)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取.env文件失败: %w", err)
	}

	return nil
}

// isValidEnvKey 验证环境变量键名是否有效
func isValidEnvKey(key string) bool {
	if key == "" {
		return false
	}
	
	// 键名只能包含字母、数字和下划线，且不能以数字开头
	for i, r := range key {
		if i == 0 && (r >= '0' && r <= '9') {
			return false
		}
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
			return false
		}
	}
	
	return true
}

// GetEnv 获取环境变量，支持默认值
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvRequired 获取必需的环境变量，如果不存在则返回错误
func GetEnvRequired(key string) (string, error) {
	if value := os.Getenv(key); value != "" {
		return value, nil
	}
	return "", fmt.Errorf("必需的环境变量 %s 未设置", key)
}

// GetEnvBool 获取布尔型环境变量
func GetEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	switch strings.ToLower(value) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return defaultValue
	}
}

// GetEnvInt 获取整型环境变量
func GetEnvInt(key string, defaultValue int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue, nil
	}
	
	var result int
	_, err := fmt.Sscanf(value, "%d", &result)
	if err != nil {
		return defaultValue, fmt.Errorf("环境变量 %s 不是有效的整数: %w", key, err)
	}
	
	return result, nil
}

// GetEnvIntDefault 获取整型环境变量，如果解析失败返回默认值
func GetEnvIntDefault(key string, defaultValue int) int {
	value, err := GetEnvInt(key, defaultValue)
	if err != nil {
		return defaultValue
	}
	return value
}

// GetEnvSlice 获取切片类型环境变量
func GetEnvSlice(key string, separator string) []string {
	value := os.Getenv(key)
	if value == "" {
		return []string{}
	}
	
	return strings.Split(value, separator)
}

// GetEnvMap 获取键值对类型环境变量
func GetEnvMap(key string, itemSeparator, kvSeparator string) map[string]string {
	value := os.Getenv(key)
	if value == "" {
		return map[string]string{}
	}
	
	result := make(map[string]string)
	items := strings.Split(value, itemSeparator)
	
	for _, item := range items {
		parts := strings.SplitN(item, kvSeparator, 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			result[key] = val
		}
	}
	
	return result
}

// ValidateEnvVars 验证必需的环境变量是否已设置
func ValidateEnvVars(requiredVars []string) error {
	var missingVars []string
	
	for _, key := range requiredVars {
		if os.Getenv(key) == "" {
			missingVars = append(missingVars, key)
		}
	}
	
	if len(missingVars) > 0 {
		return fmt.Errorf("以下必需的环境变量未设置: %s", strings.Join(missingVars, ", "))
	}
	
	return nil
}

// MaskSensitiveValue 掩码敏感值（用于日志）
func MaskSensitiveValue(value string) string {
	if len(value) <= 4 {
		return "***"
	}
	return value[:2] + "***" + value[len(value)-2:]
}

// GetEnvWithMask 获取环境变量并掩码敏感值
func GetEnvWithMask(key string, defaultValue string, mask bool) string {
	value := GetEnv(key, defaultValue)
	if mask && value != "" {
		return MaskSensitiveValue(value)
	}
	return value
}