package interfaces

import (
  "context"
  "errors"
  "testing"

  "ashen-protocol/website/backend/internal/config"
)

// ---------------------------------------------------------------------------
// Mock implementations — each implements one interface with simple logic
// ---------------------------------------------------------------------------

// mockConfigLoader implements ConfigLoader with predefined return values.
type mockConfigLoader struct{}

func (m *mockConfigLoader) Load() (*config.Config, error) {
  return &config.Config{Version: "1.0"}, nil
}

func (m *mockConfigLoader) LoadFromEnv() (*config.Config, error) {
  return &config.Config{Version: "1.0"}, nil
}

func (m *mockConfigLoader) GetString(key string) string {
  return "mock-value"
}

func (m *mockConfigLoader) GetInt(key string) int {
  return 42
}

func (m *mockConfigLoader) GetBool(key string) bool {
  return true
}

// mockScriptExecutor implements ScriptExecutor with simple logic.
type mockScriptExecutor struct{}

func (m *mockScriptExecutor) Execute(scriptName, scriptType string, params map[string]string) (string, error) {
  return "mock-output", nil
}

func (m *mockScriptExecutor) ValidateScript(scriptName, scriptType string) error {
  if scriptName == "" {
    return errors.New("script name cannot be empty")
  }
  return nil
}

// mockSkillLoader implements SkillLoader with predefined skills.
type mockSkillLoader struct{}

func (m *mockSkillLoader) LoadSkills() ([]Skill, error) {
  return []Skill{
    {Name: "test-skill", Description: "A test skill"},
  }, nil
}

func (m *mockSkillLoader) GetSkill(name string) (*Skill, error) {
  if name == "" {
    return nil, errors.New("skill not found")
  }
  return &Skill{Name: name, Description: "Mocked skill"}, nil
}

func (m *mockSkillLoader) GetSkillsPrompt() (string, error) {
  return "Available skills: test-skill", nil
}

// mockSkillExecutor implements SkillExecutor that always succeeds.
type mockSkillExecutor struct{}

func (m *mockSkillExecutor) Execute(skill *Skill, params map[string]string) (string, error) {
  if skill == nil {
    return "", errors.New("skill is nil")
  }
  return "executed: " + skill.Name, nil
}

// mockLLMClient implements LLMClient for testing ChatCompletion and GetModel.
type mockLLMClient struct{}

func (m *mockLLMClient) ChatCompletion(ctx context.Context, messages []Message) (*ChatResponse, error) {
  if ctx == nil {
    return nil, errors.New("context is nil")
  }
  return &ChatResponse{
    ID:      "mock-id",
    Object:  "chat.completion",
    Created: 1234567890,
    Model:   "mock-model",
    Choices: []Choice{
      {Message: Message{Role: "assistant", Content: "Hello from mock"}},
    },
    Usage: Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
  }, nil
}

func (m *mockLLMClient) GetModel() string {
  return "mock-model"
}

// ---------------------------------------------------------------------------
// Compile-time interface compliance checks
// ---------------------------------------------------------------------------

// These assignments verify at compile time that our mocks satisfy the interfaces.
var (
  _ ConfigLoader    = (*mockConfigLoader)(nil)
  _ ScriptExecutor  = (*mockScriptExecutor)(nil)
  _ SkillLoader     = (*mockSkillLoader)(nil)
  _ SkillExecutor   = (*mockSkillExecutor)(nil)
  _ LLMClient       = (*mockLLMClient)(nil)
)

// ---------------------------------------------------------------------------
// Tests: ConfigLoader interface
// ---------------------------------------------------------------------------

// TestConfigLoaderInterface verifies that mockConfigLoader satisfies the
// ConfigLoader contract and all methods return expected values.
func TestConfigLoaderInterface(t *testing.T) {
  t.Run("Load returns config without error", func(t *testing.T) {
    var loader ConfigLoader = &mockConfigLoader{}
    cfg, err := loader.Load()
    if err != nil {
      t.Fatalf("Load() returned error: %v", err)
    }
    if cfg == nil {
      t.Fatal("Load() returned nil config")
    }
    if cfg.Version != "1.0" {
      t.Errorf("expected version 1.0, got %s", cfg.Version)
    }
  })

  t.Run("LoadFromEnv returns config without error", func(t *testing.T) {
    var loader ConfigLoader = &mockConfigLoader{}
    cfg, err := loader.LoadFromEnv()
    if err != nil {
      t.Fatalf("LoadFromEnv() returned error: %v", err)
    }
    if cfg == nil {
      t.Fatal("LoadFromEnv() returned nil config")
    }
  })

  t.Run("GetString returns expected value", func(t *testing.T) {
    var loader ConfigLoader = &mockConfigLoader{}
    if got := loader.GetString("any-key"); got != "mock-value" {
      t.Errorf("GetString() = %q, want %q", got, "mock-value")
    }
  })

  t.Run("GetInt returns expected value", func(t *testing.T) {
    var loader ConfigLoader = &mockConfigLoader{}
    if got := loader.GetInt("any-key"); got != 42 {
      t.Errorf("GetInt() = %d, want %d", got, 42)
    }
  })

  t.Run("GetBool returns expected value", func(t *testing.T) {
    var loader ConfigLoader = &mockConfigLoader{}
    if got := loader.GetBool("any-key"); got != true {
      t.Errorf("GetBool() = %v, want %v", got, true)
    }
  })
}

// ---------------------------------------------------------------------------
// Tests: ScriptExecutor interface
// ---------------------------------------------------------------------------

// TestScriptExecutorInterface verifies that mockScriptExecutor satisfies the
// ScriptExecutor contract.
func TestScriptExecutorInterface(t *testing.T) {
  t.Run("Execute returns output without error", func(t *testing.T) {
    var exec ScriptExecutor = &mockScriptExecutor{}
    out, err := exec.Execute("test.sh", "bash", map[string]string{"arg": "val"})
    if err != nil {
      t.Fatalf("Execute() returned error: %v", err)
    }
    if out != "mock-output" {
      t.Errorf("Execute() = %q, want %q", out, "mock-output")
    }
  })

  t.Run("ValidateScript passes for valid script", func(t *testing.T) {
    var exec ScriptExecutor = &mockScriptExecutor{}
    if err := exec.ValidateScript("valid", "python"); err != nil {
      t.Errorf("ValidateScript() unexpected error: %v", err)
    }
  })

  t.Run("ValidateScript fails for empty name", func(t *testing.T) {
    var exec ScriptExecutor = &mockScriptExecutor{}
    if err := exec.ValidateScript("", "python"); err == nil {
      t.Error("ValidateScript() expected error for empty name, got nil")
    }
  })
}

// ---------------------------------------------------------------------------
// Tests: SkillLoader interface
// ---------------------------------------------------------------------------

// TestSkillLoaderInterface verifies that mockSkillLoader satisfies the
// SkillLoader contract.
func TestSkillLoaderInterface(t *testing.T) {
  t.Run("LoadSkills returns skills without error", func(t *testing.T) {
    var loader SkillLoader = &mockSkillLoader{}
    skills, err := loader.LoadSkills()
    if err != nil {
      t.Fatalf("LoadSkills() returned error: %v", err)
    }
    if len(skills) == 0 {
      t.Fatal("LoadSkills() returned empty slice")
    }
    if skills[0].Name != "test-skill" {
      t.Errorf("expected skill name %q, got %q", "test-skill", skills[0].Name)
    }
  })

  t.Run("GetSkill returns skill for valid name", func(t *testing.T) {
    var loader SkillLoader = &mockSkillLoader{}
    skill, err := loader.GetSkill("my-skill")
    if err != nil {
      t.Fatalf("GetSkill() returned error: %v", err)
    }
    if skill == nil {
      t.Fatal("GetSkill() returned nil")
    }
    if skill.Name != "my-skill" {
      t.Errorf("expected skill name %q, got %q", "my-skill", skill.Name)
    }
  })

  t.Run("GetSkill returns error for empty name", func(t *testing.T) {
    var loader SkillLoader = &mockSkillLoader{}
    _, err := loader.GetSkill("")
    if err == nil {
      t.Error("GetSkill() expected error for empty name, got nil")
    }
  })

  t.Run("GetSkillsPrompt returns prompt without error", func(t *testing.T) {
    var loader SkillLoader = &mockSkillLoader{}
    prompt, err := loader.GetSkillsPrompt()
    if err != nil {
      t.Fatalf("GetSkillsPrompt() returned error: %v", err)
    }
    if prompt == "" {
      t.Error("GetSkillsPrompt() returned empty string")
    }
  })
}

// ---------------------------------------------------------------------------
// Tests: SkillExecutor interface
// ---------------------------------------------------------------------------

// TestSkillExecutorInterface verifies that mockSkillExecutor satisfies the
// SkillExecutor contract.
func TestSkillExecutorInterface(t *testing.T) {
  t.Run("Execute runs skill and returns output", func(t *testing.T) {
    var exec SkillExecutor = &mockSkillExecutor{}
    skill := &Skill{Name: "hello-world", Description: "A greeting skill"}
    out, err := exec.Execute(skill, map[string]string{"name": "world"})
    if err != nil {
      t.Fatalf("Execute() returned error: %v", err)
    }
    if out != "executed: hello-world" {
      t.Errorf("Execute() = %q, want %q", out, "executed: hello-world")
    }
  })

  t.Run("Execute returns error for nil skill", func(t *testing.T) {
    var exec SkillExecutor = &mockSkillExecutor{}
    _, err := exec.Execute(nil, nil)
    if err == nil {
      t.Error("Execute() expected error for nil skill, got nil")
    }
  })
}

// ---------------------------------------------------------------------------
// Tests: LLMClient interface
// ---------------------------------------------------------------------------

// TestLLMClientInterface verifies that mockLLMClient satisfies the LLMClient
// contract.
func TestLLMClientInterface(t *testing.T) {
  ctx := context.Background()

  t.Run("ChatCompletion returns response without error", func(t *testing.T) {
    var client LLMClient = &mockLLMClient{}
    resp, err := client.ChatCompletion(ctx, []Message{
      {Role: "user", Content: "Hello"},
    })
    if err != nil {
      t.Fatalf("ChatCompletion() returned error: %v", err)
    }
    if resp == nil {
      t.Fatal("ChatCompletion() returned nil response")
    }
    if resp.ID != "mock-id" {
      t.Errorf("expected ID %q, got %q", "mock-id", resp.ID)
    }
    if resp.Model != "mock-model" {
      t.Errorf("expected Model %q, got %q", "mock-model", resp.Model)
    }
    if len(resp.Choices) != 1 {
      t.Fatalf("expected 1 choice, got %d", len(resp.Choices))
    }
    if resp.Choices[0].Message.Content != "Hello from mock" {
      t.Errorf("expected content %q, got %q", "Hello from mock", resp.Choices[0].Message.Content)
    }
    if resp.Usage.TotalTokens != 15 {
      t.Errorf("expected TotalTokens %d, got %d", 15, resp.Usage.TotalTokens)
    }
  })

  t.Run("ChatCompletion handles empty messages", func(t *testing.T) {
    var client LLMClient = &mockLLMClient{}
    resp, err := client.ChatCompletion(ctx, []Message{})
    if err != nil {
      t.Fatalf("ChatCompletion() returned error: %v", err)
    }
    if resp == nil {
      t.Fatal("ChatCompletion() returned nil response")
    }
  })

  t.Run("GetModel returns model name", func(t *testing.T) {
    var client LLMClient = &mockLLMClient{}
    if got := client.GetModel(); got != "mock-model" {
      t.Errorf("GetModel() = %q, want %q", got, "mock-model")
    }
  })
}

// ---------------------------------------------------------------------------
// Tests: Struct creation and usage
// ---------------------------------------------------------------------------

// TestSkillStruct verifies creation and field access of Skill and SkillParam.
func TestSkillStruct(t *testing.T) {
  t.Run("Skill can be created with all fields", func(t *testing.T) {
    skill := Skill{
      Name:        "test-skill",
      Description: "A skill for testing",
      Entry:       "scripts/main.py",
      Runtime:     "python3",
      ArgsStyle:   "named",
      Params: []SkillParam{
        {Name: "input", Description: "Input data", Required: true},
        {Name: "verbose", Description: "Verbose output", Required: false},
      },
      Context: "This is a test skill.",
    }

    if skill.Name != "test-skill" {
      t.Errorf("Name = %q", skill.Name)
    }
    if skill.Description != "A skill for testing" {
      t.Errorf("Description = %q", skill.Description)
    }
    if skill.Entry != "scripts/main.py" {
      t.Errorf("Entry = %q", skill.Entry)
    }
    if skill.Runtime != "python3" {
      t.Errorf("Runtime = %q", skill.Runtime)
    }
    if skill.ArgsStyle != "named" {
      t.Errorf("ArgsStyle = %q", skill.ArgsStyle)
    }
    if len(skill.Params) != 2 {
      t.Fatalf("expected 2 params, got %d", len(skill.Params))
    }
    if skill.Params[0].Required != true {
      t.Error("first param should be required")
    }
    if skill.Params[1].Required != false {
      t.Error("second param should not be required")
    }
    if skill.Context != "This is a test skill." {
      t.Errorf("Context = %q", skill.Context)
    }
  })

  t.Run("SkillParam can be created with all fields", func(t *testing.T) {
    param := SkillParam{
      Name:        "user-id",
      Description: "The user's unique identifier",
      Required:    true,
    }
    if param.Name != "user-id" {
      t.Errorf("Name = %q", param.Name)
    }
    if param.Description != "The user's unique identifier" {
      t.Errorf("Description = %q", param.Description)
    }
    if param.Required != true {
      t.Error("Required should be true")
    }
  })

  t.Run("Skill can have empty optional fields", func(t *testing.T) {
    skill := Skill{Name: "minimal"}
    if skill.Description != "" {
      t.Error("expected empty Description")
    }
    if skill.Params != nil {
      t.Error("expected nil Params")
    }
  })
}

// TestMessageStruct verifies creation of Message and ChatResponse structs.
func TestMessageStruct(t *testing.T) {
  t.Run("Message can be created with role and content", func(t *testing.T) {
    msg := Message{Role: "user", Content: "Hello, world!"}
    if msg.Role != "user" {
      t.Errorf("Role = %q", msg.Role)
    }
    if msg.Content != "Hello, world!" {
      t.Errorf("Content = %q", msg.Content)
    }
  })

  t.Run("ChatResponse can be fully constructed", func(t *testing.T) {
    resp := &ChatResponse{
      ID:      "chatcmpl-abc123",
      Object:  "chat.completion",
      Created: 1715000000,
      Model:   "gpt-4",
      Choices: []Choice{
        {
          Message: Message{
            Role:    "assistant",
            Content: "Sure, I can help with that!",
          },
        },
        {
          Message: Message{
            Role:    "assistant",
            Content: "Here is another option.",
          },
        },
      },
      Usage: Usage{
        PromptTokens:     50,
        CompletionTokens: 30,
        TotalTokens:      80,
      },
    }

    if resp.ID != "chatcmpl-abc123" {
      t.Errorf("ID = %q", resp.ID)
    }
    if len(resp.Choices) != 2 {
      t.Fatalf("expected 2 choices, got %d", len(resp.Choices))
    }
    if resp.Choices[0].Message.Role != "assistant" {
      t.Errorf("Choice[0].Role = %q", resp.Choices[0].Message.Role)
    }
    if resp.Usage.PromptTokens != 50 {
      t.Errorf("PromptTokens = %d", resp.Usage.PromptTokens)
    }
    if resp.Usage.CompletionTokens != 30 {
      t.Errorf("CompletionTokens = %d", resp.Usage.CompletionTokens)
    }
    if resp.Usage.TotalTokens != 80 {
      t.Errorf("TotalTokens = %d", resp.Usage.TotalTokens)
    }
  })

  t.Run("ChatResponse can have zero choices", func(t *testing.T) {
    resp := &ChatResponse{
      ID:      "empty",
      Object:  "chat.completion",
      Created: 0,
      Model:   "mock",
      Choices: []Choice{},
    }
    if len(resp.Choices) != 0 {
      t.Errorf("expected 0 choices, got %d", len(resp.Choices))
    }
  })

  t.Run("Message empty values", func(t *testing.T) {
    msg := Message{}
    if msg.Role != "" {
      t.Errorf("expected empty Role")
    }
    if msg.Content != "" {
      t.Errorf("expected empty Content")
    }
  })
}

// TestSkillMatchStruct verifies the SkillMatch struct works as expected.
func TestSkillMatchStruct(t *testing.T) {
  t.Run("SkillMatch with params", func(t *testing.T) {
    sm := SkillMatch{
      Skill: "test-skill",
      Params: map[string]string{
        "key1": "val1",
        "key2": "val2",
      },
    }
    if sm.Skill != "test-skill" {
      t.Errorf("Skill = %q", sm.Skill)
    }
    if len(sm.Params) != 2 {
      t.Fatalf("expected 2 params, got %d", len(sm.Params))
    }
    if sm.Params["key1"] != "val1" {
      t.Errorf("Params[key1] = %q", sm.Params["key1"])
    }
  })

  t.Run("SkillMatch with nil params", func(t *testing.T) {
    sm := SkillMatch{Skill: "no-params"}
    if sm.Params != nil {
      t.Error("expected nil Params")
    }
  })
}
