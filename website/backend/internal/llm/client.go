package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client OpenAI兼容客户端
type Client struct {
	apiKey     string
	apiBase    string
	model      string
	httpClient *http.Client
}

// NewClient 创建新的LLM客户端
func NewClient(apiKey, apiBase, model string) *Client {
	return &Client{
		apiKey:  apiKey,
		apiBase: apiBase,
		model:   model,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewClientFromEnv 从环境变量创建客户端
func NewClientFromEnv() (*Client, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY 环境变量未设置")
	}

	apiBase := os.Getenv("OPENAI_API_BASE")
	if apiBase == "" {
		apiBase = "https://api.openai.com/v1"
	}

	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4"
	}

	return NewClient(apiKey, apiBase, model), nil
}

// ChatCompletionRequest 聊天补全请求
type ChatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message 消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse 聊天补全响应
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice 选择
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage 使用量
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// SkillMatchRequest 技能匹配请求
type SkillMatchRequest struct {
	Instruction string `json:"instruction"`
	SkillsInfo  string `json:"skills_info"`
}

// SkillMatchResponse 技能匹配响应
type SkillMatchResponse struct {
	Skill  string            `json:"skill"`
	Params map[string]string `json:"params"`
}

// MatchSkill 匹配用户指令到技能
func (c *Client) MatchSkill(instruction, skillsInfo string) (*SkillMatchResponse, error) {
	prompt := c.buildSkillMatchPrompt(instruction, skillsInfo)
	
	response, err := c.chatCompletion(prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}

	return c.parseSkillMatchResponse(response)
}

// buildSkillMatchPrompt 构建技能匹配提示
func (c *Client) buildSkillMatchPrompt(instruction, skillsInfo string) string {
	return fmt.Sprintf(`你是一个技能匹配助手。根据用户指令，从以下可用技能中选择最合适的技能，并提取参数。

%s

用户指令: %s

请严格按照以下JSON格式返回结果:
{
  "skill": "技能名称",
  "params": {
    "参数名1": "参数值1",
    "参数名2": "参数值2"
  }
}

要求:
1. 技能名称必须完全匹配上述技能列表中的名称
2. 只返回JSON，不要有其他内容
3. 如果无法匹配任何技能，返回: {"skill": "", "params": {}}
4. 参数值从用户指令中提取，如果没有提供则使用空字符串

现在请分析用户指令并返回JSON:`, skillsInfo, instruction)
}

// ChatCompletion 调用聊天补全API（公共方法）
func (c *Client) ChatCompletion(ctx context.Context, messages []Message) (string, error) {
	prompt := ""
	if len(messages) > 0 {
		prompt = messages[len(messages)-1].Content
	}
	return c.chatCompletion(prompt)
}

// chatCompletion 调用聊天补全API（内部方法）
func (c *Client) chatCompletion(prompt string) (string, error) {
	url := fmt.Sprintf("%s/chat/completions", c.apiBase)

	request := ChatCompletionRequest{
		Model: c.model,
		Messages: []Message{
			{
				Role:    "system",
				Content: "你是一个技能匹配助手，请严格按照要求返回JSON格式的结果。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return "", fmt.Errorf("API返回错误状态码 %d: %s", resp.StatusCode, string(body))
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("API返回空结果")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// parseSkillMatchResponse 解析技能匹配响应
func (c *Client) parseSkillMatchResponse(response string) (*SkillMatchResponse, error) {
	// 清理响应，提取JSON部分
	response = strings.TrimSpace(response)
	
	// 尝试找到JSON开始和结束位置
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")
	
	if start == -1 || end == -1 || end <= start {
		return nil, fmt.Errorf("响应中未找到有效的JSON")
	}
	
	jsonStr := response[start : end+1]
	
	var match SkillMatchResponse
	if err := json.Unmarshal([]byte(jsonStr), &match); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}
	
	return &match, nil
}

// TestConnection 测试API连接
func (c *Client) TestConnection() error {
	url := fmt.Sprintf("%s/models", c.apiBase)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API连接测试失败，状态码: %d", resp.StatusCode)
	}
	
	return nil
}

// Model 返回模型名称
func (c *Client) Model() string {
	return c.model
}

// GetModel 获取模型名称（兼容性方法）
func (c *Client) GetModel() string {
	return c.model
}