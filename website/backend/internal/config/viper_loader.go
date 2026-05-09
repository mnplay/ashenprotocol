package config

import (
	"log"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// ---------------------------------------------------------------------------
// Package-level viper instance (lazily initialized via sync.Once)
// ---------------------------------------------------------------------------

var (
	viperOnce sync.Once
	globalV   *viper.Viper
)

// initViper 初始化全局 viper 实例，仅执行一次。
func initViper() {
	viperOnce.Do(func() {
		globalV = viper.New()
		globalV.SetConfigName(".env")
		globalV.SetConfigType("env")
		globalV.AddConfigPath(".")
		globalV.AddConfigPath("./website")
		globalV.SetEnvPrefix("")
		globalV.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
		globalV.AutomaticEnv()

		// 默认值（与 env_loader.go 保持一致）
		globalV.SetDefault("API_PORT", "6622")
		globalV.SetDefault("API_HOST", "127.0.0.1")
		globalV.SetDefault("SKILLS_DIR", "modules/skills")

		// 尝试读取 .env 文件；文件不存在仅打印警告，不影响后续 env 读取
		if err := globalV.ReadInConfig(); err != nil {
			log.Printf("[viper] 警告: 读取配置文件 .env 失败: %v", err)
		}
	})
}

// ---------------------------------------------------------------------------
// ViperLoader 结构体
// ---------------------------------------------------------------------------

// ViperLoader 基于 Viper 的配置加载器。
//
// 同时支持从 .env 文件和环境变量读取配置，并提供配置热更新能力。
// 包级辅助函数（SkillsDir、APIPort 等）与 ViperLoader 共享同一个 Viper 实例。
type ViperLoader struct {
	v          *viper.Viper
	configPath string
}

// NewViperLoader 创建并初始化 Viper 配置加载器。
//
// 配置项：
//   - 配置文件名称: ".env"
//   - 配置文件类型: "env"
//   - 搜索路径: ".", "./website"
//   - 环境变量前缀: 空（不添加前缀）
//   - 键名替换: 点号 (.) 替换为下划线 (_)
//
// 默认值：
//   - API_PORT: 6622
//   - API_HOST: 127.0.0.1
//   - SKILLS_DIR: modules/skills
func NewViperLoader() *ViperLoader {
	initViper()
	return &ViperLoader{
		v:          globalV,
		configPath: "website/config/manifest.ash",
	}
}

// Load 从 manifest 配置文件加载 Config 结构体。
func (l *ViperLoader) Load() (*Config, error) {
	return Load(l.configPath)
}

// LoadFromEnv 从环境变量 / .env 文件加载配置。
//
// 首先尝试读取 CONFIG_PATH 环境变量，若为空则使用默认路径
// "website/config/manifest.ash"，然后加载并返回 Config。
func (l *ViperLoader) LoadFromEnv() (*Config, error) {
	configPath := l.GetString("CONFIG_PATH")
	if configPath == "" {
		configPath = l.configPath
	}
	return Load(configPath)
}

// GetString 获取字符串类型配置值。
func (l *ViperLoader) GetString(key string) string {
	return l.v.GetString(key)
}

// GetInt 获取整型配置值。
func (l *ViperLoader) GetInt(key string) int {
	return l.v.GetInt(key)
}

// GetBool 获取布尔型配置值。
func (l *ViperLoader) GetBool(key string) bool {
	return l.v.GetBool(key)
}

// WatchConfig 监听配置文件变更并执行回调。
//
// 当 .env 文件发生变化时，自动重新加载配置并验证。验证通过后
// 调用 onChange 回调，传入最新的 Config 结构体。
func (l *ViperLoader) WatchConfig(onChange func(*Config)) {
	if onChange == nil {
		return
	}

	l.v.OnConfigChange(func(e fsnotify.Event) {
		log.Printf("[viper] 配置文件变更: %s (操作: %s)", e.Name, e.Op)

		// 重新加载 manifest 配置
		cfg, err := l.Load()
		if err != nil {
			log.Printf("[viper] 重新加载配置失败: %v", err)
			return
		}

		// 验证新配置
		if err := validateConfig(cfg); err != nil {
			log.Printf("[viper] 配置验证失败: %v", err)
			return
		}

		log.Printf("[viper] 配置更新成功")
		onChange(cfg)
	})

	l.v.WatchConfig()
}
