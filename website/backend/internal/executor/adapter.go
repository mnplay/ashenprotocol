package executor

import (
	"time"
)

// ScriptExecutorAdapter 脚本执行器适配器
type ScriptExecutorAdapter struct {
	executor *ScriptExecutor
}

// NewScriptExecutorAdapter 创建脚本执行器适配器
func NewScriptExecutorAdapter(baseDir string, timeout time.Duration) *ScriptExecutorAdapter {
	executor := New(baseDir, timeout)
	return &ScriptExecutorAdapter{executor: executor}
}

// NewDefaultScriptExecutorAdapter 使用默认配置创建脚本执行器适配器
func NewDefaultScriptExecutorAdapter() *ScriptExecutorAdapter {
	baseDir := "./dist/scripts"
	timeout := 30 * time.Second
	return NewScriptExecutorAdapter(baseDir, timeout)
}

// Execute 执行脚本
func (a *ScriptExecutorAdapter) Execute(scriptName, scriptType string, params map[string]string) (string, error) {
	return a.executor.Execute(scriptName, scriptType, params)
}

// ValidateScript 验证脚本
func (a *ScriptExecutorAdapter) ValidateScript(scriptName, scriptType string) error {
	// 使用executor包的验证逻辑
	return a.executor.ValidateScript(scriptName, scriptType)
}
