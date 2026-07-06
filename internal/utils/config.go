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

	// Voice / Audio Configuration
	Voice VoiceConfig `yaml:",inline"`
}

// VoiceConfig holds speech synthesis and recognition settings.
// Fields are inlined to match the flat YAML structure. See config.example.yaml.
type VoiceConfig struct {
	VoiceModeEnabled     bool                 `yaml:"voice_mode_enabled"`
	NarratorEnabled      bool                 `yaml:"narrator_enabled"`
	ActiveTranscribeModel string              `yaml:"active_transcribe_model"`
	ActiveTTSModel       string              `yaml:"active_tts_model"`
	TranscribeProviders  []TranscribeProvider `yaml:"transcribe_providers"`
	TranscribeModels     []TranscribeModel    `yaml:"transcribe_models"`
	TTSProviders         []TTSProvider        `yaml:"tts_providers"`
	TTSModels            []TTSModel           `yaml:"tts_models"`
	Audio                AudioConfig          `yaml:"audio"`
	// Wake word detection settings
	WakeWord string `yaml:"wake_word"` // e.g., "Robert" - empty disables wake word detection
	// Race STT settings - use multiple transcribers in parallel, first result wins
	RaceSTTEnabled bool `yaml:"race_stt_enabled"`
}

// TranscribeProvider defines a speech-to-text provider.
type TranscribeProvider struct {
	Name    string `yaml:"name"`
	APIBase string `yaml:"api_base"`
	APIKey  string `yaml:"api_key"`
	Client  string `yaml:"client"`
}

// TranscribeModel defines a specific transcription model configuration.
type TranscribeModel struct {
	Name                   string `yaml:"name"`
	Provider               string `yaml:"provider"`
	Alias                  string `yaml:"alias"`
	SampleRate             int    `yaml:"sample_rate"`
	Encoding               string `yaml:"encoding"`
	Language               string `yaml:"language"`
	TargetStreamingDelayMs int    `yaml:"target_streaming_delay_ms"`
}

// TTSProvider defines a text-to-speech provider.
type TTSProvider struct {
	Name    string `yaml:"name"`
	APIBase string `yaml:"api_base"`
	APIKey  string `yaml:"api_key"`
	Client  string `yaml:"client"`
}

// TTSModel defines a specific TTS model configuration.
type TTSModel struct {
	Name           string `yaml:"name"`
	Provider       string `yaml:"provider"`
	Alias          string `yaml:"alias"`
	Voice          string `yaml:"voice"`
	ResponseFormat string `yaml:"response_format"`
}

// AudioConfig defines audio device settings.
type AudioConfig struct {
	InputDevice   string  `yaml:"input_device"`
	OutputDevice  string  `yaml:"output_device"`
	InputVolume   float64 `yaml:"input_volume"`
	OutputVolume  float64 `yaml:"output_volume"`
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

		// Voice defaults (voice_mode disabled by default)
		Voice: VoiceConfig{
			VoiceModeEnabled:     false,
			NarratorEnabled:      false,
			ActiveTranscribeModel: "voxtral-realtime",
			ActiveTTSModel:       "voxtral-tts",
			WakeWord:             "", // Disabled by default, set to "Robert" to enable
			RaceSTTEnabled:       true, // Enable race mode for STT by default
			Audio: AudioConfig{
				InputVolume:  1.0,
				OutputVolume: 1.0,
			},
		},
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
	// Generische BASE_URL ueberschreibt immer.
	if v := os.Getenv("BASE_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "BASE_URL")
	} else if v := os.Getenv("OPENCODE_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENCODE_API_URL")
	}

	// Provider-spezifische URLs nur anwenden, wenn der Provider passt oder leer ist.
	setBaseURLIfProviderMatches := func(envVar, url string, providerCandidate ...string) {
		if v := os.Getenv(envVar); v != "" {
			for _, p := range providerCandidate {
				if cfg.Provider == p || cfg.Provider == "" {
					cfg.BaseURL = v
					logEnv(cfg, envVar)
					return
				}
			}
		}
	}

	setBaseURLIfProviderMatches("MISTRAL_API_URL", "", "mistral")
	setBaseURLIfProviderMatches("OLLAMA_API_URL", "", "ollama", "ollamacloud")
	setBaseURLIfProviderMatches("NVIDIA_API_URL", "", "nvidia", "nim")
	setBaseURLIfProviderMatches("GROQ_API_URL", "", "groq")
	setBaseURLIfProviderMatches("OPENCODE_GO_API_URL", "", "opencode-go")
	setBaseURLIfProviderMatches("ANTHROPIC_API_URL", "", "anthropic", "claude")

	// OPENROUTER_API_URL switcht auch den Provider.
	if v := os.Getenv("OPENROUTER_API_URL"); v != "" {
		if cfg.Provider == "" || cfg.Provider == "bigpickle" || cfg.Provider == "openrouter" {
			cfg.BaseURL = v
			logEnv(cfg, "OPENROUTER_API_URL")
			if cfg.Provider == "" || cfg.Provider == "bigpickle" {
				cfg.Provider = "openrouter"
			}
		}
	}

	// === API Key (many common names) ===
	// Nur den zum Provider passenden Key verwenden.
	// Bei BigPickle (Default) wird OHNE Key gearbeitet, wenn OPENCODE_API_KEY nicht gesetzt ist.
	switch {
	case cfg.Provider == "bigpickle" || cfg.Provider == "opencode":
		if v := os.Getenv("OPENCODE_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "OPENCODE_API_KEY")
		}
		// BigPickle/opencode funktioniert auch ohne Key — keine Fallbacks auf andere Provider.

	case cfg.Provider == "mistral":
		if v := os.Getenv("MISTRAL_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "MISTRAL_API_KEY")
		}

	case cfg.Provider == "openrouter":
		if v := os.Getenv("OPENROUTER_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "OPENROUTER_API_KEY")
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
		}

	case cfg.Provider == "nvidia" || cfg.Provider == "nim":
		if v := os.Getenv("NVIDIA_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "NVIDIA_API_KEY")
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
		}

	case cfg.Provider == "groq":
		if v := os.Getenv("GROQ_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "GROQ_API_KEY")
		}

	case cfg.Provider == "together":
		if v := os.Getenv("TOGETHER_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "TOGETHER_API_KEY")
		}

	case cfg.Provider == "cerebras":
		if v := os.Getenv("CEREBRAS_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "CEREBRAS_API_KEY")
		}

	case cfg.Provider == "opencode-go":
		if v := os.Getenv("OPENCODE_GO_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "OPENCODE_GO_API_KEY")
		}
		if cfg.BaseURL == "" || cfg.BaseURL == "https://opencode.ai/zen/v1" {
			cfg.BaseURL = "https://opencode.ai/zen/go/v1"
		}

	case cfg.Provider == "anthropic" || cfg.Provider == "claude":
		if v := os.Getenv("ANTHROPIC_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "ANTHROPIC_API_KEY")
		}

	case cfg.Provider == "ollama" || cfg.Provider == "ollamacloud":
		// Ollama braucht meist keinen Key — ignoriere alle Fallbacks.

	case cfg.Provider == "":
		// Fallback: kein expliziter Provider gesetzt.
		// Nimm OPENCODE_API_KEY, aber nur wenn gesetzt — sonst kein Key.
		if v := os.Getenv("OPENCODE_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "OPENCODE_API_KEY")
		}

	default:
		// Bei unbekanntem Provider: probiere OPENCODE_API_KEY als letzten Fallback
		if v := os.Getenv("OPENCODE_API_KEY"); v != "" {
			cfg.APIKey = v
			logEnv(cfg, "OPENCODE_API_KEY")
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

	// Final force: nur bei leerem Provider per Key erkennen.
	currentProvider := strings.ToLower(cfg.Provider)

	if currentProvider == "" {
		if os.Getenv("NVIDIA_API_KEY") != "" {
			cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
			cfg.Provider = "nvidia"
		} else if os.Getenv("OPENROUTER_API_KEY") != "" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
			cfg.Provider = "openrouter"
		}
	}

	// Wenn immer noch kein Provider, fall back to bigpickle.
	if cfg.Provider == "" {
		cfg.Provider = "bigpickle"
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
