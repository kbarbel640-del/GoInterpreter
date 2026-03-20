// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import "strings"

// errExit is a sentinel error used to signal the REPL loop to stop.
type errExit struct{}

func (errExit) Error() string { return "exit" }

// handleMagic processes a magic command string and performs the associated action.
// Returns true if the REPL should exit.
func (r *REPL) handleMagic(input string) bool {
	cmd := strings.TrimPrefix(input, "%")
	cmd = strings.TrimSpace(cmd)
	cmd = strings.ToLower(cmd)

	switch cmd {
	case "help":
		yellow.Println("Magic Commands:")
		yellow.Println("  %help  - Show this help")
		yellow.Println("  %reset - Clear conversation history")
		yellow.Println("  %exit  - Exit interpreter")

	case "reset":
		r.Messages = r.Messages[:0]
		yellow.Println("Conversation history cleared.")

	case "exit":
		return true

	default:
		red.Printf("Unknown magic command: %%%s (not implemented yet)\n", cmd)
	}

	return false
}
