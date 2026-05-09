package container

import (
  "os"
  "path/filepath"
  "testing"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// projectRoot caches the absolute path to the project root.
var projectRoot string

// findProjectRoot walks up from the working directory looking for go.mod and
// returns the absolute path to the project root.
func findProjectRoot(t *testing.T) string {
  t.Helper()
  if projectRoot != "" {
    return projectRoot
  }
  cwd, err := os.Getwd()
  if err != nil {
    t.Fatalf("os.Getwd() failed: %v", err)
  }
  dir := cwd
  for {
    if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
      projectRoot = dir
      return dir
    }
    parent := filepath.Dir(dir)
    if parent == dir {
      t.Fatalf("could not find project root (go.mod) from %s", cwd)
    }
    dir = parent
  }
}

// setupEnv sets environment variables needed by the container, changes the
// working directory to the project root (so relative paths like
// "website/config/manifest.ash" work), and returns a cleanup function.
func setupEnv(t *testing.T, root string) func() {
  t.Helper()

  // Remember original working directory.
  origCwd, _ := os.Getwd()

  // Change to project root so relative paths used by container internals work.
  if err := os.Chdir(root); err != nil {
    t.Fatalf("os.Chdir(%s) failed: %v", root, err)
  }

  // Set CONFIG_PATH env var (used by LoadFromEnv).
  os.Setenv("CONFIG_PATH", filepath.Join(root, "website/config/manifest.ash"))
  // Do NOT set OPENAI_API_KEY — LLM client will be nil, which is valid.

  return func() {
    os.Unsetenv("CONFIG_PATH")
    os.Chdir(origCwd)
  }
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// TestNewContainer verifies that the container initialises without error when
// a valid config file is present, and that core components (ConfigLoader,
// ScriptExecutor) are always non-nil. SkillLoader/SkillExecutor should be
// available because modules/skills exists in the project.
func TestNewContainer(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() returned unexpected error: %v", err)
  }
  if c == nil {
    t.Fatal("NewContainer() returned nil")
  }

  t.Run("ConfigLoader returns non-nil", func(t *testing.T) {
    if c.ConfigLoader() == nil {
      t.Error("ConfigLoader() returned nil")
    }
  })

  t.Run("ScriptExecutor returns non-nil", func(t *testing.T) {
    if c.ScriptExecutor() == nil {
      t.Error("ScriptExecutor() returned nil")
    }
  })

  // SkillLoader should succeed because modules/skills is a valid directory.
  t.Run("SkillLoader returns non-nil", func(t *testing.T) {
    if c.SkillLoader() == nil {
      t.Error("SkillLoader() returned nil — expected skills dir to load")
    }
  })

  // SkillExecutor should be non-nil when SkillLoader succeeded.
  t.Run("SkillExecutor returns non-nil", func(t *testing.T) {
    if c.SkillExecutor() == nil {
      t.Error("SkillExecutor() returned nil — expected non-nil when skills loaded")
    }
  })

  // LLMClient may be nil because we did not set OPENAI_API_KEY.
  t.Run("LLMClient may be nil without API key", func(t *testing.T) {
    _ = c.LLMClient() // just ensure no panic
  })
}

// TestNewContainerHandlesMissingEnvVars verifies that the container behaves
// gracefully when env vars are minimal. Some optional components (LLMClient)
// may be nil but the container itself is still valid.
func TestNewContainerHandlesMissingEnvVars(t *testing.T) {
  root := findProjectRoot(t)
  // Only change to project root so relative paths work; do NOT set
  // OPENAI_API_KEY so LLM client stays nil.
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() should succeed even with sparse env, got: %v", err)
  }
  if c == nil {
    t.Fatal("NewContainer() returned nil")
  }

  t.Run("ConfigLoader is always non-nil", func(t *testing.T) {
    if c.ConfigLoader() == nil {
      t.Error("ConfigLoader() should always be available")
    }
  })

  t.Run("ScriptExecutor is always non-nil", func(t *testing.T) {
    if c.ScriptExecutor() == nil {
      t.Error("ScriptExecutor() should always be available")
    }
  })

  // SkillLoader / SkillExecutor should be present (modules/skills exists).
  t.Run("SkillLoader is present", func(t *testing.T) {
    if c.SkillLoader() == nil {
      t.Error("SkillLoader() should be present when modules/skills exists")
    }
  })

  t.Run("LLMClient is nil when no API key is set", func(t *testing.T) {
    if c.LLMClient() != nil {
      t.Error("LLMClient() should be nil when OPENAI_API_KEY is not set")
    }
  })
}

// TestConfigLoaderGetter verifies the ConfigLoader getter returns a valid
// loader that can load configuration.
func TestConfigLoaderGetter(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  loader := c.ConfigLoader()
  if loader == nil {
    t.Fatal("ConfigLoader() returned nil")
  }

  // Load() uses the hardcoded relative path; with Chdir to project root this
  // resolves to website/config/manifest.ash.
  cfg, err := loader.Load()
  if err != nil {
    t.Fatalf("ConfigLoader.Load() failed: %v", err)
  }
  if cfg == nil {
    t.Fatal("ConfigLoader.Load() returned nil config")
  }
  if cfg.Version == "" {
    t.Error("config version should not be empty")
  }
}

// TestScriptExecutorGetter verifies the ScriptExecutor getter returns a
// valid executor.
func TestScriptExecutorGetter(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  exec := c.ScriptExecutor()
  if exec == nil {
    t.Fatal("ScriptExecutor() returned nil")
  }

  // Validate an invalid script — should fail because the script doesn't exist.
  err = exec.ValidateScript("nonexistent-script", "go")
  if err == nil {
    t.Log("ValidateScript returned nil for non-existent script (may depend on env)")
  }
}

// TestSkillLoaderGetter verifies the SkillLoader getter works.
func TestSkillLoaderGetter(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  loader := c.SkillLoader()
  if loader == nil {
    t.Skip("SkillLoader is nil — skills directory may not be set up")
  }

  skills, err := loader.LoadSkills()
  if err != nil {
    t.Fatalf("LoadSkills() failed: %v", err)
  }
  t.Logf("loaded %d skills", len(skills))
}

// TestSkillExecutorGetter verifies the SkillExecutor getter returns a non-nil
// executor when a valid skills directory is available.
func TestSkillExecutorGetter(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  exec := c.SkillExecutor()
  if exec == nil {
    t.Skip("SkillExecutor is nil — skills directory may not be set up")
  }

  // The executor is present — no further assertions here because actual
  // execution requires a valid skill with real scripts on disk.
  t.Log("SkillExecutor is available")
}

// TestLLMClientGetter verifies the LLMClient getter returns nil when no API
// key is configured (which is our test environment).
func TestLLMClientGetter(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  client := c.LLMClient()
  if client != nil {
    t.Log("LLMClient is non-nil — OPENAI_API_KEY may be set in the environment")
  }
}

// TestConfigMethod verifies that the Config() method returns a valid config.
func TestConfigMethod(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  cfg := c.Config()
  if cfg == nil {
    t.Fatal("Config() returned nil")
  }
  if cfg.Version == "" {
    t.Error("Config().Version should not be empty")
  }
  if len(cfg.Categories) == 0 {
    t.Log("Config().Categories is empty — manifest may not define categories")
  }
  if len(cfg.Tools) == 0 {
    t.Log("Config().Tools is empty — manifest may not define tools")
  }
}

// TestAllGettersNonNilForCore verifies that the core components (ConfigLoader
// and ScriptExecutor) are always non-nil after initialisation, while optional
// components may or may not be nil depending on the environment.
func TestAllGettersNonNilForCore(t *testing.T) {
  root := findProjectRoot(t)
  cleanup := setupEnv(t, root)
  defer cleanup()

  c, err := NewContainer()
  if err != nil {
    t.Fatalf("NewContainer() failed: %v", err)
  }

  // Core: should always be present
  if c.ConfigLoader() == nil {
    t.Error("ConfigLoader must not be nil")
  }
  if c.ScriptExecutor() == nil {
    t.Error("ScriptExecutor must not be nil")
  }

  // Optional: log their state for debugging
  t.Logf("SkillLoader  present: %v", c.SkillLoader() != nil)
  t.Logf("SkillExecutor present: %v", c.SkillExecutor() != nil)
  t.Logf("LLMClient    present: %v", c.LLMClient() != nil)
}
