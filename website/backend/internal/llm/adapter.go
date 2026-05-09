package llm

import (
	"context"
	"fmt"

	"ashen-protocol/website/backend/internal/interfaces"
)

// ClientAdapter LLM客户端适配器
type ClientAdapter struct {
	client *Client
}

// NewClientAdapter 创建LLM客户端适配器
func NewClientAdapter(apiKey, apiBase, model string) *ClientAdapter {
	client := NewClient(apiKey, apiBase, model)
	return &ClientAdapter{client: client}
}

// NewClientAdapterFromEnv 从环境变量创建LLM客户端适配器
func NewClientAdapterFromEnv() (*ClientAdapter, error) {
	client, err := NewClientFromEnv()
	if err != nil {
		return nil, err
	}
	return &ClientAdapter{client: client}, nil
}

// ChatCompletion 聊天完成接口实现
func (a *ClientAdapter) ChatCompletion(ctx context.Context, messages []interfaces.Message) (*interfaces.ChatResponse, error) {
	// 将接口消息转换为内部消息
	internalMessages := make([]Message, len(messages))
	for i, msg := range messages {
		internalMessages[i] = Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}
	
	// 构建提示
	var prompt string
	if len(internalMessages) > 0 {
		prompt = internalMessages[len(internalMessages)-1].Content
	}
	
	// 调用原始Client的chatCompletion方法
	content, err := a.client.chatCompletion(prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}
	
	// 构建响应
	return &interfaces.ChatResponse{
		ID:      "chatcmpl-" + generateRandomID(),
		Object:  "chat.completion",
		Created: 0,
		Model:   a.client.Model(),
		Choices: []interfaces.Choice{
			{
				Message: interfaces.Message{
					Role:    "assistant",
					Content: content,
				},
			},
		},
		Usage: interfaces.Usage{
			PromptTokens:     0,
			CompletionTokens: 0,
			TotalTokens:      0,
		},
	}, nil
}

// GetModel 获取模型名称
func (a *ClientAdapter) GetModel() string {
	return a.client.Model()
}

// MatchSkill 匹配技能（向后兼容）
func (a *ClientAdapter) MatchSkill(ctx context.Context, instruction, skillsInfo string) (*interfaces.SkillMatch, error) {
	// 简化实现，暂时返回空匹配
	// TODO: 实现实际的技能匹配逻辑
	return &interfaces.SkillMatch{
		Skill:  "",
		Params: nil,
	}, nil
}

// 生成随机ID的简单实现
func generateRandomID() string {
	return "temp-id"
}

// ConvertMessage 转换消息类型（辅助函数）
func ConvertMessage(msg interfaces.Message) Message {
	return Message{
		Role:    msg.Role,
		Content: msg.Content,
	}
}

// ConvertMessages 转换消息列表（辅助函数）
func ConvertMessages(messages []interfaces.Message) []Message {
	result := make([]Message, len(messages))
	for i, msg := range messages {
		result[i] = ConvertMessage(msg)
	}
	return result
}
