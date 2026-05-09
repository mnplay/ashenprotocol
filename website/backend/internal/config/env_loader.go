package config

import (
	"os"
	"strconv"

	"ashen-protocol/website/backend/internal/utils"
)

// EnvConfigLoader 环境变量配置加载器
type EnvConfigLoader struct {
	configPath string
}

// NewEnvConfigLoader 创建新的环境变量配置加载器
func NewEnvConfigLoader() *EnvConfigLoader {
	return &EnvConfigLoader{
		configPath: "website/config/manifest.ash",
	}
}

// Load 从配置文件中加载配置
func (l *EnvConfigLoader) Load() (*Config, error) {
	return Load(l.configPath)
}

// LoadFromEnv 从环境变量加载配置
func (l *EnvConfigLoader) LoadFromEnv() (*Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "website/config/manifest.ash"
	}

	// 设置默认值
	if os.Getenv("SKILLS_DIR") == "" {
		os.Setenv("SKILLS_DIR", "modules/skills")
	}
	if os.Getenv("API_HOST") == "" {
		os.Setenv("API_HOST", "127.0.0.1")
	}
	if os.Getenv("API_PORT") == "" {
		os.Setenv("API_PORT", "6622")
	}

	return Load(configPath)
}

// GetString 获取字符串类型配置
func (l *EnvConfigLoader) GetString(key string) string {
	return utils.GetEnv(key, "")
}

// GetInt 获取整型配置
func (l *EnvConfigLoader) GetInt(key string) int {
	value, err := utils.GetEnvInt(key, 0)
	if err != nil {
		return 0
	}
	return value
}

// GetBool 获取布尔型配置
func (l *EnvConfigLoader) GetBool(key string) bool {
	return utils.GetEnvBool(key, false)
}

// SkillsDir 返回技能目录
func SkillsDir() string {
	return utils.GetEnv("SKILLS_DIR", "modules/skills")
}

// APIPort 返回API端口
func APIPort() int {
	port, err := strconv.Atoi(utils.GetEnv("API_PORT", "6622"))
	if err != nil {
		return 6622
	}
	return port
}

// APIHost 返回API主机
func APIHost() string {
	return utils.GetEnv("API_HOST", "127.0.0.1")
}

// APITimeout 返回API超时时间
func APITimeout() int {
	timeout, err := strconv.Atoi(utils.GetEnv("API_TIMEOUT", "30"))
	if err != nil {
		return 30
	}
	return timeout
}
