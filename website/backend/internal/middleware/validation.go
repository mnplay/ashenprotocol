package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ValidationRule 定义验证规则
type ValidationRule struct {
	// 字段名称
	Field string `json:"field"`
	// 字段类型：string, number, integer, boolean, email, url, phone, regex
	Type string `json:"type"`
	// 是否必需
	Required bool `json:"required"`
	// 最小长度（字符串）或最小值（数字）
	Min *int `json:"min,omitempty"`
	// 最大长度（字符串）或最大值（数字）
	Max *int `json:"max,omitempty"`
	// 正则表达式模式
	Pattern string `json:"pattern,omitempty"`
	// 自定义错误信息
	Message string `json:"message,omitempty"`
	// 允许的值列表
	AllowedValues []string `json:"allowed_values,omitempty"`
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidateJSONBody 验证JSON请求体中间件
func ValidateJSONBody(rules []ValidationRule) gin.HandlerFunc {
	return func(c *gin.Context) {
		var errors []ValidationError

		// 读取并缓存请求体，避免下游 handler 无法重新读取
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "读取请求体失败",
			})
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// 解析JSON
		var body map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "请求体格式错误",
				"errors":  []ValidationError{{Field: "body", Message: "无法解析JSON数据"}},
			})
			c.Abort()
			return
		}

		// 验证每个字段
		for _, rule := range rules {
			value, exists := body[rule.Field]
			
			// 检查必需字段
			if rule.Required && !exists {
				errors = append(errors, ValidationError{
					Field:   rule.Field,
					Message: fmt.Sprintf("%s是必需字段", rule.Field),
				})
				continue
			}

			// 如果字段不存在且不是必需，跳过验证
			if !exists {
				continue
			}

			// 根据类型验证
			switch rule.Type {
			case "string":
				strVal, ok := value.(string)
				if !ok {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为字符串", rule.Field),
					})
					continue
				}

				if rule.Required && strVal == "" {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能为空", rule.Field),
					})
					continue
				}

				if rule.Min != nil && len(strVal) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(strVal) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}

				if rule.Pattern != "" {
					matched, err := regexp.MatchString(rule.Pattern, strVal)
					if err != nil {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s正则表达式无效: %v", rule.Field, err),
						})
						continue
					}
					if !matched {
						if rule.Message != "" {
							errors = append(errors, ValidationError{
								Field:   rule.Field,
								Message: rule.Message,
							})
						} else {
							errors = append(errors, ValidationError{
								Field:   rule.Field,
								Message: fmt.Sprintf("%s格式无效", rule.Field),
							})
						}
					}
				}

				if len(rule.AllowedValues) > 0 {
					found := false
					for _, allowed := range rule.AllowedValues {
						if strings.EqualFold(strVal, allowed) {
							found = true
							break
						}
					}
					if !found {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s必须是以下值之一: %s", rule.Field, strings.Join(rule.AllowedValues, ", ")),
						})
					}
				}

			case "integer":
				// 尝试多种数字格式
				var intVal int64
				switch v := value.(type) {
				case float64:
					intVal = int64(v)
				case int:
					intVal = int64(v)
				case int64:
					intVal = v
				case string:
					num, err := strconv.ParseInt(v, 10, 64)
					if err != nil {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s必须为有效的整数", rule.Field),
						})
						continue
					}
					intVal = num
				default:
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为整数", rule.Field),
					})
					continue
				}

				if rule.Min != nil && intVal < int64(*rule.Min) {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能小于%d", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && intVal > int64(*rule.Max) {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能大于%d", rule.Field, *rule.Max),
					})
				}

			case "boolean":
				_, ok := value.(bool)
				if !ok {
					// 尝试从字符串转换
					strVal, ok := value.(string)
					if ok {
						if !(strVal == "true" || strVal == "false" || strVal == "1" || strVal == "0") {
							errors = append(errors, ValidationError{
								Field:   rule.Field,
								Message: fmt.Sprintf("%s必须为布尔值(true/false/1/0)", rule.Field),
							})
						}
					} else {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s必须为布尔值", rule.Field),
						})
					}
				}

			case "email":
				email, ok := value.(string)
				if !ok {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为字符串", rule.Field),
					})
					continue
				}

				// 简单的邮件格式验证
				emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
				if matched, _ := regexp.MatchString(emailRegex, email); !matched {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s格式无效", rule.Field),
					})
				}

			case "phone":
				phone, ok := value.(string)
				if !ok {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为字符串", rule.Field),
					})
					continue
				}

				// 简单的手机号格式验证（中国手机号）
				phoneRegex := `^1[3-9]\d{9}$`
				if matched, _ := regexp.MatchString(phoneRegex, phone); !matched {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s格式无效，应为11位手机号", rule.Field),
					})
				}

			case "object":
				// 对象类型只做存在性检查
				_, ok := value.(map[string]interface{})
				if !ok {
					// 也可能是数组
					_, ok := value.([]interface{})
					if !ok {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s必须为对象或数组", rule.Field),
						})
					}
				}

			default:
				// 对于其他类型，使用字符串验证
				strVal, ok := value.(string)
				if !ok {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为字符串", rule.Field),
					})
					continue
				}

				if rule.Required && strVal == "" {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能为空", rule.Field),
					})
					continue
				}

				if rule.Min != nil && len(strVal) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(strVal) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}
			}
		}

		// 如果有验证错误，返回错误响应
		if len(errors) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "参数验证失败",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		// 将验证后的数据存储到上下文中
		c.Set("validatedBody", body)
		c.Next()
	}
}

// ValidateQueryParams 验证查询参数中间件
func ValidateQueryParams(rules []ValidationRule) gin.HandlerFunc {
	return func(c *gin.Context) {
		var errors []ValidationError

		for _, rule := range rules {
			value := c.Query(rule.Field)
			
			// 检查必需字段
			if rule.Required && value == "" {
				errors = append(errors, ValidationError{
					Field:   rule.Field,
					Message: fmt.Sprintf("%s是必需参数", rule.Field),
				})
				continue
			}

			// 如果字段为空且不是必需，跳过验证
			if value == "" {
				continue
			}

			// 根据类型验证
			switch rule.Type {
			case "string":
				if rule.Required && value == "" {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能为空", rule.Field),
					})
					continue
				}

				if rule.Min != nil && len(value) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(value) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}

				if rule.Pattern != "" {
					matched, err := regexp.MatchString(rule.Pattern, value)
					if err != nil {
						errors = append(errors, ValidationError{
							Field:   rule.Field,
							Message: fmt.Sprintf("%s正则表达式无效: %v", rule.Field, err),
						})
						continue
					}
					if !matched {
						if rule.Message != "" {
							errors = append(errors, ValidationError{
								Field:   rule.Field,
								Message: rule.Message,
							})
						} else {
							errors = append(errors, ValidationError{
								Field:   rule.Field,
								Message: fmt.Sprintf("%s格式无效", rule.Field),
							})
						}
					}
				}

			case "integer":
				num, err := strconv.Atoi(value)
				if err != nil {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为有效的整数", rule.Field),
					})
					continue
				}

				if rule.Min != nil && num < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能小于%d", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && num > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能大于%d", rule.Field, *rule.Max),
					})
				}

			case "boolean":
				if value != "true" && value != "false" && value != "1" && value != "0" {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为布尔值(true/false/1/0)", rule.Field),
					})
				}

			default:
				// 对于其他类型，进行基本的字符串验证
				if rule.Min != nil && len(value) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(value) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}
			}
		}

		// 如果有验证错误，返回错误响应
		if len(errors) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "参数验证失败",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ValidateFormData 验证表单数据中间件
func ValidateFormData(rules []ValidationRule) gin.HandlerFunc {
	return func(c *gin.Context) {
		var errors []ValidationError

		for _, rule := range rules {
			value := c.PostForm(rule.Field)
			
			// 检查必需字段
			if rule.Required && value == "" {
				errors = append(errors, ValidationError{
					Field:   rule.Field,
					Message: fmt.Sprintf("%s是必需字段", rule.Field),
				})
				continue
			}

			// 如果字段为空且不是必需，跳过验证
			if value == "" {
				continue
			}

			// 根据类型验证
			switch rule.Type {
			case "string":
				if rule.Required && value == "" {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能为空", rule.Field),
					})
					continue
				}

				if rule.Min != nil && len(value) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(value) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}

			case "integer":
				num, err := strconv.Atoi(value)
				if err != nil {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s必须为有效的整数", rule.Field),
					})
					continue
				}

				if rule.Min != nil && num < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能小于%d", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && num > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s不能大于%d", rule.Field, *rule.Max),
					})
				}

			default:
				// 对于其他类型，进行基本的字符串验证
				if rule.Min != nil && len(value) < *rule.Min {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能少于%d个字符", rule.Field, *rule.Min),
					})
				}

				if rule.Max != nil && len(value) > *rule.Max {
					errors = append(errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("%s长度不能超过%d个字符", rule.Field, *rule.Max),
					})
				}
			}
		}

		// 如果有验证错误，返回错误响应
		if len(errors) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "参数验证失败",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// 预定义的验证规则
var (
	// 工具执行请求验证规则
	ToolExecutionRules = []ValidationRule{
		{
			Field:    "toolId",
			Type:     "string",
			Required: true,
			Min:      pointer(1),
			Max:      pointer(50),
		},
		{
			Field:    "params",
			Type:     "object",
			Required: true,
		},
	}

	// AI技能指令验证规则
	AISkillRules = []ValidationRule{
		{
			Field:    "instruction",
			Type:     "string",
			Required: true,
			Min:      pointer(5),
			Max:      pointer(1000),
		},
	}

	// 通用ID验证规则
	IDValidationRules = []ValidationRule{
		{
			Field:    "id",
			Type:     "string",
			Required: true,
			Min:      pointer(1),
			Max:      pointer(100),
			Pattern:  "^[a-zA-Z0-9_-]+$",
			Message:  "ID只能包含字母、数字、下划线和短横线",
		},
	}
)

// 辅助函数：创建指针
func pointer(v int) *int {
	return &v
}