package skills

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// FileSkillExecutor 基于文件系统的技能执行器
type FileSkillExecutor struct {
	skillsDir string
	timeout   time.Duration
}

// NewFileSkillExecutor 创建新的文件技能执行器
func NewFileSkillExecutor(skillsDir string, timeout time.Duration) *FileSkillExecutor {
	return &FileSkillExecutor{
		skillsDir: skillsDir,
		timeout:   timeout,
	}
}

// Execute 执行技能
func (e *FileSkillExecutor) Execute(skill *Skill, params map[string]string) (string, error) {
	// 验证参数
	if err := e.validateParams(skill, params); err != nil {
		return "", err
	}

	// 构建技能路径
	skillDir := filepath.Join(e.skillsDir, skill.Name)
	entryPath := filepath.Join(skillDir, skill.Entry)
	
	// 获取绝对路径
	absSkillDir, _ := filepath.Abs(skillDir)
	absEntryPath, _ := filepath.Abs(entryPath)
	
	log.Printf("技能目录: %s (绝对路径: %s)", skillDir, absSkillDir)
	log.Printf("入口文件路径: %s (绝对路径: %s)", entryPath, absEntryPath)
	log.Printf("入口文件相对路径: %s", skill.Entry)

	// 验证文件存在
	if _, err := os.Stat(absEntryPath); os.IsNotExist(err) {
		log.Printf("入口文件不存在: %s", absEntryPath)
		return "", fmt.Errorf("技能入口文件不存在: %s", absEntryPath)
	}
	log.Printf("入口文件验证通过")

	// 准备执行命令
	var cmd *exec.Cmd
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	// 相对于技能目录的入口文件路径
	entryRelative := skill.Entry

	runtimeLower := strings.ToLower(skill.Runtime)
	// 判断是否为Python运行时（兼容 python, python3, python3.x 等写法）
	isPythonRuntime := runtimeLower == "python" || runtimeLower == "python3" || strings.HasPrefix(runtimeLower, "python3.")

	switch {
	case isPythonRuntime:
		args := e.buildPythonArgs(skill, params)
		// 检查是否有虚拟环境，优先使用虚拟环境中的Python
		venvPython := filepath.Join(e.skillsDir, "..", ".venv", "bin", "python3")
		absVenvPython, _ := filepath.Abs(venvPython)
		if _, err := os.Stat(absVenvPython); err == nil {
			// 使用虚拟环境中的Python
			cmd = exec.CommandContext(ctx, absVenvPython, entryRelative)
			log.Printf("使用虚拟环境Python: %s (绝对路径: %s)", venvPython, absVenvPython)
		} else {
			// 使用系统Python
			cmd = exec.CommandContext(ctx, "python3", entryRelative)
			log.Printf("使用系统Python: python3 (虚拟环境Python不存在: %s)", absVenvPython)
		}
		cmd.Args = append(cmd.Args, args...)
	case runtimeLower == "go":
		args := e.buildGoArgs(params)
		cmd = exec.CommandContext(ctx, entryRelative, args...)
	case runtimeLower == "bash" || runtimeLower == "sh":
		args := e.buildBashArgs(params)
		cmd = exec.CommandContext(ctx, "bash", entryRelative)
		cmd.Args = append(cmd.Args, args...)
	case runtimeLower == "node" || runtimeLower == "nodejs":
		args := e.buildNodeArgs(params)
		cmd = exec.CommandContext(ctx, "node", entryRelative)
		cmd.Args = append(cmd.Args, args...)
	default:
		return "", fmt.Errorf("不支持的运行时: %s", skill.Runtime)
	}

	// 设置工作目录
	cmd.Dir = skillDir

	// 执行命令
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("技能执行超时")
		}
		// 合并 stderr 和 stdout 到错误信息中
		var detail strings.Builder
		if stderr.Len() > 0 {
			detail.WriteString(stderr.String())
		}
		if stdout.Len() > 0 {
			if detail.Len() > 0 {
				detail.WriteString("\n")
			}
			detail.WriteString(stdout.String())
		}
		if detail.Len() > 0 {
			return "", fmt.Errorf("技能执行失败: %s\n%s", err, detail.String())
		}
		return "", fmt.Errorf("技能执行失败: %w", err)
	}

	return stdout.String(), nil
}

// validateParams 验证参数
func (e *FileSkillExecutor) validateParams(skill *Skill, params map[string]string) error {
	for _, param := range skill.Params {
		if param.Required {
			value, exists := params[param.Name]
			if !exists || strings.TrimSpace(value) == "" {
				return fmt.Errorf("缺少必需参数: %s", param.Name)
			}
		}
	}
	return nil
}

// buildPythonArgs 构建Python脚本参数
// 默认使用位置参数，如果 skill.ArgsStyle 为 "named" 则使用 --key value 格式
func (e *FileSkillExecutor) buildPythonArgs(skill *Skill, params map[string]string) []string {
	var args []string
	if skill.ArgsStyle == "named" {
		// 命名参数格式: --key value
		for _, param := range skill.Params {
			if value, exists := params[param.Name]; exists && value != "" {
				args = append(args, fmt.Sprintf("--%s", param.Name), value)
			}
		}
	} else {
		// 位置参数格式（默认）: value1 value2 ...
		for _, param := range skill.Params {
			if value, exists := params[param.Name]; exists && value != "" {
				args = append(args, value)
			}
		}
	}
	return args
}

// buildGoArgs 构建Go程序参数
func (e *FileSkillExecutor) buildGoArgs(params map[string]string) []string {
	var args []string
	for key, value := range params {
		args = append(args, fmt.Sprintf("-%s=%s", key, value))
	}
	return args
}

// buildBashArgs 构建Bash脚本参数
func (e *FileSkillExecutor) buildBashArgs(params map[string]string) []string {
	var args []string
	for key, value := range params {
		args = append(args, fmt.Sprintf("%s=%s", key, value))
	}
	return args
}

// buildNodeArgs 构建Node.js脚本参数
func (e *FileSkillExecutor) buildNodeArgs(params map[string]string) []string {
	var args []string
	for key, value := range params {
		args = append(args, fmt.Sprintf("--%s=%s", key, value))
	}
	return args
}

// ExecuteByName 通过名称执行技能
func (e *FileSkillExecutor) ExecuteByName(skillName string, params map[string]string, loader SkillLoader) (string, error) {
	skill, err := loader.GetSkill(skillName)
	if err != nil {
		return "", err
	}
	return e.Execute(skill, params)
}