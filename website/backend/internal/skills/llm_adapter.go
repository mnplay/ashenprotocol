package skills

import (
	"encoding/json"
	"fmt"
	"strings"

	"ashen-protocol/website/backend/internal/interfaces"
	"context"
)

// MatchSkillFromLLM 使用LLM客户端匹配技能
func MatchSkillFromLLM(llmClient interfaces.LLMClient, instruction, skillsInfo string) (*SkillMatch, error) {
	if llmClient == nil {
		return nil, fmt.Errorf("LLM客户端未初始化")
	}

	// 构建提示
	prompt := buildSkillMatchingPrompt(instruction, skillsInfo)

	// 调用LLM
	messages := []interfaces.Message{
		{Role: "system", Content: "你是一个技能匹配助手，根据用户指令匹配最合适的技能。"},
		{Role: "user", Content: prompt},
	}

	response, err := llmClient.ChatCompletion(context.Background(), messages)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}

	// 解析响应
	match, err := parseLLMResponse(response.Choices[0].Message.Content)
	if err != nil {
		return nil, fmt.Errorf("解析LLM响应失败: %w", err)
	}

	return match, nil
}

func buildSkillMatchingPrompt(instruction, skillsInfo string) string {
	return fmt.Sprintf(`用户指令: %s

可用技能列表:
%s

请根据用户指令，从上面的技能列表中选择最合适的技能。如果多个技能都合适，选择最准确的那个。
如果用户指令无法匹配任何技能，或者技能列表为空，请返回空JSON。

请以以下JSON格式返回结果:
{
  "skill": "技能名称",
  "params": {
    "参数名1": "参数值1",
    "参数名2": "参数值2"
  }
}

注意事项:
1. 技能名称必须完全匹配技能列表中的名称
2. 参数必须符合技能的参数定义
3. 如果无法匹配，返回空JSON: {}

请直接返回JSON，不要有其他文本。`, instruction, skillsInfo)
}

func parseLLMResponse(response string) (*SkillMatch, error) {
	// 清理响应，提取JSON部分
	response = strings.TrimSpace(response)
	
	// 尝试找到JSON开始和结束位置
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")
	
	if start == -1 || end == -1 || end <= start {
		// 可能是空响应，返回空结果
		return &SkillMatch{
			Skill:  "",
			Params: nil,
		}, nil
	}
	
	jsonStr := response[start : end+1]
	
	var match SkillMatch
	if err := json.Unmarshal([]byte(jsonStr), &match); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w, 响应: %s", err, response)
	}
	
	return &match, nil
}
