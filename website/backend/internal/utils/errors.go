package utils

import (
	"fmt"
	"runtime"
	"strings"
)

// ErrorType 错误类型
type ErrorType string

const (
	// ErrorTypeValidation 参数验证错误
	ErrorTypeValidation ErrorType = "VALIDATION_ERROR"
	// ErrorTypeNotFound 未找到错误
	ErrorTypeNotFound ErrorType = "NOT_FOUND_ERROR"
	// ErrorTypeUnauthorized 未授权错误
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED_ERROR"
	// ErrorTypeInternal 内部服务器错误
	ErrorTypeInternal ErrorType = "INTERNAL_ERROR"
	// ErrorTypeExternal 外部服务错误
	ErrorTypeExternal ErrorType = "EXTERNAL_ERROR"
	// ErrorTypeTimeout 超时错误
	ErrorTypeTimeout ErrorType = "TIMEOUT_ERROR"
)

// AppError 应用程序错误
type AppError struct {
	Type       ErrorType `json:"type"`
	Message    string    `json:"message"`
	Details    string    `json:"details,omitempty"`
	StackTrace string    `json:"stack_trace,omitempty"`
	Err        error     `json:"-"`
}

// Error 实现error接口
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (details: %s)", e.Type, e.Message, e.Err.Error())
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Unwrap 支持错误链
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewError 创建新的应用程序错误
func NewError(errorType ErrorType, message string) *AppError {
	return &AppError{
		Type:    errorType,
		Message: message,
	}
}

// Wrap 包装错误并添加上下文
func Wrap(err error, errorType ErrorType, message string) *AppError {
	appErr := &AppError{
		Type:    errorType,
		Message: message,
		Err:     err,
	}
	
	// 获取调用栈
	if err != nil {
		appErr.Details = err.Error()
	}
	
	// 生成简化调用栈
	pc := make([]uintptr, 10)
	n := runtime.Callers(2, pc)
	if n > 0 {
		frames := runtime.CallersFrames(pc[:n])
		var stack []string
		for {
			frame, more := frames.Next()
			if !strings.Contains(frame.File, "runtime/") {
				stack = append(stack, fmt.Sprintf("%s:%d %s", frame.File, frame.Line, frame.Function))
			}
			if !more {
				break
			}
		}
		if len(stack) > 0 {
			appErr.StackTrace = strings.Join(stack, "\n")
		}
	}
	
	return appErr
}

// Wrapf 包装错误并格式化消息
func Wrapf(err error, errorType ErrorType, format string, args ...interface{}) *AppError {
	return Wrap(err, errorType, fmt.Sprintf(format, args...))
}

// ValidationError 创建参数验证错误
func ValidationError(message string, details ...string) *AppError {
	err := NewError(ErrorTypeValidation, message)
	if len(details) > 0 {
		err.Details = strings.Join(details, "; ")
	}
	return err
}

// NotFoundError 创建未找到错误
func NotFoundError(message string) *AppError {
	return NewError(ErrorTypeNotFound, message)
}

// UnauthorizedError 创建未授权错误
func UnauthorizedError(message string) *AppError {
	return NewError(ErrorTypeUnauthorized, message)
}

// InternalError 创建内部服务器错误
func InternalError(message string) *AppError {
	return NewError(ErrorTypeInternal, message)
}

// ExternalError 创建外部服务错误
func ExternalError(message string) *AppError {
	return NewError(ErrorTypeExternal, message)
}

// TimeoutError 创建超时错误
func TimeoutError(message string) *AppError {
	return NewError(ErrorTypeTimeout, message)
}

// IsValidationError 检查是否是参数验证错误
func IsValidationError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Type == ErrorTypeValidation
	}
	return false
}

// IsNotFoundError 检查是否是未找到错误
func IsNotFoundError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Type == ErrorTypeNotFound
	}
	return false
}

// IsUnauthorizedError 检查是否是未授权错误
func IsUnauthorizedError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Type == ErrorTypeUnauthorized
	}
	return false
}

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Type    ErrorType `json:"type"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
}

// ToErrorResponse 将错误转换为错误响应
func ToErrorResponse(err error) ErrorResponse {
	if appErr, ok := err.(*AppError); ok {
		return ErrorResponse{
			Type:    appErr.Type,
			Message: appErr.Message,
			Details: appErr.Details,
		}
	}
	
	// 对于非AppError，返回通用内部错误
	return ErrorResponse{
		Type:    ErrorTypeInternal,
		Message: "内部服务器错误",
		Details: err.Error(),
	}
}