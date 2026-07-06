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

// FavoriteModel describes a model the user wants to see in the model picker menu.
type FavoriteModel struct {
	// Model name, e.g. "codestral-latest" or "qwen2.5-coder:14b"
	Name string `yaml:"name"`

	// Provider the model belongs to (optional; inferred from name if empty)
	Provider string `yaml:"provider,omitempty"`

	// BaseURL override for this model (optional)
	BaseURL string `yaml:"base_url,omitempty"`
}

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

	// Favorite models shown in the model picker menu.
	// When empty, the built-in default list is used.
	FavoriteModels []FavoriteModel `yaml:"favorite_models,omitempty"`

	// Voice / Audio Configuration
	Voice VoiceConfig `yaml:",inline"`
}

// VoiceConfig holds speech synthesis and recognition settings.
// Fields are inlined to match the flat YAML structure. See config.example.yaml.
type VoiceConfig struct {
	VoiceModeEnabled      bool                 `yaml:"voice_mode_enabled"`
	NarratorEnabled       bool                 `yaml:"narrator_enabled"`
	ActiveTranscribeModel string               `yaml:"active_transcribe_model"`
	ActiveTTSModel        string               `yaml:"active_tts_model"`
	TranscribeProviders   []TranscribeProvider `yaml:"transcribe_providers"`
	TranscribeModels      []TranscribeModel    `yaml:"transcribe_models"`
	TTSProviders          []TTSProvider        `yaml:"tts_providers"`
	TTSModels             []TTSModel           `yaml:"tts_models"`
	Audio                 AudioConfig          `yaml:"audio"`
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
	InputDevice  string  `yaml:"input_device"`
	OutputDevice string  `yaml:"output_device"`
	InputVolume  float64 `yaml:"input_volume"`
	OutputVolume float64 `yaml:"output_volume"`
}

// ProviderInfo describes a supported LLM provider.
// It drives provider/model/api-key selection and defaults.
type ProviderInfo struct {
	Name         string   // canonical provider name
	BaseURL      string   // default API base URL
	DefaultModel string   // default model when none is set
	APIKeyEnv    string   // env var for the API key
	ModelEnv     string   // env var for the model name
	URLEnv       string   // env var for a custom base URL
	NeedsAPIKey  bool     // whether this provider typically requires a key
	Aliases      []string // alternative names for this provider
}

// bigPickleDefaultURL is the historical default base URL.
// It is used to decide whether a base URL is still "unset" and can be replaced.
const bigPickleDefaultURL = "https://opencode.ai/zen/v1"

// AllProviders returns a copy of the supported provider list.
// Useful for UI dashboards that want to enumerate all providers.
func AllProviders() []ProviderInfo {
	out := make([]ProviderInfo, len(providers))
	copy(out, providers)
	return out
}

// providers is the source of truth for supported LLM providers.
// Order matters for auto-detection: earlier entries are preferred when multiple
// env vars could match (e.g. several API keys are exported).
var providers = []ProviderInfo{
	{
		Name:         "bigpickle",
		BaseURL:      "https://opencode.ai/zen/v1",
		DefaultModel: "big-pickle",
		APIKeyEnv:    "OPENCODE_API_KEY",
		ModelEnv:     "OPENCODE_MODEL",
		URLEnv:       "OPENCODE_API_URL",
		NeedsAPIKey:  false,
		Aliases:      []string{"opencode"},
	},
	{
		Name:         "mistral",
		BaseURL:      "https://api.mistral.ai/v1",
		DefaultModel: "codestral-latest",
		APIKeyEnv:    "MISTRAL_API_KEY",
		ModelEnv:     "MISTRAL_MODEL",
		URLEnv:       "MISTRAL_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "openrouter",
		BaseURL:      "https://openrouter.ai/api/v1",
		DefaultModel: "openai/gpt-4o",
		APIKeyEnv:    "OPENROUTER_API_KEY",
		ModelEnv:     "OPENROUTER_MODEL",
		URLEnv:       "OPENROUTER_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "groq",
		BaseURL:      "https://api.groq.com/openai/v1",
		DefaultModel: "llama-3.3-70b-versatile",
		APIKeyEnv:    "GROQ_API_KEY",
		ModelEnv:     "GROQ_MODEL",
		URLEnv:       "GROQ_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "nvidia",
		BaseURL:      "https://integrate.api.nvidia.com/v1",
		DefaultModel: "meta/llama-3.3-70b-instruct",
		APIKeyEnv:    "NVIDIA_API_KEY",
		ModelEnv:     "NVIDIA_MODEL",
		URLEnv:       "NVIDIA_API_URL",
		NeedsAPIKey:  true,
		Aliases:      []string{"nim"},
	},
	{
		Name:         "together",
		BaseURL:      "https://api.together.xyz/v1",
		DefaultModel: "meta-llama/Llama-3.3-70B-Instruct-Turbo",
		APIKeyEnv:    "TOGETHER_API_KEY",
		ModelEnv:     "TOGETHER_MODEL",
		URLEnv:       "TOGETHER_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "cerebras",
		BaseURL:      "https://api.cerebras.ai/v1",
		DefaultModel: "llama-3.3-70b",
		APIKeyEnv:    "CEREBRAS_API_KEY",
		ModelEnv:     "CEREBRAS_MODEL",
		URLEnv:       "CEREBRAS_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "opencode-go",
		BaseURL:      "https://opencode.ai/zen/go/v1",
		DefaultModel: "deepseek-v4-pro",
		APIKeyEnv:    "OPENCODE_GO_API_KEY",
		ModelEnv:     "OPENCODE_GO_MODEL",
		URLEnv:       "OPENCODE_GO_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "openai",
		BaseURL:      "https://api.openai.com/v1",
		DefaultModel: "gpt-4o",
		APIKeyEnv:    "OPENAI_API_KEY",
		ModelEnv:     "OPENAI_MODEL",
		URLEnv:       "OPENAI_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "deepseek",
		BaseURL:      "https://api.deepseek.com/v1",
		DefaultModel: "deepseek-chat",
		APIKeyEnv:    "DEEPSEEK_API_KEY",
		ModelEnv:     "DEEPSEEK_MODEL",
		URLEnv:       "DEEPSEEK_API_URL",
		NeedsAPIKey:  true,
	},
	{
		Name:         "kimi",
		BaseURL:      "https://api.moonshot.ai/v1",
		DefaultModel: "kimi-k2.5",
		APIKeyEnv:    "MOONSHOT_API_KEY",
		ModelEnv:     "MOONSHOT_MODEL",
		URLEnv:       "MOONSHOT_API_URL",
		NeedsAPIKey:  true,
		Aliases:      []string{"moonshot"},
	},
	{
		Name:         "anthropic",
		BaseURL:      "https://api.anthropic.com/v1",
		DefaultModel: "claude-3.5-sonnet",
		APIKeyEnv:    "ANTHROPIC_API_KEY",
		ModelEnv:     "ANTHROPIC_MODEL",
		URLEnv:       "ANTHROPIC_API_URL",
		NeedsAPIKey:  true,
		Aliases:      []string{"claude"},
	},
	{
		Name:         "ollama",
		BaseURL:      "http://localhost:11434",
		DefaultModel: "",
		APIKeyEnv:    "",
		ModelEnv:     "OLLAMA_MODEL",
		URLEnv:       "OLLAMA_API_URL",
		NeedsAPIKey:  false,
		Aliases:      []string{"ollamacloud"},
	},
}

// providerByName returns the provider matching the canonical name or an alias.
func providerByName(name string) (ProviderInfo, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ProviderInfo{}, false
	}
	for _, p := range providers {
		if strings.ToLower(p.Name) == name {
			return p, true
		}
		for _, a := range p.Aliases {
			if strings.ToLower(a) == name {
				return p, true
			}
		}
	}
	return ProviderInfo{}, false
}

// isDefaultBaseURL reports whether the base URL is still considered unset.
func isDefaultBaseURL(url string) bool {
	return strings.TrimSpace(url) == "" || strings.TrimSpace(url) == bigPickleDefaultURL
}

// DefaultConfig returns the default configuration targeting Big Pickle.
func DefaultConfig() *Config {
	return &Config{
		Provider:         "bigpickle",
		BaseURL:          bigPickleDefaultURL,
		Model:            "big-pickle",
		APIKey:           "",
		MaxTokens:        2000,
		Temperature:      0.7,
		TopP:             1.0,
		AutoRun:          false,
		Verbose:          false,
		SafeMode:         "ask",
		MaxOutput:        2800,
		MaxContextTokens: 0, // 0 = disabled; set via MAX_CONTEXT_TOKENS env or config

		// Voice defaults (voice_mode disabled by default)
		Voice: VoiceConfig{
			VoiceModeEnabled:      false,
			NarratorEnabled:       false,
			ActiveTranscribeModel: "voxtral-realtime",
			ActiveTTSModel:        "voxtral-tts",
			WakeWord:              "",   // Disabled by default, set to "Robert" to enable
			RaceSTTEnabled:        true, // Enable race mode for STT by default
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
	providerExplicit := false

	// Check VERBOSE early so YAML/env logging works
	if v := os.Getenv("VERBOSE"); v != "" {
		cfg.Verbose = parseBool(v)
	}

	// Provider from env early so YAML loading knows the active provider context.
	if v := os.Getenv("PROVIDER"); v != "" {
		cfg.Provider = v
		providerExplicit = true
	}

	// Try YAML files in order
	loaded := false
	for _, path := range configSearchPaths() {
		providerSet, err := loadYAMLFile(path, cfg)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("parsing %s: %w", path, err)
		}
		if providerSet {
			providerExplicit = true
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

	// Env vars override YAML; this may also detect provider from env keys/models.
	loadEnvVars(cfg, providerExplicit)

	// Final provider defaults (in case nothing was set)
	ApplyProviderDefaults(cfg)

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
// Returns true if the YAML file explicitly set the provider key.
func loadYAMLFile(path string, cfg *Config) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	// First, unmarshal into a raw map to handle safe_mode type flexibility
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return false, fmt.Errorf("invalid YAML: %w", err)
	}

	_, providerSet := raw["provider"]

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

	// Re-marshal the fixed map, then unmarshal into the struct
	fixed, err := yaml.Marshal(raw)
	if err != nil {
		return false, fmt.Errorf("internal config error: %w", err)
	}
	if err := yaml.Unmarshal(fixed, cfg); err != nil {
		return false, fmt.Errorf("invalid YAML: %w", err)
	}

	return providerSet, nil
}

// loadEnvVars reads environment variables and overrides matching config fields.
// Supports many providers for easy free-tier switching.
// providerExplicit is true when the provider was set by env var or YAML; in
// that case we do not auto-switch to another provider just because an API key
// or model env var for a different provider is present.
func loadEnvVars(cfg *Config, providerExplicit bool) {
	// === Provider (highest priority among env vars) ===
	if v := os.Getenv("PROVIDER"); v != "" {
		cfg.Provider = v
		logEnv(cfg, "PROVIDER")
	}

	// === Base URL ===
	// Generic BASE_URL always wins.
	if v := os.Getenv("BASE_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "BASE_URL")
	} else if v := os.Getenv("OPENCODE_API_URL"); v != "" {
		cfg.BaseURL = v
		logEnv(cfg, "OPENCODE_API_URL")
	}

	// Provider-specific URL env vars only apply when the provider matches
	// or no provider has been chosen yet.
	for _, p := range providers {
		if p.URLEnv == "" {
			continue
		}
		if v := os.Getenv(p.URLEnv); v != "" {
			if cfg.Provider == "" || cfg.Provider == p.Name || matchesAlias(cfg.Provider, p) {
				cfg.BaseURL = v
				logEnv(cfg, p.URLEnv)
				if cfg.Provider == "" {
					cfg.Provider = p.Name
				}
			}
		}
	}

	// Whether the provider has been explicitly pinned (not just the default).
	providerLocked := providerExplicit || (cfg.Provider != "" && cfg.Provider != "bigpickle")

	// === API Key ===
	// Only use a key that belongs to the current provider.
	// For the default provider (bigpickle/opencode) no key is required, but if a
	// provider-specific key env var is set we auto-switch to that provider.
	keyMatched := false
	if info, ok := providerByName(cfg.Provider); ok && info.APIKeyEnv != "" {
		if v := os.Getenv(info.APIKeyEnv); v != "" {
			cfg.APIKey = v
			logEnv(cfg, info.APIKeyEnv)
			keyMatched = true
		}
	}
	if !keyMatched && !providerLocked {
		// No explicit provider chosen yet: detect from a matching API key env var.
		for _, p := range providers {
			if p.APIKeyEnv == "" {
				continue
			}
			if v := os.Getenv(p.APIKeyEnv); v != "" {
				cfg.APIKey = v
				cfg.Provider = p.Name
				logEnv(cfg, p.APIKeyEnv)
				break
			}
		}
	}

	// === Model ===
	// Generic MODEL always wins.
	if v := os.Getenv("MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "MODEL")
	} else {
		// Provider-specific model env vars.
		for _, p := range providers {
			if p.ModelEnv == "" {
				continue
			}
			if v := os.Getenv(p.ModelEnv); v != "" {
				if !providerLocked || cfg.Provider == p.Name || matchesAlias(cfg.Provider, p) {
					cfg.Model = v
					logEnv(cfg, p.ModelEnv)
					if !providerLocked {
						cfg.Provider = p.Name
					}
					break
				}
			}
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

	// Apply smart provider defaults if not explicitly set.
	ApplyProviderDefaults(cfg)
}

// matchesAlias reports whether the given name matches the provider or an alias.
func matchesAlias(name string, p ProviderInfo) bool {
	name = strings.ToLower(name)
	if name == strings.ToLower(p.Name) {
		return true
	}
	for _, a := range p.Aliases {
		if name == strings.ToLower(a) {
			return true
		}
	}
	return false
}

// ApplyProviderDefaults sets sensible BaseURL + Model based on provider or detected usage.
// This makes free-tier hopping (BigPickle/opencode <-> Mistral/Codestral <-> OpenRouter <-> Ollama <-> NVIDIA) painless.
//
// The provider is re-derived from the model name only when no explicit provider
// has been chosen yet (empty or still the default "bigpickle"). This preserves
// an explicit PROVIDER env var or config file setting. For runtime model switches
// use SwitchModel, which always re-derives the provider from the model name.
func ApplyProviderDefaults(cfg *Config) {
	// 1. Detect provider from explicit model-name hints when no explicit provider is set.
	if cfg.Provider == "" || cfg.Provider == "bigpickle" {
		if detected := DetectProviderFromModel(cfg.Model); detected != "" {
			cfg.Provider = detected
		}
	}

	// 2. Apply provider-specific defaults.
	if info, ok := providerByName(cfg.Provider); ok {
		if isDefaultBaseURL(cfg.BaseURL) {
			cfg.BaseURL = info.BaseURL
		}
		if cfg.Model == "" || cfg.Model == "big-pickle" {
			if info.DefaultModel != "" {
				cfg.Model = info.DefaultModel
			}
		}
	}

	// 3. If still no provider, fall back to bigpickle.
	if cfg.Provider == "" {
		cfg.Provider = "bigpickle"
	}
	if isDefaultBaseURL(cfg.BaseURL) {
		cfg.BaseURL = bigPickleDefaultURL
	}
	if cfg.Model == "" {
		cfg.Model = "big-pickle"
	}
}

// SwitchModel updates the model and re-derives provider/base URL from it.
// Use this for runtime model switches (e.g. %model command or interactive menu).
func SwitchModel(cfg *Config, model string) {
	cfg.Model = model
	if detected := DetectProviderFromModel(model); detected != "" {
		cfg.Provider = detected
	}
	ApplyProviderDefaults(cfg)
}

// DetectProviderFromModel returns a provider guess based on the model name.
// It is used to switch provider/base URL automatically when the user changes
// the model at runtime or via env vars.
func DetectProviderFromModel(model string) string {
	m := strings.ToLower(model)
	if m == "" {
		return ""
	}

	// Big Pickle / opencode.ai native model.
	if m == "big-pickle" {
		return "bigpickle"
	}

	// OpenAI models.
	if strings.HasPrefix(m, "gpt-") || strings.HasPrefix(m, "o3") || strings.HasPrefix(m, "o4-") || strings.HasPrefix(m, "text-embedding-") {
		return "openai"
	}

	// Anthropic / Claude models.
	if strings.HasPrefix(m, "claude-") || strings.HasPrefix(m, "claude") {
		return "anthropic"
	}

	// DeepSeek models.
	if strings.HasPrefix(m, "deepseek-") {
		return "deepseek"
	}

	// Kimi / Moonshot models.
	if strings.HasPrefix(m, "kimi-") || strings.HasPrefix(m, "moonshot-") {
		return "kimi"
	}

	// Mistral models.
	if strings.Contains(m, "codestral") || strings.Contains(m, "mistral") || strings.HasPrefix(m, "ministral") || strings.HasPrefix(m, "pixtral") {
		return "mistral"
	}

	// Groq often serves Llama / Mixtral / Gemma models.
	if strings.Contains(m, "llama-") && strings.Contains(m, "versatile") {
		return "groq"
	}

	// Ollama tags contain a colon, e.g. "qwen2.5-coder:14b".
	if strings.Contains(m, ":") {
		return "ollama"
	}

	// NVIDIA NIM models commonly use these prefixes.
	nvidiaPrefixes := []string{"meta/", "mistralai/", "qwen/", "deepseek-ai/", "nvidia/"}
	for _, prefix := range nvidiaPrefixes {
		if strings.HasPrefix(m, prefix) {
			return "nvidia"
		}
	}

	// OpenRouter and similar routers use "vendor/model" format.
	if strings.Contains(m, "/") {
		return "openrouter"
	}

	return ""
}

// logEnv prints a verbose message when an env var overrides config.
func logEnv(cfg *Config, name string) {
	if cfg.Verbose {
		fmt.Printf("  ✓ Using environment variable %s\n", name)
	}
}

// parseBool converts common truthy strings to bool.
func parseBool(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes"
}
