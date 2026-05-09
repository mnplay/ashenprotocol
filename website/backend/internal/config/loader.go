package config

import (
  "errors"
  "os"
  "regexp"

  "gopkg.in/yaml.v3"
)

var (
  idRegex          = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
  scriptTypeRegex = regexp.MustCompile(`^(go|python)$`)
)

type Config struct {
  Version    string     `yaml:"version"`
  Categories []Category `yaml:"categories"`
  Tools      []Tool     `yaml:"tools"`
  SkillsDir  string     `yaml:"skills_dir"`
}

type Category struct {
  Id   string `yaml:"id"`
  Name string `yaml:"name"`
  Icon string `yaml:"icon"`
}

type Tool struct {
  Id          string    `yaml:"id"`
  Name        string   `yaml:"name"`
  Category    string   `yaml:"category"`
  Description string   `yaml:"description"`
  Script      string   `yaml:"script"`
  ScriptType  string   `yaml:"script_type"`
  Params      []Param  `yaml:"params"`
  Output      Output   `yaml:"output"`
}

type Param struct {
  Key          string     `yaml:"key"`
  Label        string     `yaml:"label"`
  Type         string     `yaml:"type"`
  Placeholder  string     `yaml:"placeholder"`
  Required    bool       `yaml:"required"`
  Options     []string   `yaml:"options"`
  Validation  Validation `yaml:"validation"`
}

type Validation struct {
  Pattern  string   `yaml:"pattern"`
  Message  string   `yaml:"message"`
  SplitBy  []string `yaml:"split_by"`
}

type Output struct {
  Format         string   `yaml:"format"`
  SuccessPatterns []string `yaml:"success_patterns"`
  ErrorPatterns  []string `yaml:"error_patterns"`
}

func Load(path string) (*Config, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, err
  }

  var cfg Config
  if err := yaml.Unmarshal(data, &cfg); err != nil {
    return nil, err
  }

  if err := validateConfig(&cfg); err != nil {
    return nil, err
  }

  return &cfg, nil
}

func validateConfig(cfg *Config) error {
  if cfg.Version == "" {
    return errors.New("配置缺少 version 字段")
  }

  categoryIds := make(map[string]bool)
  for _, cat := range cfg.Categories {
    if cat.Id == "" {
      return errors.New("分类 ID 不能为空")
    }
    if !idRegex.MatchString(cat.Id) {
      return errors.New("分类 ID 格式无效: " + cat.Id)
    }
    if categoryIds[cat.Id] {
      return errors.New("重复的分类 ID: " + cat.Id)
    }
    categoryIds[cat.Id] = true
  }

  for _, tool := range cfg.Tools {
    if tool.Id == "" {
      return errors.New("工具 ID 不能为空")
    }
    if !idRegex.MatchString(tool.Id) {
      return errors.New("工具 ID 格式无效: " + tool.Id)
    }
    if tool.Script != "" && !idRegex.MatchString(tool.Script) {
      return errors.New("脚本名称格式无效: " + tool.Script)
    }
    if tool.ScriptType != "" && !scriptTypeRegex.MatchString(tool.ScriptType) {
      return errors.New("不支持的脚本类型: " + tool.ScriptType)
    }
    if tool.Category != "" && !categoryIds[tool.Category] {
      return errors.New("未知的分类: " + tool.Category)
    }

    for _, param := range tool.Params {
      if param.Key == "" {
        return errors.New("参数 key 不能为空")
      }
    }
  }

  return nil
}