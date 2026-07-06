// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import (
	"fmt"
	"strings"

	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/voice"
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
		yellow.Printf("  %%voice            - Toggle voice input mode (Spracheingabe)\n")
		yellow.Printf("  %%narrator         - Toggle narration (Antworten vorlesen)\n")
		yellow.Printf("  %%listen [sek]     - Nimm Sprach-eingabe auf (default 5s)\n")
		yellow.Printf("  %%speak <text>     - Sag den Text per TTS (lokal oder Mistral)\n")
		yellow.Printf("  %%menu             - Interaktives Menü für Einstellungen\n")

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

	case "voice":
		r.voiceActive = !r.voiceActive
		if r.voiceActive {
			if r.voiceMgr.Transcriber == nil {
				red.Println("Voice input not available — no transcriber configured.")
				r.voiceActive = false
			} else {
				yellow.Println("Voice input ON. Use %%listen to record speech.")
			}
		} else {
			yellow.Println("Voice input OFF.")
		}

	case "narrator":
		r.narrate = !r.narrate
		if r.narrate {
			if r.voiceMgr.TTS == nil {
				red.Println("Narration not available — no TTS engine configured.")
				r.narrate = false
			} else {
				green.Printf("Narration ON — answers will be spoken via %s", r.voiceMgr.TTS.Name())
			}
		} else {
			yellow.Println("Narration OFF.")
		}

	case "listen":
		if !r.voiceActive || r.voiceMgr.Transcriber == nil {
			red.Println("Voice input is not active. Use %%voice to enable.")
			break
		}
		seconds := 5
		if len(args) > 0 {
			fmt.Sscan(args[0], &seconds)
		}
		if seconds < 1 || seconds > 30 {
			seconds = 5
		}
		yellow.Printf("Recording for %d seconds... (speak now)", seconds)
		wavPath, err := voice.RecordAudio(seconds, r.voiceMgr.Config.Audio.InputDevice)
		if err != nil {
			red.Printf("Recording failed: %v\n", err)
			break
		}
		green.Println("Recording finished. Transcribing...")
		text, err := r.voiceMgr.Transcriber.TranscribeFile(wavPath)
		// Clean up temp file
		voice.CleanupFile(wavPath)
		if err != nil {
			red.Printf("Transcription failed: %v\n", err)
			break
		}
		if text == "" {
			yellow.Println("No speech detected.")
			break
		}
		cyan.Printf("You said: %s\n", text)
		// Feed the transcribed text to the interpreter
		r.runChat(text)

	case "speak":
		if len(args) == 0 {
			red.Println("Usage: %%speak <text>")
			break
		}
		if r.voiceMgr.TTS == nil {
			red.Println("No TTS engine configured.")
			break
		}
		text := strings.Join(args, " ")
		yellow.Printf("Speaking: %s\n", text)
		if err := r.voiceMgr.TTS.Speak(text); err != nil {
			red.Printf("TTS error: %v\n", err)
		}

	case "menu":
		ShowMainMenu(r.interp.Config, r.interp, r.voiceMgr)

	case "exit":
		return true

	default:
		red.Printf("Unknown magic command: %%%s\n", cmd)
		fmt.Printf("Type %%help for available commands.\n")
	}

	return false
}
