// Package main is the entry point for the Open Interpreter CLI.
// It loads configuration and starts the terminal REPL.
package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"

	"github.com/openinterpreter/openinterpreter-go/internal/terminal"
	"github.com/openinterpreter/openinterpreter-go/internal/utils"
)

func main() {
	// Load configuration (defaults → YAML → env vars)
	cfg, err := utils.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Banner
	color.New(color.FgCyan, color.Bold).Println("Open Interpreter (Go) v0.1.0")
	fmt.Println("Type 'exit' or press Ctrl+D to quit. Try '%help' for magic commands.")
	fmt.Println()

	if cfg.Verbose {
		fmt.Println("Config loaded:")
		fmt.Printf("  API URL: %s\n", cfg.OpenCodeAPIURL)
		fmt.Printf("  Model:   %s\n", cfg.Model)
		if cfg.APIKey != "" {
			fmt.Printf("  API Key: %s\n", utils.MaskAPIKey(cfg.APIKey))
		}
		fmt.Printf("  SafeMode: %s | MaxTokens: %d | Temp: %.1f\n",
			cfg.SafeMode, cfg.MaxTokens, cfg.Temperature)
		fmt.Println()
	}

	// TODO: Parse CLI flags (--model, --api-key, etc.) and override cfg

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
