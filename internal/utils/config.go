// Package utils provides shared utility functions including configuration loading.
// Config is loaded with precedence: CLI flags > env vars > YAML file > defaults.
// Default provider is Big Pickle via OpenCode Zen.
package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the interpreter.
// Fields map to config.yaml keys (see config.example.yaml).
type Config struct {
	// LLM Provider selection (bigpickle, mistral, ollama, nvidia, etc.)
	Provider string `yaml:"provider"`

	// Base URL for the OpenAI-compatible API
	BaseURL string `yaml:"base_url"`

	// Model name (e.g. "big-pickle", "codestral-latest", "qwen2.5-coder:14b")
	Model string `yaml:"model"`

	// API key (Bearer token)
	APIKey string `yaml:"api_key"`

	// Generation Parameters
	MaxTokens   int     `yaml:"max_tokens"`
	Temperature float64 `yaml:"temperature"`
	TopP        float64 `yaml:"top_p"`

	// Interpreter Behavior
	AutoRun   bool   `yaml:"auto_run"`
	Verbose   bool   `yaml:"verbose"`
	SafeMode  string `yaml:"safe_mode"` // "off", "ask", "auto"
	MaxOutput int    `yaml:"max_output"`

	// Auto-trim context when estimated tokens exceed this (0 = disabled)
	MaxContextTokens int `yaml:"max_context_tokens"`

	// Custom system prompt (empty = use built-in default)
	SystemPrompt string `yaml:"system_prompt"`
}

// DefaultConfig returns the default configuration targeting Big Pickle.
func DefaultConfig() *Config {
	return &Config{
		Provider:    "bigpickle",
		BaseURL:     "https://opencode.ai/zen/v1",
		Model:       "big-pickle",
		APIKey:      "",
		MaxTokens:   2000,
		Temperature: 0.7,
		TopP:        1.0,
		AutoRun:     false,
		Verbose:     false,
		SafeMode:         "ask",
		MaxOutput:        2800,
		MaxContextTokens: 0, // 0 = disabled; set via MAX_CONTEXT_TOKENS env or config
	}
}

// MaskAPIKey returns a masked version of the API key for safe logging.
// Shows the first 6 characters followed by ***.
func MaskAPIKey(key string) string {
	if len(key) <= 6 {
		return "***"
	}
	return key[:6] + "***"
}

// LoadConfig loads configuration with the following precedence (highest first):
//  1. CLI flags (applied by caller after this returns)
//  2. Environment variables
//  3. YAML config file (./config.yaml, then ~/.openinterpreter/config.yaml)
//  4. Defaults (Big Pickle)
func LoadConfig() (*Config, error) {
	cfg := DefaultConfig()

	// Check VERBOSE early so YAML/env logging works
	if v := os.Getenv("VERBOSE"); v != "" {
		cfg.Verbose = parseBool(v)
	}

	// Provider from env early
	if v := os.Getenv("PROVIDER"); v != "" {
		cfg.Provider = v
	}

	// Try YAML files in order
	loaded := false
	for _, path := range configSearchPaths() {
		err := loadYAMLFile(path, cfg)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("parsing %s: %w", path, err)
		}
		if cfg.Verbose {
			fmt.Printf("  ✓ Loaded config from %s\n", path)
		}
		loaded = true
		break
	}

	if !loaded && cfg.Verbose {
		fmt.Println("  ✓ Using default configuration")
	}

	// Env vars override YAML
	loadEnvVars(cfg)

	// Final provider defaults (in case nothing was set)
	applyProviderDefaults(cfg)

	return cfg, nil
}

// configSearchPaths returns the ordered list of config file locations.
func configSearchPaths() []string {
	paths := []string{"config.yaml"}
	home, err := os.UserHomeDir()
	if err == nil {
		paths = append(paths, filepath.Join(home, ".openinterpreter", "config.yaml"))
	}
	return paths
}

// loadYAMLFile reads a YAML file and unmarshals it into cfg.
// Fields not present in the YAML file keep their current values.
// Handles safe_mode as both bool (legacy) and string.
func loadYAMLFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// First, unmarshal into a raw map to handle safe_mode type flexibility
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}

	// Handle safe_mode: bool → string conversion before struct unmarshal
	if v, ok := raw["safe_mode"]; ok {
		switch val := v.(type) {
		case bool:
			if val {
				raw["safe_mode"] = "ask"
			} else {
				raw["safe_mode"] = "off"
			}
		case string:
			// already a string, keep as-is
		default:
			raw["safe_mode"] = "ask"
		}
	}

	// Backward compatibility for old config keys
	if v, ok := raw["opencode_api_url"]; ok {
		if _, hasBase := raw["base_url"]; !hasBase {
			raw["base_url"] = v
		}
	}
	if _, ok := raw["provider"]; !ok {
		if _, hasProvider := raw["provider"]; !hasProvider {
			// leave empty, applyProviderDefaults will handle
		}
	}

	// Re-marshal the fixed map, then unmarshal into the struct
	fixed, err := yaml.Marshal(raw)
	if err != nil {
		return fmt.Errorf("internal config error: %w", err)
	}
	if err := yaml.Unmarshal(fixed, cfg); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}

	return nil
}

// loadEnvVars reads environment variables and overrides matching config fields.
// Supports many providers for easy free-tier switching.
func loadEnvVars(cfg *Config) {
	// === Base URL ===
	if v := os.Getenv("BASE_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "BASE_URL")
	} else if v := os.Getenv("OPENCODE_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENCODE_API_URL")
	} else if v := os.Getenv("MISTRAL_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "MISTRAL_API_URL")
	} else if v := os.Getenv("OLLAMA_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OLLAMA_API_URL")
	} else if v := os.Getenv("NVIDIA_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "NVIDIA_API_URL")
	} else if v := os.Getenv("OPENROUTER_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENROUTER_API_URL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "openrouter"
		}
	} else if v := os.Getenv("OPENCODE_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENCODE_API_URL")
	} else if v := os.Getenv("GROQ_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "GROQ_API_URL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "groq"
		}
	} else if v := os.Getenv("OPENCODE_GO_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENCODE_GO_API_URL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "opencode-go"
		}
	} else if v := os.Getenv("ANTHROPIC_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "ANTHROPIC_API_URL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "anthropic"
		}
	}

	// === API Key (many common names) ===
	switch {
	case os.Getenv("OPENCODE_API_KEY") != "":
		cfg.APIKey = os.Getenv("OPENCODE_API_KEY")
		logEnv(cfg, "OPENCODE_API_KEY")
	case os.Getenv("BIGPICKLE_API_KEY") != "":
		cfg.APIKey = os.Getenv("BIGPICKLE_API_KEY")
		logEnv(cfg, "BIGPICKLE_API_KEY")
	case os.Getenv("MISTRAL_API_KEY") != "":
		cfg.APIKey = os.Getenv("MISTRAL_API_KEY")
		logEnv(cfg, "MISTRAL_API_KEY")
	case os.Getenv("NVIDIA_API_KEY") != "":
		cfg.APIKey = os.Getenv("NVIDIA_API_KEY")
		logEnv(cfg, "NVIDIA_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "nvidia"
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
		}
	case os.Getenv("OPENROUTER_API_KEY") != "":
		cfg.APIKey = os.Getenv("OPENROUTER_API_KEY")
		logEnv(cfg, "OPENROUTER_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "openrouter"
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
		}
	case os.Getenv("OPENAI_API_KEY") != "":
		cfg.APIKey = os.Getenv("OPENAI_API_KEY")
		logEnv(cfg, "OPENAI_API_KEY")
	case os.Getenv("GROQ_API_KEY") != "":
		cfg.APIKey = os.Getenv("GROQ_API_KEY")
		logEnv(cfg, "GROQ_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "groq"
		}
	case os.Getenv("TOGETHER_API_KEY") != "":
		cfg.APIKey = os.Getenv("TOGETHER_API_KEY")
		logEnv(cfg, "TOGETHER_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "together"
		}
	case os.Getenv("CEREBRAS_API_KEY") != "":
		cfg.APIKey = os.Getenv("CEREBRAS_API_KEY")
		logEnv(cfg, "CEREBRAS_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "cerebras"
		}
	case os.Getenv("OPENCODE_GO_API_KEY") != "":
		cfg.APIKey = os.Getenv("OPENCODE_GO_API_KEY")
		logEnv(cfg, "OPENCODE_GO_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "opencode-go"
		}
	case os.Getenv("ANTHROPIC_API_KEY") != "":
		cfg.APIKey = os.Getenv("ANTHROPIC_API_KEY")
		logEnv(cfg, "ANTHROPIC_API_KEY")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "anthropic"
		}
	}

	// === Model ===
	if v := os.Getenv("MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "MODEL")
	} else if v := os.Getenv("OPENCODE_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "OPENCODE_MODEL")
	} else if v := os.Getenv("MISTRAL_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "MISTRAL_MODEL")
	} else if v := os.Getenv("OLLAMA_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "OLLAMA_MODEL")
	} else if v := os.Getenv("NVIDIA_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "NVIDIA_MODEL")
	} else if v := os.Getenv("OPENROUTER_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "OPENROUTER_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "openrouter"
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
		}
	} else if v := os.Getenv("GROQ_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "GROQ_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "groq"
		}
	} else if v := os.Getenv("TOGETHER_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "TOGETHER_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "together"
		}
	} else if v := os.Getenv("CEREBRAS_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "CEREBRAS_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "cerebras"
		}
	} else if v := os.Getenv("OPENCODE_GO_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "OPENCODE_GO_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "opencode-go"
		}
	} else if v := os.Getenv("ANTHROPIC_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "ANTHROPIC_MODEL")
		if cfg.Provider == "" || cfg.Provider == "bigpickle" {
			cfg.Provider = "anthropic"
		}
	}

	// === Other params (keep OPENCODE_* for compatibility) ===
	if v := os.Getenv("MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxTokens = n
			logEnv(cfg, "MAX_TOKENS")
		}
	} else if v := os.Getenv("OPENCODE_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxTokens = n
			logEnv(cfg, "OPENCODE_MAX_TOKENS")
		}
	}

	if v := os.Getenv("TEMPERATURE"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			cfg.Temperature = f
			logEnv(cfg, "TEMPERATURE")
		}
	} else if v := os.Getenv("OPENCODE_TEMPERATURE"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			cfg.Temperature = f
			logEnv(cfg, "OPENCODE_TEMPERATURE")
		}
	}

	if v := os.Getenv("OPENCODE_AUTO_RUN"); v != "" {
		cfg.AutoRun = parseBool(v)
		logEnv(cfg, "OPENCODE_AUTO_RUN")
	}
	if v := os.Getenv("OPENCODE_SAFE_MODE"); v != "" {
		cfg.SafeMode = v
		logEnv(cfg, "OPENCODE_SAFE_MODE")
	}
	if v := os.Getenv("MAX_CONTEXT_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxContextTokens = n
			logEnv(cfg, "MAX_CONTEXT_TOKENS")
		}
	}
	if v := os.Getenv("VERBOSE"); v != "" {
		cfg.Verbose = parseBool(v)
	}

	// Apply smart provider defaults if not explicitly set
	applyProviderDefaults(cfg)
}

// applyProviderDefaults sets sensible BaseURL + Model based on provider or detected usage.
// This makes free-tier hopping (BigPickle/opencode <-> Mistral/Codestral <-> OpenRouter <-> Ollama <-> NVIDIA) painless.
func applyProviderDefaults(cfg *Config) {
	provider := strings.ToLower(cfg.Provider)
	model := strings.ToLower(cfg.Model)

	// 1. Provider-specific defaults (only fill if not already set)
	switch provider {
	case "bigpickle", "opencode":
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://opencode.ai/zen/v1"
		}
		if cfg.Model == "" {
			cfg.Model = "big-pickle"
		}
	case "mistral":
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://api.mistral.ai/v1"
		}
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "codestral-latest"
		}
	case "ollama", "ollamacloud":
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "http://localhost:11434/v1"
		}
	case "nvidia", "nim":
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
		}
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "meta/llama-3.3-70b-instruct"  // current strong free model
		}
	case "openrouter":
		cfg.BaseURL = "https://openrouter.ai/api/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "openai/gpt-4o" // popular default on OpenRouter
		}
	case "opencode-go":
		cfg.BaseURL = "https://opencode.ai/zen/go/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "deepseek-v4-pro" // example from registry
		}
	case "groq":
		cfg.BaseURL = "https://api.groq.com/openai/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "llama-3.3-70b-versatile"
		}
	case "together":
		cfg.BaseURL = "https://api.together.xyz/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "meta-llama/Llama-3.3-70B-Instruct-Turbo"
		}
	case "cerebras":
		cfg.BaseURL = "https://api.cerebras.ai/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "llama-3.3-70b"
		}
	case "anthropic", "claude":
		cfg.BaseURL = "https://api.anthropic.com/v1"
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			cfg.Model = "claude-3.5-sonnet"
		}
	}

	// 2. Model-name based auto detection (strong hints override default BigPickle URL)
	if strings.Contains(model, "codestral") || strings.Contains(model, "mistral") {
		if cfg.BaseURL == "https://opencode.ai/zen/v1" || cfg.BaseURL == "" {
			cfg.BaseURL = "https://api.mistral.ai/v1"
			if cfg.Provider == "bigpickle" || cfg.Provider == "" {
				cfg.Provider = "mistral"
			}
		}
	} else if strings.Contains(model, "nvidia") || strings.HasPrefix(model, "meta/") || strings.HasPrefix(model, "mistralai/") || strings.HasPrefix(model, "qwen/") || strings.HasPrefix(model, "deepseek-ai/") {
		if cfg.BaseURL == "https://opencode.ai/zen/v1" || cfg.BaseURL == "" {
			cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
			if cfg.Provider == "bigpickle" || cfg.Provider == "" {
				cfg.Provider = "nvidia"
			}
		}
	} else if strings.Contains(model, ":") { // looks like ollama tag (qwen:14b)
		if cfg.BaseURL == "https://opencode.ai/zen/v1" || cfg.BaseURL == "" {
			cfg.BaseURL = "http://localhost:11434/v1"
			if cfg.Provider == "bigpickle" || cfg.Provider == "" {
				cfg.Provider = "ollama"
			}
		}
	} else if strings.Contains(model, "/") {
		// Many OpenRouter models use "vendor/model" format, e.g. "anthropic/claude-3.5-sonnet"
		if cfg.BaseURL == "https://opencode.ai/zen/v1" || cfg.BaseURL == "" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
			if cfg.Provider == "bigpickle" || cfg.Provider == "" {
				cfg.Provider = "openrouter"
			}
		}
	}

	// Final force: only apply key-based detection when no explicit provider is set.
	currentProvider := strings.ToLower(cfg.Provider)
	isDefaultProvider := currentProvider == "" || currentProvider == "bigpickle"

	if isDefaultProvider && os.Getenv("NVIDIA_API_KEY") != "" {
		cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
		cfg.Provider = "nvidia"
	}
	if currentProvider == "openrouter" || (isDefaultProvider && os.Getenv("OPENROUTER_API_KEY") != "") {
		cfg.BaseURL = "https://openrouter.ai/api/v1"
		if isDefaultProvider {
			cfg.Provider = "openrouter"
		}
	}
}

// logEnv prints a verbose message when an env var overrides config.
func logEnv(cfg *Config, name string) {
	if cfg.Verbose {
		if strings.Contains(strings.ToLower(name), "key") {
			fmt.Printf("  ✓ Using environment variable %s\n", name)
		} else {
			fmt.Printf("  ✓ Using environment variable %s\n", name)
		}
	}
}

// parseBool converts common truthy strings to bool.
func parseBool(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes"
}
