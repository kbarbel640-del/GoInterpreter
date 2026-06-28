// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import (
	"fmt"
	"strings"
)

// handleMagic processes a magic command and returns true if the REPL should exit.
func (r *REPL) handleMagic(input string) bool {
	parts := strings.Fields(strings.TrimPrefix(input, "%"))
	if len(parts) == 0 {
		return false
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	switch cmd {
	case "help":
		yellow.Println("Magic Commands:")
		yellow.Printf("  %%help           - Show this help\n")
		yellow.Printf("  %%reset          - Clear conversation history\n")
		yellow.Printf("  %%verbose        - Toggle verbose logging\n")
		yellow.Printf("  %%model          - Show current provider/model\n")
		yellow.Printf("  %%model <name>   - Switch model for this session\n")
		yellow.Printf("  %%exit           - Exit interpreter\n")

	case "reset":
		r.interp.Reset()
		yellow.Println("Conversation history cleared.")

	case "verbose":
		r.interp.Config.Verbose = !r.interp.Config.Verbose
		if r.interp.Config.Verbose {
			yellow.Println("Verbose mode ON.")
		} else {
			yellow.Println("Verbose mode OFF.")
		}

	case "model":
		cfg := r.interp.Config
		if len(args) == 0 {
			yellow.Printf("Provider : %s\n", cfg.Provider)
			yellow.Printf("Model    : %s\n", cfg.Model)
			yellow.Printf("Base URL : %s\n", cfg.BaseURL)
		} else {
			cfg.Model = args[0]
			// Rebuild LLM client with new model.
			r.interp.RebuildClient()
			yellow.Printf("Model switched to: %s\n", cfg.Model)
		}

	case "exit":
		return true

	default:
		red.Printf("Unknown magic command: %%%s\n", cmd)
		fmt.Printf("Type %%help for available commands.\n")
	}

	return false
}
