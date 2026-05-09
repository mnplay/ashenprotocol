package interfaces

import (
	"ashen-protocol/website/backend/internal/config"
	"context"
	"net/http"
)

// ConfigLoader 配置加载器接口
type ConfigLoader interface {
	Load() (*config.Config, error)
	LoadFromEnv() (*config.Config, error)
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
}

// ScriptExecutor 脚本执行器接口
type ScriptExecutor interface {
	Execute(scriptName, scriptType string, params map[string]string) (string, error)
	ValidateScript(scriptName, scriptType string) error
}

// SkillLoader 技能加载器接口
type SkillLoader interface {
	LoadSkills() ([]Skill, error)
	GetSkill(name string) (*Skill, error)
	GetSkillsPrompt() (string, error)
}

// SkillExecutor 技能执行器接口
type SkillExecutor interface {
	Execute(skill *Skill, params map[string]string) (string, error)
}

// LLMClient LLM客户端接口
type LLMClient interface {
	ChatCompletion(ctx context.Context, messages []Message) (*ChatResponse, error)
	GetModel() string
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice 聊天选择
type Choice struct {
	Message Message `json:"message"`
}

// Usage 使用量统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// SkillMatch 技能匹配结果
type SkillMatch struct {
	Skill  string            `json:"skill"`
	Params map[string]string `json:"params"`
}

// Message 聊天消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Skill 表示一个AI技能
type Skill struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Entry       string       `json:"entry"`
	Runtime     string       `json:"runtime"`
	ArgsStyle   string       `json:"args_style"`
	Params      []SkillParam `json:"params"`
	Context     string       `json:"context"`
}

// SkillParam 表示技能参数
type SkillParam struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// ResponseWriter 响应编写器接口
type ResponseWriter interface {
	JSON(code int, obj any)
	String(code int, format string, values ...any)
	Header() http.Header
}

// Request 请求接口
type Request interface {
	ShouldBindJSON(obj any) error
	Param(key string) string
	GetHeader(key string) string
}
