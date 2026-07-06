// Package main is the entry point for the GoInterpreter CLI.
// It loads configuration and starts the terminal REPL.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fatih/color"

	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/memory"
	"github.com/kbarbel640-del/GoInterpreter/internal/terminal"
	"github.com/kbarbel640-del/GoInterpreter/internal/terminal/dashboard"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
	"github.com/kbarbel640-del/GoInterpreter/internal/webdashboard"
)

var version = "0.5.0"

func main() {
	// CLI flags (override config)
	var (
		showVersion     = flag.Bool("version", false, "Print version and exit")
		dashboardFlag   = flag.Bool("dashboard", false, "Open the TUI config dashboard and exit")
		webDashboard    = flag.Bool("web-dashboard", false, "Start the web dashboard and exit")
		webPort         = flag.Int("web-port", 8080, "Port for the web dashboard")
		provider        = flag.String("provider", "", "LLM provider (e.g. opencode, anthropic, mistral, groq)")
		model           = flag.String("model", "", "Model name")
		apiKey          = flag.String("api-key", "", "API key")
		baseURL         = flag.String("base-url", "", "API base URL")
		autoRun         = flag.Bool("auto-run", false, "Skip permission prompts (dangerous)")
		safeMode        = flag.String("safe-mode", "", "Safe mode: off, ask, auto")
		verbose         = flag.Bool("verbose", false, "Verbose logging")
		maxTokens       = flag.Int("max-tokens", 0, "Max tokens")
		systemPrompt    = flag.String("system-prompt", "", "Override the system prompt for this session")
	)

	flag.Parse()

	if *showVersion {
		fmt.Printf("GoInterpreter v%s\n", version)
		return
	}

	// Load configuration (defaults → YAML → env vars)
	cfg, err := utils.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Open TUI dashboard if requested and exit.
	if *dashboardFlag {
		m := dashboard.New(cfg)
		if _, err := tea.NewProgram(m).Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Dashboard error: %v\n", err)
			os.Exit(1)
		}
		utils.ApplyProviderDefaults(cfg)
		fmt.Printf("Config saved. Active provider: %s | model: %s\n", cfg.Provider, cfg.Model)
		return
	}

	// Start web dashboard if requested and exit.
	if *webDashboard {
		// Open memory store; fall back to in-memory if disk fails.
		mem, err := memory.Open("memory.db")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not open memory.db: %v\n", err)
			mem, err = memory.Open(":memory:")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error opening in-memory store: %v\n", err)
				os.Exit(1)
			}
		}
		defer mem.Close()

		utils.ApplyProviderDefaults(cfg)
		server := webdashboard.New(mem, cfg, *webPort)
		if err := server.Start(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "Web dashboard error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Apply CLI overrides
	if *provider != "" {
		cfg.Provider = *provider
	}
	if *model != "" {
		cfg.Model = *model
	}
	if *apiKey != "" {
		cfg.APIKey = *apiKey
	}
	if *baseURL != "" {
		cfg.BaseURL = *baseURL
	}
	if *autoRun {
		cfg.AutoRun = true
	}
	if *safeMode != "" {
		cfg.SafeMode = *safeMode
	}
	if *verbose {
		cfg.Verbose = true
	}
	if *maxTokens > 0 {
		cfg.MaxTokens = *maxTokens
	}
	// System prompt: CLI flag wins over config file value.
	if *systemPrompt != "" {
		llm.SetSystemPrompt(*systemPrompt)
	} else if cfg.SystemPrompt != "" {
		llm.SetSystemPrompt(cfg.SystemPrompt)
	}

	// Banner
	color.New(color.FgCyan, color.Bold).Printf("GoInterpreter v%s\n", version)
	fmt.Println("Type 'exit' or press Ctrl+D to quit. Try '%help' for magic commands.")
	fmt.Println()

	if cfg.Verbose {
		fmt.Println("Config loaded:")
		if cfg.Provider != "" {
			fmt.Printf("  Provider: %s\n", cfg.Provider)
		}
		fmt.Printf("  Base URL: %s\n", cfg.BaseURL)
		fmt.Printf("  Model:    %s\n", cfg.Model)
		if cfg.APIKey != "" {
			fmt.Printf("  API Key:  %s\n", utils.MaskAPIKey(cfg.APIKey))
		}
		fmt.Printf("  SafeMode: %s | MaxTokens: %d | Temp: %.1f\n",
			cfg.SafeMode, cfg.MaxTokens, cfg.Temperature)
		fmt.Printf("  Voice:    mode=%v narrator=%v transcriber=%s tts=%s\n",
			cfg.Voice.VoiceModeEnabled, cfg.Voice.NarratorEnabled,
			cfg.Voice.ActiveTranscribeModel, cfg.Voice.ActiveTTSModel)
		fmt.Println()
	}

	repl, err := terminal.NewREPL(cfg)
	if err != nil {
		color.Red("Error: %v\n", err)
		os.Exit(1)
	}

	if err := repl.Run(); err != nil {
		color.Red("Error: %v\n", err)
		os.Exit(1)
	}
}
