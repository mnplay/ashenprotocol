package skills

// Skill 表示一个AI技能
type Skill struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Entry       string       `json:"entry"`
	Runtime     string       `json:"runtime"`
	ArgsStyle   string       `json:"args_style"` // "positional"(默认) 或 "named"(--key value)
	Params      []SkillParam `json:"params"`
	Context     string       `json:"context"` // SKILL.md 内容
}

// SkillParam 表示技能参数
type SkillParam struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// SkillMatch 表示LLM匹配到的技能
type SkillMatch struct {
	Skill  string            `json:"skill"`
	Params map[string]string `json:"params"`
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