package config

import (
  "testing"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// validConfig returns a minimal Config that passes validation. Tests can
// mutate it to introduce specific violations.
func validConfig() *Config {
  return &Config{
    Version: "1.0",
    Categories: []Category{
      {Id: "tool", Name: "工具", Icon: "🔧"},
    },
    Tools: []Tool{
      {
        Id:         "my-tool",
        Name:       "My Tool",
        Category:   "tool",
        Description: "A valid test tool",
        Script:     "my-script",
        ScriptType: "python",
        Params: []Param{
          {Key: "input", Label: "Input", Required: true},
        },
      },
    },
  }
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// TestValidConfigPassesValidation verifies that a correctly structured Config
// passes validateConfig without any errors.
func TestValidConfigPassesValidation(t *testing.T) {
  cfg := validConfig()
  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() returned unexpected error for valid config: %v", err)
  }
}

// TestEmptyVersionFailsValidation verifies that a config without a version
// field is rejected.
func TestEmptyVersionFailsValidation(t *testing.T) {
  cfg := validConfig()
  cfg.Version = ""

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for empty version, got nil")
  }
  if err.Error() != "配置缺少 version 字段" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestEmptyCategoryIDFailsValidation verifies that a category with an empty
// ID is rejected.
func TestEmptyCategoryIDFailsValidation(t *testing.T) {
  cfg := validConfig()
  cfg.Categories = []Category{
    {Id: "", Name: "Empty ID"},
  }

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for empty category ID, got nil")
  }
  if err.Error() != "分类 ID 不能为空" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestInvalidCategoryIDFormat verifies that category IDs not matching the
// pattern ^[a-z][a-z0-9_-]*$ are rejected.
func TestInvalidCategoryIDFormat(t *testing.T) {
  tests := []struct {
    name  string
    catID string
  }{
    {"uppercase letter", "Tool"},
    {"starts with digit", "1tool"},
    {"contains space", "my tool"},
    {"contains special char", "tool@id"},
    {"empty string", ""},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      cfg := validConfig()
      cfg.Categories = []Category{{Id: tt.catID, Name: "Test"}}
      // Remove the default tool that references the original category so we
      // don't trigger "未知的分类" before we reach the ID check.
      cfg.Tools = nil

      err := validateConfig(cfg)
      if err == nil {
        t.Fatalf("validateConfig() expected error for category ID %q, got nil", tt.catID)
      }
    })
  }
}

// TestDuplicateCategoryID verifies that duplicate category IDs are detected.
func TestDuplicateCategoryID(t *testing.T) {
  cfg := validConfig()
  cfg.Categories = []Category{
    {Id: "dup", Name: "First"},
    {Id: "dup", Name: "Second"},
  }
  // Clear tools that reference the original category.
  cfg.Tools = nil

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for duplicate category ID, got nil")
  }
  if err.Error() != "重复的分类 ID: dup" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestEmptyToolIDFailsValidation verifies that a tool with an empty ID is
// rejected.
func TestEmptyToolIDFailsValidation(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{
    {Id: "", Name: "No ID"},
  }

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for empty tool ID, got nil")
  }
  if err.Error() != "工具 ID 不能为空" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestInvalidToolIDFormat verifies that tool IDs not matching the ID pattern
// are rejected.
func TestInvalidToolIDFormat(t *testing.T) {
  tests := []struct {
    name   string
    toolID string
  }{
    {"uppercase letter", "MyTool"},
    {"starts with digit", "2tool"},
    {"contains space", "my tool"},
    {"contains special char", "tool@name"},
    {"empty string", ""},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      cfg := validConfig()
      cfg.Tools = []Tool{{Id: tt.toolID, Name: "Test"}}

      err := validateConfig(cfg)
      if err == nil {
        t.Fatalf("validateConfig() expected error for tool ID %q, got nil", tt.toolID)
      }
    })
  }
}

// TestInvalidScriptName verifies that a tool with an invalid script name is
// rejected.
func TestInvalidScriptName(t *testing.T) {
  tests := []struct {
    name       string
    scriptName string
  }{
    {"uppercase", "MyScript"},
    {"contains dot", "my.script"},
    {"contains slash", "my/script"},
    {"space in name", "my script"},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      cfg := validConfig()
      cfg.Tools = []Tool{{
        Id:         "test-tool",
        Name:       "Test",
        Category:   "tool",
        Script:     tt.scriptName,
        ScriptType: "python",
      }}

      err := validateConfig(cfg)
      if err == nil {
        t.Fatalf("validateConfig() expected error for script name %q, got nil", tt.scriptName)
      }
    })
  }
}

// TestInvalidScriptType verifies that unsupported script types are rejected.
// Empty script type is allowed by the validator (it only checks non-empty values).
func TestInvalidScriptType(t *testing.T) {
  tests := []struct {
  name       string
  scriptType string
  }{
    {"ruby", "ruby"},
    {"rust", "rust"},
    {"javascript", "javascript"},
    {"sh", "sh"},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      cfg := validConfig()
      cfg.Tools = []Tool{{
        Id:         "test-tool",
        Name:       "Test",
        Category:   "tool",
        Script:     "valid-script",
        ScriptType: tt.scriptType,
      }}

      err := validateConfig(cfg)
      if err == nil {
        t.Fatalf("validateConfig() expected error for script type %q, got nil", tt.scriptType)
      }
    })
  }
}

// TestValidScriptTypes verifies that the supported script types (go, python)
// are accepted.
func TestValidScriptTypes(t *testing.T) {
  types := []string{"go", "python"}
  for _, st := range types {
    t.Run(st, func(t *testing.T) {
      cfg := validConfig()
      cfg.Tools = []Tool{{
        Id:         "test-tool",
        Name:       "Test",
        Category:   "tool",
        Script:     "valid-script",
        ScriptType: st,
      }}

      err := validateConfig(cfg)
      if err != nil {
        t.Fatalf("validateConfig() unexpected error for script type %q: %v", st, err)
      }
    })
  }
}

// TestUnknownCategory verifies that referencing a non-existent category ID
// in a tool is rejected.
func TestUnknownCategory(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{{
    Id:       "test-tool",
    Name:     "Test",
    Category: "nonexistent-category",
    Script:   "valid-script",
  }}

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for unknown category, got nil")
  }
  if err.Error() != "未知的分类: nonexistent-category" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestEmptyParamKeyFailsValidation verifies that a tool parameter with an
// empty key is rejected.
func TestEmptyParamKeyFailsValidation(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{{
    Id:       "test-tool",
    Name:     "Test",
    Category: "tool",
    Params: []Param{
      {Key: "", Label: "Empty key"},
    },
  }}

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error for empty param key, got nil")
  }
  if err.Error() != "参数 key 不能为空" {
    t.Errorf("unexpected error message: %v", err)
  }
}

// TestMultipleTools validates a config with several tools.
func TestMultipleTools(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{
    {Id: "tool-one", Name: "One", Category: "tool"},
    {Id: "tool-two", Name: "Two", Category: "tool"},
    {Id: "tool-three", Name: "Three", Category: "tool"},
  }

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error for multiple tools: %v", err)
  }
}

// TestNoCategoriesIsValid tests that a config with no categories is still
// valid (categories are optional in the manifest).
func TestNoCategoriesIsValid(t *testing.T) {
  cfg := &Config{
    Version: "1.0",
    Tools:   []Tool{},
  }

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error when no categories defined: %v", err)
  }
}

// TestNoToolsIsValid tests that a config with no tools is valid.
func TestNoToolsIsValid(t *testing.T) {
  cfg := &Config{
    Version:    "1.0",
    Categories: []Category{{Id: "cat", Name: "Cat"}},
    Tools:      []Tool{},
  }

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error when no tools defined: %v", err)
  }
}

// ---------------------------------------------------------------------------
// Sensitive / edge-case key detection
// ---------------------------------------------------------------------------

// TestIDPatternSensitiveCharacters verifies that the ID regex rejects keys
// that could be considered "sensitive" or problematic — e.g. IDs containing
// dots, slashes, quotes, or other characters that could cause issues in file
// paths or shell commands.
func TestIDPatternSensitiveCharacters(t *testing.T) {
  sensitive := []struct {
    name string
    id   string
  }{
    {"contains dot", "my.id"},
    {"contains slash", "my/id"},
    {"contains backslash", "my\\id"},
    {"contains quote", "my\"id"},
    {"contains single quote", "my'id"},
    {"contains semicolon", "my;id"},
    {"contains dollar", "my$id"},
    {"contains backtick", "my`id`"},
    {"contains pipe", "my|id"},
    {"contains angle bracket", "my<id>"},
    {"contains curly brace", "my{id}"},
    {"contains parens", "my(id)"},
  }

  for _, tt := range sensitive {
    t.Run(tt.name, func(t *testing.T) {
      cfg := validConfig()
      cfg.Tools = []Tool{{
        Id:   tt.id,
        Name: "Test",
      }}

      err := validateConfig(cfg)
      if err == nil {
        t.Errorf("validateConfig() expected error for sensitive ID %q, got nil", tt.id)
      }
    })
  }
}

// TestCategoryEmptyNameIsAllowed verifies that a category with an empty name
// is still valid (the validation only checks ID, not Name).
func TestCategoryEmptyNameIsAllowed(t *testing.T) {
  cfg := validConfig()
  // Replace categories and clear tools so they don't reference old categories.
  cfg.Categories = []Category{
    {Id: "empty-name", Name: ""},
  }
  cfg.Tools = nil

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error for category with empty name: %v", err)
  }
}

// TestToolWithEmptyScriptNameIsAllowed verifies that a tool with an empty
// script is valid (script is optional).
func TestToolWithEmptyScriptNameIsAllowed(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{{
    Id:   "scriptless-tool",
    Name: "No Script",
  }}

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error for tool without script: %v", err)
  }
}

// TestToolWithEmptyCategoryIsAllowed verifies that a tool without a category
// is valid (category is optional for a tool).
func TestToolWithEmptyCategoryIsAllowed(t *testing.T) {
  cfg := validConfig()
  cfg.Tools = []Tool{{
    Id:   "categoryless-tool",
    Name: "No Category",
  }}

  err := validateConfig(cfg)
  if err != nil {
    t.Fatalf("validateConfig() unexpected error for tool without category: %v", err)
  }
}

// TestMultipleErrors — validation stops at the first error, so we verify
// the first rule checked catches the problem.
func TestMultipleErrors(t *testing.T) {
  cfg := &Config{
    Version: "",          // first error
    Categories: []Category{
      {Id: "TOOL", Name: "Invalid case"}, // second error (but never reached)
    },
  }

  err := validateConfig(cfg)
  if err == nil {
    t.Fatal("validateConfig() expected error, got nil")
  }
  // The first error should be about the missing version.
  if err.Error() != "配置缺少 version 字段" {
    t.Errorf("expected version error first, got: %v", err)
  }
}
