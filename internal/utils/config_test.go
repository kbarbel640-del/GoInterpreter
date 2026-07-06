package utils

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// clearProviderEnv unsets all provider-related env vars used by the config loader.
func clearProviderEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"PROVIDER", "BASE_URL", "OPENCODE_API_URL", "MODEL",
		"OPENCODE_API_KEY", "OPENCODE_MODEL",
		"MISTRAL_API_KEY", "MISTRAL_MODEL", "MISTRAL_API_URL",
		"OPENROUTER_API_KEY", "OPENROUTER_MODEL", "OPENROUTER_API_URL",
		"GROQ_API_KEY", "GROQ_MODEL", "GROQ_API_URL",
		"NVIDIA_API_KEY", "NVIDIA_MODEL", "NVIDIA_API_URL",
		"TOGETHER_API_KEY", "TOGETHER_MODEL", "TOGETHER_API_URL",
		"CEREBRAS_API_KEY", "CEREBRAS_MODEL", "CEREBRAS_API_URL",
		"OPENCODE_GO_API_KEY", "OPENCODE_GO_MODEL", "OPENCODE_GO_API_URL",
		"OPENAI_API_KEY", "OPENAI_MODEL", "OPENAI_API_URL",
		"DEEPSEEK_API_KEY", "DEEPSEEK_MODEL", "DEEPSEEK_API_URL",
		"MOONSHOT_API_KEY", "MOONSHOT_MODEL", "MOONSHOT_API_URL",
		"ANTHROPIC_API_KEY", "ANTHROPIC_MODEL", "ANTHROPIC_API_URL",
		"OLLAMA_MODEL", "OLLAMA_API_URL",
	}
	for _, k := range keys {
		t.Setenv(k, "")
	}
}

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
	ApplyProviderDefaults(cfg)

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
	ApplyProviderDefaults(cfg)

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
	ApplyProviderDefaults(cfg)

	if cfg.BaseURL != "https://api.groq.com/openai/v1" {
		t.Errorf("Groq BaseURL = %q", cfg.BaseURL)
	}
}

func TestApplyProviderDefaults_OllamaTag(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = ""
	cfg.Model = "qwen2.5:14b" // colon → Ollama
	ApplyProviderDefaults(cfg)

	if cfg.Provider != "ollama" {
		t.Errorf("expected provider=ollama for model with colon, got %q", cfg.Provider)
	}
}

func TestApplyProviderDefaults_OpenRouterSlash(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = ""
	cfg.Model = "anthropic/claude-3.5-sonnet" // slash → OpenRouter
	ApplyProviderDefaults(cfg)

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
	if _, err := loadYAMLFile(path, cfg); err != nil {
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
	if _, err := loadYAMLFile(path, cfg); err != nil {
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
	if _, err := loadYAMLFile(path, cfg); err != nil {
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
	if _, err := loadYAMLFile(path, cfg); err != nil {
		t.Fatalf("loadYAMLFile error: %v", err)
	}
	if cfg.BaseURL != "https://custom.example.com/v1" {
		t.Errorf("legacy opencode_api_url not mapped to BaseURL: got %q", cfg.BaseURL)
	}
}

func TestLoadYAMLFile_MissingFile(t *testing.T) {
	cfg := DefaultConfig()
	_, err := loadYAMLFile("/tmp/nonexistent_gointerpreter_xyz.yaml", cfg)
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

// ── Env var overrides ─────────────────────────────────────────────────────────

func TestLoadEnvVars_ModelOverride(t *testing.T) {
	t.Setenv("MODEL", "custom-model-xyz")
	cfg := DefaultConfig()
	loadEnvVars(cfg, false)
	if cfg.Model != "custom-model-xyz" {
		t.Errorf("MODEL env not applied: got %q", cfg.Model)
	}
}

func TestLoadEnvVars_AnthropicKeyDetectsProvider(t *testing.T) {
	// Set ANTHROPIC_API_KEY but provider is bigpickle — der Key darf NICHT
	// uebernommen werden, weil er nicht zum Provider passt.
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test123")

	cfg := DefaultConfig() // provider = "bigpickle", explicitly pinned in this test
	loadEnvVars(cfg, true)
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
	loadEnvVars(cfg, true)
	if cfg.APIKey != "sk-ant-test123" {
		t.Errorf("anthropic+ANTHROPIC_API_KEY sollte Key setzen, got %q", cfg.APIKey)
	}
}

func TestLoadEnvVars_VerboseFlag(t *testing.T) {
	t.Setenv("VERBOSE", "true")
	cfg := DefaultConfig()
	loadEnvVars(cfg, false)
	if !cfg.Verbose {
		t.Error("VERBOSE=true should set cfg.Verbose=true")
	}
}

// ── Model-based provider detection ────────────────────────────────────────────

func TestDetectProviderFromModel(t *testing.T) {
	cases := []struct {
		model string
		want  string
	}{
		{"big-pickle", "bigpickle"},
		{"codestral-latest", "mistral"},
		{"mistral-large-latest", "mistral"},
		{"claude-3.5-sonnet", "anthropic"},
		{"gpt-4o", "openai"},
		{"o3-mini", "openai"},
		{"deepseek-chat", "deepseek"},
		{"kimi-k2.5", "kimi"},
		{"moonshot-v1-8k", "kimi"},
		{"qwen2.5-coder:14b", "ollama"},
		{"meta/llama-3.3-70b-instruct", "nvidia"},
		{"anthropic/claude-3.5-sonnet", "openrouter"},
		{"unknown-model", ""},
	}
	for _, tc := range cases {
		got := DetectProviderFromModel(tc.model)
		if got != tc.want {
			t.Errorf("DetectProviderFromModel(%q) = %q, want %q", tc.model, got, tc.want)
		}
	}
}

func TestSwitchModel_ChangesProviderAndBaseURL(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = "mistral"
	cfg.BaseURL = "https://api.mistral.ai/v1"
	cfg.Model = "codestral-latest"
	SwitchModel(cfg, "big-pickle")

	if cfg.Provider != "bigpickle" {
		t.Errorf("expected provider=bigpickle, got %q", cfg.Provider)
	}
	// An explicit BaseURL set by the user is preserved.
	if cfg.BaseURL != "https://api.mistral.ai/v1" {
		t.Errorf("expected explicit BaseURL to be preserved, got %q", cfg.BaseURL)
	}
	if cfg.Model != "big-pickle" {
		t.Errorf("expected model=big-pickle, got %q", cfg.Model)
	}
}

func TestSwitchModel_SetsDefaultBaseURL(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = "mistral"
	cfg.BaseURL = bigPickleDefaultURL
	cfg.Model = "codestral-latest"
	SwitchModel(cfg, "big-pickle")

	if cfg.BaseURL != bigPickleDefaultURL {
		t.Errorf("expected BaseURL=%s, got %q", bigPickleDefaultURL, cfg.BaseURL)
	}
}

func TestApplyProviderDefaults_KnownModelKeepsExplicitBaseURL(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Provider = ""
	cfg.BaseURL = "https://custom.example.com/v1"
	cfg.Model = "codestral-latest"
	ApplyProviderDefaults(cfg)

	if cfg.Provider != "mistral" {
		t.Errorf("expected provider=mistral, got %q", cfg.Provider)
	}
	if cfg.BaseURL != "https://custom.example.com/v1" {
		t.Errorf("custom BaseURL should be preserved, got %q", cfg.BaseURL)
	}
}

// ── Env var provider detection ────────────────────────────────────────────────

func TestLoadEnvVars_ProviderDetectedFromAPIKey(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test123")

	cfg := DefaultConfig()
	loadEnvVars(cfg, false)
	if cfg.Provider != "anthropic" {
		t.Errorf("expected provider=anthropic from ANTHROPIC_API_KEY, got %q", cfg.Provider)
	}
	if cfg.APIKey != "sk-ant-test123" {
		t.Errorf("expected API key set, got %q", cfg.APIKey)
	}
}

func TestLoadEnvVars_ProviderDetectedFromModelEnv(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("MISTRAL_MODEL", "codestral-latest")

	cfg := DefaultConfig()
	loadEnvVars(cfg, false)
	if cfg.Provider != "mistral" {
		t.Errorf("expected provider=mistral from MISTRAL_MODEL, got %q", cfg.Provider)
	}
	if cfg.Model != "codestral-latest" {
		t.Errorf("expected model=codestral-latest, got %q", cfg.Model)
	}
}

func TestFavoriteModelYAMLRoundtrip(t *testing.T) {
	cfg := DefaultConfig()
	cfg.FavoriteModels = []FavoriteModel{
		{Name: "codestral-latest", Provider: "mistral"},
		{Name: "qwen2.5-coder:14b", Provider: "ollama"},
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}

	var parsed Config
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal config: %v", err)
	}

	if len(parsed.FavoriteModels) != 2 {
		t.Fatalf("expected 2 favorites, got %d", len(parsed.FavoriteModels))
	}
	if parsed.FavoriteModels[0].Name != "codestral-latest" || parsed.FavoriteModels[0].Provider != "mistral" {
		t.Errorf("first favorite mismatch: %+v", parsed.FavoriteModels[0])
	}
}

func TestLoadEnvVars_GenericProviderWinsOverKeyDetection(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test123")
	t.Setenv("PROVIDER", "mistral")

	cfg := DefaultConfig()
	loadEnvVars(cfg, false)
	if cfg.Provider != "mistral" {
		t.Errorf("expected provider=mistral from PROVIDER env, got %q", cfg.Provider)
	}
	if cfg.APIKey != "" {
		t.Errorf("mistral should not use ANTHROPIC_API_KEY, got %q", cfg.APIKey)
	}
}
