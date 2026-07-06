package utils

import (
	"os"
	"path/filepath"
	"testing"
)

// ── DefaultConfig ──────────────────────────────────────────────────────────────

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Provider != "bigpickle" {
		t.Errorf("Provider = %q, want bigpickle", cfg.Provider)
	}
	if cfg.BaseURL != "https://opencode.ai/zen/v1" {
		t.Errorf("BaseURL = %q unexpected", cfg.BaseURL)
	}
	if cfg.Model != "big-pickle" {
		t.Errorf("Model = %q, want big-pickle", cfg.Model)
	}
	if cfg.MaxTokens != 2000 {
		t.Errorf("MaxTokens = %d, want 2000", cfg.MaxTokens)
	}
	if cfg.SafeMode != "ask" {
		t.Errorf("SafeMode = %q, want ask", cfg.SafeMode)
	}
	if cfg.AutoRun {
		t.Error("AutoRun should be false by default")
	}
}

// ── MaskAPIKey ─────────────────────────────────────────────────────────────────

func TestMaskAPIKey(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"", "***"},
		{"short", "***"},
		{"sk-abc123456789", "sk-abc***"},
		{"ANTHROPIC_KEY_XXXXXXXXXXXX", "ANTHRO***"},
	}
	for _, tc := range cases {
		got := MaskAPIKey(tc.input)
		if got != tc.want {
			t.Errorf("MaskAPIKey(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// ── applyProviderDefaults ──────────────────────────────────────────────────────

func TestApplyProviderDefaults_Mistral(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = "mistral"
	cfg.Model = ""
	applyProviderDefaults(cfg)

	if cfg.BaseURL != "https://api.mistral.ai/v1" {
		t.Errorf("Mistral BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Model != "codestral-latest" {
		t.Errorf("Mistral Model = %q, want codestral-latest", cfg.Model)
	}
}

func TestApplyProviderDefaults_Anthropic(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = "anthropic"
	cfg.Model = ""
	applyProviderDefaults(cfg)

	if cfg.BaseURL != "https://api.anthropic.com/v1" {
		t.Errorf("Anthropic BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Model == "" {
		t.Error("Anthropic model should have a default")
	}
}

func TestApplyProviderDefaults_Groq(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = "groq"
	cfg.Model = ""
	applyProviderDefaults(cfg)

	if cfg.BaseURL != "https://api.groq.com/openai/v1" {
		t.Errorf("Groq BaseURL = %q", cfg.BaseURL)
	}
}

func TestApplyProviderDefaults_OllamaTag(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = ""
	cfg.Model = "qwen2.5:14b" // colon → Ollama
	applyProviderDefaults(cfg)

	if cfg.Provider != "ollama" {
		t.Errorf("expected provider=ollama for model with colon, got %q", cfg.Provider)
	}
}

func TestApplyProviderDefaults_OpenRouterSlash(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = ""
	cfg.Model = "anthropic/claude-3.5-sonnet" // slash → OpenRouter
	applyProviderDefaults(cfg)

	if cfg.Provider != "openrouter" {
		t.Errorf("expected provider=openrouter for slash model, got %q", cfg.Provider)
	}
}

// ── YAML loading ───────────────────────────────────────────────────────────────

func TestLoadYAMLFile_Basic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	yaml := `
provider: mistral
model: codestral-latest
api_key: test-key-abc
max_tokens: 4096
safe_mode: "off"
`
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	if err := loadYAMLFile(path, cfg); err != nil {
		t.Fatalf("loadYAMLFile error: %v", err)
	}

	if cfg.Provider != "mistral" {
		t.Errorf("Provider = %q", cfg.Provider)
	}
	if cfg.Model != "codestral-latest" {
		t.Errorf("Model = %q", cfg.Model)
	}
	if cfg.APIKey != "test-key-abc" {
		t.Errorf("APIKey = %q", cfg.APIKey)
	}
	if cfg.MaxTokens != 4096 {
		t.Errorf("MaxTokens = %d", cfg.MaxTokens)
	}
	if cfg.SafeMode != "off" {
		t.Errorf("SafeMode = %q", cfg.SafeMode)
	}
}

func TestLoadYAMLFile_LegacySafeModeBool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	// Old format: safe_mode as boolean
	if err := os.WriteFile(path, []byte("safe_mode: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	if err := loadYAMLFile(path, cfg); err != nil {
		t.Fatalf("loadYAMLFile error: %v", err)
	}
	if cfg.SafeMode != "ask" {
		t.Errorf("bool safe_mode=true should become 'ask', got %q", cfg.SafeMode)
	}
}

func TestLoadYAMLFile_LegacySafeModeOff(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	if err := os.WriteFile(path, []byte("safe_mode: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	if err := loadYAMLFile(path, cfg); err != nil {
		t.Fatalf("loadYAMLFile error: %v", err)
	}
	if cfg.SafeMode != "off" {
		t.Errorf("bool safe_mode=false should become 'off', got %q", cfg.SafeMode)
	}
}

func TestLoadYAMLFile_LegacyOpenCodeURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	yaml := "opencode_api_url: https://custom.example.com/v1\n"
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	if err := loadYAMLFile(path, cfg); err != nil {
		t.Fatalf("loadYAMLFile error: %v", err)
	}
	if cfg.BaseURL != "https://custom.example.com/v1" {
		t.Errorf("legacy opencode_api_url not mapped to BaseURL: got %q", cfg.BaseURL)
	}
}

func TestLoadYAMLFile_MissingFile(t *testing.T) {
	cfg := DefaultConfig()
	err := loadYAMLFile("/tmp/nonexistent_gointerpreter_xyz.yaml", cfg)
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

// ── Env var overrides ─────────────────────────────────────────────────────────

func TestLoadEnvVars_ModelOverride(t *testing.T) {
	t.Setenv("MODEL", "custom-model-xyz")
	cfg := DefaultConfig()
	loadEnvVars(cfg)
	if cfg.Model != "custom-model-xyz" {
		t.Errorf("MODEL env not applied: got %q", cfg.Model)
	}
}

func TestLoadEnvVars_AnthropicKeyDetectsProvider(t *testing.T) {
	// Set ANTHROPIC_API_KEY but provider is bigpickle — der Key darf NICHT
	// uebernommen werden, weil er nicht zum Provider passt.
	for _, k := range []string{"OPENCODE_API_KEY"} {
		t.Setenv(k, "")
	}
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test123")

	cfg := DefaultConfig() // provider = "bigpickle"
	loadEnvVars(cfg)
	if cfg.APIKey != "" {
		t.Errorf("bigpickle sollte keinen fremden ANTHROPIC_API_KEY uebernehmen, got %q", cfg.APIKey)
	}
	if cfg.Provider != "bigpickle" {
		t.Errorf("Provider sollte bigpickle bleiben, got %q", cfg.Provider)
	}
}

func TestLoadEnvVars_AnthropicKeySetsProviderWhenMatching(t *testing.T) {
	// Mit provider=anthropic muss ANTHROPIC_API_KEY uebernommen werden.
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test123")

	cfg := DefaultConfig()
	cfg.Provider = "anthropic"
	loadEnvVars(cfg)
	if cfg.APIKey != "sk-ant-test123" {
		t.Errorf("anthropic+ANTHROPIC_API_KEY sollte Key setzen, got %q", cfg.APIKey)
	}
}

func TestLoadEnvVars_VerboseFlag(t *testing.T) {
	t.Setenv("VERBOSE", "true")
	cfg := DefaultConfig()
	loadEnvVars(cfg)
	if !cfg.Verbose {
		t.Error("VERBOSE=true should set cfg.Verbose=true")
	}
}
