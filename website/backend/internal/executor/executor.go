package executor

import (
  "context"
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "regexp"
  "sort"
  "strings"
  "time"
)

var (
  allowedScriptRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
  paramKeyRegex     = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
  defaultTimeout   = 30 * time.Second
)

type ScriptExecutor struct {
  BaseDir  string
  Timeout  time.Duration
}

func New(baseDir string, timeout time.Duration) *ScriptExecutor {
  t := timeout
  if t <= 0 {
    t = defaultTimeout
  }
  return &ScriptExecutor{BaseDir: baseDir, Timeout: t}
}

// ValidateScript 验证脚本
func (e *ScriptExecutor) ValidateScript(scriptName, scriptType string) error {
  if !allowedScriptRegex.MatchString(scriptName) {
    return fmt.Errorf("无效的脚本名称")
  }
  
  // 检查文件是否存在
  scriptPath := filepath.Join(e.BaseDir, scriptName)
  if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
    return fmt.Errorf("脚本文件不存在: %s", scriptName)
  }
  
  return nil
}

func (e *ScriptExecutor) Execute(scriptName string, scriptType string, params map[string]string) (string, error) {
  if err := e.ValidateScript(scriptName, scriptType); err != nil {
    return "", err
  }

  scriptPath := filepath.Join(e.BaseDir, scriptName)
  absPath, err := filepath.Abs(scriptPath)
  if err != nil {
    return "", fmt.Errorf("脚本路径解析失败")
  }

  absDir, err := filepath.Abs(e.BaseDir)
  if err != nil {
    return "", fmt.Errorf("基础目录解析失败")
  }

  if !isSubPath(absDir, absPath) {
    return "", fmt.Errorf("脚本路径无效")
  }

  ctx, cancel := context.WithTimeout(context.Background(), e.Timeout)
  defer cancel()

  var cmd *exec.Cmd
  switch strings.ToLower(scriptType) {
  case "go":
    args := buildCliArgs(params)
    cmd = exec.CommandContext(ctx, absPath, args...)
  case "python":
    cmd = exec.CommandContext(ctx, "python3", absPath)
  default:
    return "", fmt.Errorf("不支持的脚本类型: %s", scriptType)
  }

  cmd.Dir = absDir
  cmd.Env = append(os.Environ(), formatParams(params)...)

  output, err := cmd.CombinedOutput()
  if err != nil {
    if ctx.Err() == context.DeadlineExceeded {
      return "", fmt.Errorf("脚本执行超时（%v 秒）", e.Timeout.Seconds())
    }
    return string(output), fmt.Errorf("脚本执行失败: %w", err)
  }

  return string(output), nil
}

func isSubPath(parent, child string) bool {
  rel, err := filepath.Rel(parent, child)
  if err != nil {
    return false
  }
  return !strings.HasPrefix(rel, "..") && !strings.Contains(rel, "..")
}

// buildCliArgs 将参数转为 -key=value 格式的 CLI 参数
// 匹配 modules/scripts/ 下所有 Go 脚本的 os.Args 解析方式
func buildCliArgs(params map[string]string) []string {
  var args []string
  for _, k := range sortedKeys(params) {
    v := params[k]
    if paramKeyRegex.MatchString(k) {
      args = append(args, fmt.Sprintf("-%s=%s", k, v))
    }
  }
  return args
}

func sortedKeys(m map[string]string) []string {
  keys := make([]string, 0, len(m))
  for k := range m {
    keys = append(keys, k)
  }
  sort.Strings(keys)
  return keys
}

func formatParams(params map[string]string) []string {
  var env []string
  for k, v := range params {
    if paramKeyRegex.MatchString(k) {
      env = append(env, fmt.Sprintf("%s=%s", strings.ToUpper(k), v))
    }
  }
  return env
}
