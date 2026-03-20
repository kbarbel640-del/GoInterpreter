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
	// LLM Provider
	OpenCodeAPIURL string `yaml:"opencode_api_url"`
	Model          string `yaml:"model"`
	APIKey         string `yaml:"api_key"`

	// Generation Parameters
	MaxTokens   int     `yaml:"max_tokens"`
	Temperature float64 `yaml:"temperature"`
	TopP        float64 `yaml:"top_p"`

	// Interpreter Behavior
	AutoRun   bool   `yaml:"auto_run"`
	Verbose   bool   `yaml:"verbose"`
	SafeMode  string `yaml:"safe_mode"` // "off", "ask", "auto"
	MaxOutput int    `yaml:"max_output"`
}

// DefaultConfig returns the default configuration targeting Big Pickle.
func DefaultConfig() *Config {
	return &Config{
		OpenCodeAPIURL: "https://api.opencode.zen/v1",
		Model:          "big-pickle",
		APIKey:         "",
		MaxTokens:      2000,
		Temperature:    0.7,
		TopP:           1.0,
		AutoRun:        false,
		Verbose:        false,
		SafeMode:       "ask",
		MaxOutput:      2800,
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
func loadEnvVars(cfg *Config) {
	if v := os.Getenv("OPENCODE_API_URL"); v != "" {
		cfg.OpenCodeAPIURL = v
		logEnv(cfg, "OPENCODE_API_URL")
	}

	// API key: check OPENCODE_API_KEY, then OPENCODE_ZEN_KEY, then OPENAI_API_KEY
	if v := os.Getenv("OPENCODE_API_KEY"); v != "" {
		cfg.APIKey = v
		logEnv(cfg, "OPENCODE_API_KEY")
	} else if v := os.Getenv("OPENCODE_ZEN_KEY"); v != "" {
		cfg.APIKey = v
		logEnv(cfg, "OPENCODE_ZEN_KEY")
	} else if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.APIKey = v
		logEnv(cfg, "OPENAI_API_KEY")
	}

	if v := os.Getenv("OPENCODE_MODEL"); v != "" {
		cfg.Model = v
		logEnv(cfg, "OPENCODE_MODEL")
	}
	if v := os.Getenv("OPENCODE_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxTokens = n
			logEnv(cfg, "OPENCODE_MAX_TOKENS")
		}
	}
	if v := os.Getenv("OPENCODE_TEMPERATURE"); v != "" {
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
	if v := os.Getenv("VERBOSE"); v != "" {
		cfg.Verbose = parseBool(v)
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
