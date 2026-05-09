package skills

import (
	"ashen-protocol/website/backend/internal/interfaces"
	"time"
)

// skillAdapter 适配器，将内部Skill转换为接口Skill
type skillAdapter struct {
	skill *Skill
}

// ToInterfacesSkill 将内部Skill转换为接口Skill
func ToInterfacesSkill(skill *Skill) *interfaces.Skill {
	if skill == nil {
		return nil
	}
	
	return &interfaces.Skill{
		Name:        skill.Name,
		Description: skill.Description,
		Entry:       skill.Entry,
		Runtime:     skill.Runtime,
		ArgsStyle:   skill.ArgsStyle,
		Params:      toInterfacesParams(skill.Params),
		Context:     skill.Context,
	}
}

func toInterfacesParams(params []SkillParam) []interfaces.SkillParam {
	if params == nil {
		return nil
	}
	
	result := make([]interfaces.SkillParam, len(params))
	for i, p := range params {
		result[i] = interfaces.SkillParam{
			Name:        p.Name,
			Description: p.Description,
			Required:    p.Required,
		}
	}
	return result
}

// FromInterfacesSkill 将接口Skill转换为内部Skill
func FromInterfacesSkill(skill *interfaces.Skill) *Skill {
	if skill == nil {
		return nil
	}
	
	return &Skill{
		Name:        skill.Name,
		Description: skill.Description,
		Entry:       skill.Entry,
		Runtime:     skill.Runtime,
		ArgsStyle:   skill.ArgsStyle,
		Params:      fromInterfacesParams(skill.Params),
		Context:     skill.Context,
	}
}

func fromInterfacesParams(params []interfaces.SkillParam) []SkillParam {
	if params == nil {
		return nil
	}
	
	result := make([]SkillParam, len(params))
	for i, p := range params {
		result[i] = SkillParam{
			Name:        p.Name,
			Description: p.Description,
			Required:    p.Required,
		}
	}
	return result
}

// FileSkillLoaderAdapter FileSkillLoader的接口适配器
type FileSkillLoaderAdapter struct {
	loader *FileSkillLoader
}

// NewFileSkillLoaderAdapter 创建FileSkillLoader适配器
func NewFileSkillLoaderAdapter(skillsDir string) (*FileSkillLoaderAdapter, error) {
	loader, err := NewFileSkillLoader(skillsDir)
	if err != nil {
		return nil, err
	}
	return &FileSkillLoaderAdapter{loader: loader}, nil
}

// LoadSkills 加载所有技能
func (a *FileSkillLoaderAdapter) LoadSkills() ([]interfaces.Skill, error) {
	skills, err := a.loader.LoadSkills()
	if err != nil {
		return nil, err
	}
	
	result := make([]interfaces.Skill, len(skills))
	for i, skill := range skills {
		result[i] = *ToInterfacesSkill(&skill)
	}
	return result, nil
}

// GetSkill 获取指定名称的技能
func (a *FileSkillLoaderAdapter) GetSkill(name string) (*interfaces.Skill, error) {
	skill, err := a.loader.GetSkill(name)
	if err != nil {
		return nil, err
	}
	return ToInterfacesSkill(skill), nil
}

// GetSkillsPrompt 获取技能提示
func (a *FileSkillLoaderAdapter) GetSkillsPrompt() (string, error) {
	return a.loader.GetSkillsPrompt()
}

// FileSkillExecutorAdapter FileSkillExecutor的接口适配器
type FileSkillExecutorAdapter struct {
	executor *FileSkillExecutor
}

// NewFileSkillExecutorAdapter 创建FileSkillExecutor适配器
func NewFileSkillExecutorAdapter(skillsDir string, timeout int64) *FileSkillExecutorAdapter {
	executor := NewFileSkillExecutor(skillsDir, time.Duration(timeout)*time.Second)
	return &FileSkillExecutorAdapter{executor: executor}
}

// Execute 执行技能
func (a *FileSkillExecutorAdapter) Execute(skill *interfaces.Skill, params map[string]string) (string, error) {
	internalSkill := FromInterfacesSkill(skill)
	return a.executor.Execute(internalSkill, params)
}
