// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import (
	"fmt"
	"strings"

	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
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
		yellow.Printf("  %%help             - Show this help\n")
		yellow.Printf("  %%reset            - Clear conversation history\n")
		yellow.Printf("  %%history          - Show conversation history\n")
		yellow.Printf("  %%context          - Show message count + token estimate\n")
		yellow.Printf("  %%trim [N]         - Keep only last N messages (default 20)\n")
		yellow.Printf("  %%verbose          - Toggle verbose API logging\n")
		yellow.Printf("  %%glamour          - Toggle markdown rendering (current: %v)\n", r.renderer.Enabled())
		yellow.Printf("  %%auto             - Toggle auto-run (skip permission prompts)\n")
		yellow.Printf("  %%model            - Show current provider/model\n")
		yellow.Printf("  %%model <name>     - Switch model for this session\n")
		yellow.Printf("  %%system           - Show current system prompt\n")
		yellow.Printf("  %%system <prompt>  - Set custom system prompt for this session\n")
		yellow.Printf("  %%system reset     - Reset system prompt to default\n")
		yellow.Printf("  %%tokens           - Show token usage so far\n")
		yellow.Printf("  %%save [file]      - Save history to JSON (default history.json)\n")
		yellow.Printf("  %%load [file]      - Load history from JSON\n")
		yellow.Printf("  %%exit             - Exit interpreter\n")
		yellow.Printf("  %%setup            - Check & install screenshot-Abhaengigkeiten\n")

	case "reset":
		r.interp.Reset()
		yellow.Println("Conversation history cleared.")

	case "history":
		msgs := r.interp.Messages
		if len(msgs) == 0 {
			yellow.Println("(no conversation history)")
			break
		}
		for i, m := range msgs {
			role := string(m.Role)
			content := m.Content
			if len(content) > 120 {
				content = content[:120] + "…"
			}
			switch role {
			case "user":
				cyan.Printf("[%d] user: %s\n", i+1, content)
			case "assistant":
				green.Printf("[%d] assistant: %s\n", i+1, content)
			case "tool":
				dim.Printf("[%d] tool (call %s): %s\n", i+1, m.ToolCallID, content)
			default:
				fmt.Printf("[%d] %s: %s\n", i+1, role, content)
			}
		}

	case "context":
		n := len(r.interp.Messages)
		est := r.interp.EstimateTokens()
		u, a, t := r.interp.ContextStats()
		yellow.Printf("Messages : %d (user: %d, assistant: %d, tool: %d)\n", n, u, a, t)
		yellow.Printf("~Tokens  : %d (estimate)\n", est)

	case "trim":
		keep := 20
		if len(args) > 0 {
			fmt.Sscan(args[0], &keep)
		}
		dropped := r.interp.TrimHistory(keep)
		yellow.Printf("Trimmed %d messages (keeping last %d).\n", dropped, keep)

	case "verbose":
		r.interp.Config.Verbose = !r.interp.Config.Verbose
		if r.interp.Config.Verbose {
			yellow.Println("Verbose mode ON.")
		} else {
			yellow.Println("Verbose mode OFF.")
		}

	case "glamour":
		on := r.renderer.Toggle()
		r.configureDisplay() // rewire OnToken based on new state
		if on {
			yellow.Println("Markdown rendering ON (glamour).")
		} else {
			yellow.Println("Markdown rendering OFF (streaming mode).")
		}

	case "auto":
		r.interp.Config.AutoRun = !r.interp.Config.AutoRun
		if r.interp.Config.AutoRun {
			yellow.Println("Auto-run ON — code will execute without prompts.")
			warnColor.Println("  ⚠ Be careful: no permission checks!")
		} else {
			yellow.Println("Auto-run OFF — will ask before executing code.")
		}

	case "model":
		cfg := r.interp.Config
		if len(args) == 0 {
			yellow.Printf("Provider : %s\n", cfg.Provider)
			yellow.Printf("Model    : %s\n", cfg.Model)
			yellow.Printf("Base URL : %s\n", cfg.BaseURL)
		} else {
			cfg.Model = args[0]
			r.interp.RebuildClient()
			yellow.Printf("Model switched to: %s\n", cfg.Model)
		}

	case "system":
		if len(args) == 0 {
			current := llm.GetSystemPrompt()
			if len(current) > 200 {
				yellow.Printf("System prompt (first 200 chars):\n%s…\n", current[:200])
			} else {
				yellow.Printf("System prompt:\n%s\n", current)
			}
		} else if args[0] == "reset" {
			llm.SetSystemPrompt("")
			yellow.Println("System prompt reset to default.")
		} else {
			newPrompt := strings.Join(args, " ")
			llm.SetSystemPrompt(newPrompt)
			yellow.Printf("System prompt set to: %q\n", newPrompt)
		}

	case "tokens":
		u := r.interp.TotalUsage
		yellow.Printf("Prompt: %d | Completion: %d | Total: %d\n", u.PromptTokens, u.CompletionTokens, u.TotalTokens)

	case "save":
		path := "history.json"
		if len(args) > 0 {
			path = args[0]
		}
		if err := r.interp.SaveHistory(path); err != nil {
			red.Printf("Save failed: %v\n", err)
		} else {
			yellow.Printf("History saved to %s\n", path)
		}

	case "load":
		path := "history.json"
		if len(args) > 0 {
			path = args[0]
		}
		if err := r.interp.LoadHistory(path); err != nil {
			red.Printf("Load failed: %v\n", err)
		} else {
			yellow.Printf("History loaded from %s (%d messages)\n", path, len(r.interp.Messages))
		}

	case "setup":
		yellow.Println("Pruefe Screenshot-Abhaengigkeiten...")
		if r.interp.EnsureScreenshotDeps() {
			green.Println("Alle Abhaengigkeiten vorhanden.")
		} else {
			red.Println("Abhaengigkeiten unvollstaendig.")
		}

	case "exit":
		return true

	default:
		red.Printf("Unknown magic command: %%%s\n", cmd)
		fmt.Printf("Type %%help for available commands.\n")
	}

	return false
}
