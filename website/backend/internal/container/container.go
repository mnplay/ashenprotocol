package container

import (
	"ashen-protocol/website/backend/internal/config"
	"ashen-protocol/website/backend/internal/executor"
	"ashen-protocol/website/backend/internal/interfaces"
	"ashen-protocol/website/backend/internal/llm"
	"ashen-protocol/website/backend/internal/skills"
	"log"
	"os"
)

// Container 依赖注入容器
type Container struct {
	configLoader  interfaces.ConfigLoader
	scriptExec    interfaces.ScriptExecutor
	skillLoader   interfaces.SkillLoader
	skillExec     interfaces.SkillExecutor
	llmClient     interfaces.LLMClient
}

// NewContainer 创建新的依赖注入容器
func NewContainer() (*Container, error) {
	// 创建配置加载器
	configLoader := config.NewEnvConfigLoader()

	// 加载配置以获取技能目录
	cfg, err := configLoader.LoadFromEnv()
	if err != nil {
		return nil, err
	}

	// 创建脚本执行器
	scriptExec := executor.NewDefaultScriptExecutorAdapter()

	// 创建技能加载器
	skillsDir := cfg.SkillsDir
	if skillsDir == "" {
		skillsDir = "modules/skills"
	}
	
	var skillLoader interfaces.SkillLoader
	if _, err := os.Stat(skillsDir); err == nil {
		loader, err := skills.NewFileSkillLoaderAdapter(skillsDir)
		if err != nil {
			log.Printf("警告: 技能加载器初始化失败: %v", err)
		} else {
			skillLoader = loader
		}
	}

	// 创建技能执行器
	var skillExec interfaces.SkillExecutor
	if skillLoader != nil {
		skillExec = skills.NewFileSkillExecutorAdapter(skillsDir, 60)
	}

	// 创建LLM客户端
	var llmClient interfaces.LLMClient
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		client, err := llm.NewClientAdapterFromEnv()
		if err != nil {
			log.Printf("警告: LLM客户端初始化失败: %v", err)
		} else {
			llmClient = client
		}
	}

	return &Container{
		configLoader: configLoader,
		scriptExec:   scriptExec,
		skillLoader:  skillLoader,
		skillExec:    skillExec,
		llmClient:    llmClient,
	}, nil
}

// ConfigLoader 返回配置加载器
func (c *Container) ConfigLoader() interfaces.ConfigLoader {
	return c.configLoader
}

// ScriptExecutor 返回脚本执行器
func (c *Container) ScriptExecutor() interfaces.ScriptExecutor {
	return c.scriptExec
}

// SkillLoader 返回技能加载器
func (c *Container) SkillLoader() interfaces.SkillLoader {
	return c.skillLoader
}

// SkillExecutor 返回技能执行器
func (c *Container) SkillExecutor() interfaces.SkillExecutor {
	return c.skillExec
}

// LLMClient 返回LLM客户端
func (c *Container) LLMClient() interfaces.LLMClient {
	return c.llmClient
}

// Config 返回当前配置
func (c *Container) Config() *config.Config {
	cfg, _ := c.configLoader.Load()
	return cfg
}
