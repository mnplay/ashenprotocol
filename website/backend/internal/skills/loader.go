package skills

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// FileSkillLoader 基于文件系统的技能加载器
type FileSkillLoader struct {
	skillsDir string
	skills    map[string]Skill
}

// NewFileSkillLoader 创建新的文件技能加载器
func NewFileSkillLoader(skillsDir string) (*FileSkillLoader, error) {
	absPath, err := filepath.Abs(skillsDir)
	if err != nil {
		return nil, fmt.Errorf("解析技能目录路径失败: %w", err)
	}

	loader := &FileSkillLoader{
		skillsDir: absPath,
		skills:    make(map[string]Skill),
	}

	if err := loader.loadAllSkills(); err != nil {
		return nil, err
	}

	return loader, nil
}

// LoadSkills 加载所有技能
func (l *FileSkillLoader) LoadSkills() ([]Skill, error) {
	skills := make([]Skill, 0, len(l.skills))
	for _, skill := range l.skills {
		skills = append(skills, skill)
	}
	return skills, nil
}

// GetSkill 获取指定名称的技能
func (l *FileSkillLoader) GetSkill(name string) (*Skill, error) {
	skill, exists := l.skills[name]
	if !exists {
		return nil, fmt.Errorf("技能不存在: %s", name)
	}
	return &skill, nil
}

// loadAllSkills 加载所有技能
func (l *FileSkillLoader) loadAllSkills() error {
	entries, err := os.ReadDir(l.skillsDir)
	if err != nil {
		return fmt.Errorf("读取技能目录失败: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillDir := filepath.Join(l.skillsDir, entry.Name())
		skill, err := l.loadSkill(skillDir)
		if err != nil {
			// 跳过加载失败的技能，继续加载其他技能
			fmt.Printf("警告: 加载技能 %s 失败: %v\n", entry.Name(), err)
			continue
		}

		l.skills[skill.Name] = *skill
	}

	return nil
}

// loadSkill 加载单个技能
func (l *FileSkillLoader) loadSkill(skillDir string) (*Skill, error) {
	// 读取 skill.json
	skillJSONPath := filepath.Join(skillDir, "skill.json")
	skillData, err := ioutil.ReadFile(skillJSONPath)
	if err != nil {
		return nil, fmt.Errorf("读取 skill.json 失败: %w", err)
	}

	var skill Skill
	if err := json.Unmarshal(skillData, &skill); err != nil {
		return nil, fmt.Errorf("解析 skill.json 失败: %w", err)
	}

	// 验证技能信息
	if skill.Name == "" {
		return nil, fmt.Errorf("技能名称不能为空")
	}
	if skill.Entry == "" {
		return nil, fmt.Errorf("技能入口文件不能为空")
	}
	if skill.Runtime == "" {
		return nil, fmt.Errorf("技能运行时不能为空")
	}

	// 读取 SKILL.md 作为上下文
	skillMDPath := filepath.Join(skillDir, "SKILL.md")
	if mdData, err := ioutil.ReadFile(skillMDPath); err == nil {
		skill.Context = string(mdData)
	}

	// 验证入口文件是否存在
	entryPath := filepath.Join(skillDir, skill.Entry)
	if _, err := os.Stat(entryPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("技能入口文件不存在: %s", entryPath)
	}

	return &skill, nil
}

// GetSkillContexts 获取所有技能的上下文信息
func (l *FileSkillLoader) GetSkillContexts() ([]string, error) {
	skills, err := l.LoadSkills()
	if err != nil {
		return nil, err
	}

	contexts := make([]string, 0, len(skills))
	for _, skill := range skills {
		context := fmt.Sprintf("技能名称: %s\n描述: %s\n参数: %v\n上下文:\n%s\n",
			skill.Name, skill.Description, skill.Params, skill.Context)
		contexts = append(contexts, context)
	}

	return contexts, nil
}

// GetSkillsPrompt 获取用于LLM提示的技能信息
func (l *FileSkillLoader) GetSkillsPrompt() (string, error) {
	skills, err := l.LoadSkills()
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	builder.WriteString("可用的技能列表:\n\n")

	for _, skill := range skills {
		builder.WriteString(fmt.Sprintf("## 技能: %s\n", skill.Name))
		builder.WriteString(fmt.Sprintf("描述: %s\n", skill.Description))
		builder.WriteString(fmt.Sprintf("运行时: %s\n", skill.Runtime))
		builder.WriteString("参数:\n")
		
		for _, param := range skill.Params {
			required := "可选"
			if param.Required {
				required = "必需"
			}
			builder.WriteString(fmt.Sprintf("  - %s: %s (%s)\n", param.Name, param.Description, required))
		}
		
		if skill.Context != "" {
			builder.WriteString(fmt.Sprintf("上下文:\n%s\n", skill.Context))
		}
		builder.WriteString("\n")
	}

	return builder.String(), nil
}