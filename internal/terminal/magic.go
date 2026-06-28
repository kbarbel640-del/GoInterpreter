// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import "strings"

// handleMagic processes a magic command and returns true if the REPL should exit.
func (r *REPL) handleMagic(input string) bool {
	cmd := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(input, "%")))

	switch cmd {
	case "help":
		yellow.Println("Magic Commands:")
		yellow.Printf("  %%help  - Show this help\n")
		yellow.Printf("  %%reset - Clear conversation history\n")
		yellow.Printf("  %%exit  - Exit interpreter\n")

	case "reset":
		r.interp.Reset()
		yellow.Println("Conversation history cleared.")

	case "exit":
		return true

	default:
		red.Printf("Unknown magic command: %%%s\n", cmd)
	}

	return false
}
