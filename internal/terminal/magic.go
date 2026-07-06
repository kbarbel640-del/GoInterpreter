// magic.go handles magic commands (prefixed with %) in the REPL.
package terminal

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/terminal/dashboard"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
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
		yellow.Printf("  %%dashboard        - TUI-Dashboard für Provider/Keys/Modelle\n")
		yellow.Printf("\n")
		yellow.Printf("  File Tools:\n")
		yellow.Printf("  %%read <file> [n]  - Zeige Dateiinhalt (n=Zeilen, default: alle)\n")
		yellow.Printf("  %%write <file> <text> - Schreibe Text in Datei (überschreibt)\n")
		yellow.Printf("  %%append <file> <text> - Füge Text an Datei an\n")
		yellow.Printf("  %%grep <pattern> <file> [-i] - Suche in Datei (default: case insensitive)\n")
		yellow.Printf("  %%tail <file> [n]  - Zeige letzte n Zeilen (default: 10)\n")
		yellow.Printf("  %%head <file> [n]  - Zeige erste n Zeilen (default: 10)\n")
		yellow.Printf("  %%ls [path]        - Liste Dateien im Verzeichnis\n")
		yellow.Printf("\n")
		yellow.Printf("  State Management:\n")
		yellow.Printf("  %%state_save <key> <value> - Speichere Schlüssel-Wert-Paar\n")
		yellow.Printf("  %%state_load <key>         - Lade Wert zu Schlüssel\n")
		yellow.Printf("  %%state_delete <key>      - Lösche Schlüssel\n")
		yellow.Printf("  %%state_list              - Zeige alle gespeicherten Zustände\n")
		yellow.Printf("  %%state_clear             - Lösche alle Zustände\n")
		yellow.Printf("\n")
		yellow.Printf("  Namespace State:\n")
		yellow.Printf("  %%ns_save <ns> <key> <value> - Speichere in Namespace\n")
		yellow.Printf("  %%ns_load <ns> <key>         - Lade aus Namespace\n")
		yellow.Printf("  %%ns_list <ns>              - Zeige alle Einträge im Namespace\n")
		yellow.Printf("  %%ns_clear <ns>             - Lösche gesamten Namespace\n")
		yellow.Printf("\n")
		yellow.Printf("  Macro Recording:\n")
		yellow.Printf("  %%macro_record <name>      - Starte Makro-Aufzeichnung\n")
		yellow.Printf("  %%macro_stop              - Stoppe Aufzeichnung und speichere\n")
		yellow.Printf("  %%macro_play <name>       - Spiele Makro ab\n")
		yellow.Printf("  %%macro_list              - Zeige alle Makros\n")
		yellow.Printf("  %%macro_delete <name>     - Lösche Makro\n")
		yellow.Printf("  %%macro_info <name>       - Zeige Makro-Informationen\n")
		yellow.Printf("  %%macro_speed [factor]    - Setze Abspielgeschwindigkeit (default: 1.0)\n")
		yellow.Printf("  %%macro_status            - Zeige Aufzeichnungsstatus\n")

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
			utils.SwitchModel(cfg, args[0])
			r.interp.RebuildClient()
			yellow.Printf("Model switched to: %s\n", cfg.Model)
			yellow.Printf("Provider : %s | Base URL: %s\n", cfg.Provider, cfg.BaseURL)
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
			red.Printf("Voice input is not active. Use %%voice to enable.\n")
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
			red.Printf("Usage: %%speak <text>\n")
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

	case "dashboard":
		m := dashboard.New(r.interp.Config)
		if _, err := tea.NewProgram(m).Run(); err != nil {
			red.Printf("Dashboard error: %v\n", err)
			break
		}
		utils.ApplyProviderDefaults(r.interp.Config)
		r.interp.RebuildClient()
		yellow.Printf("Dashboard closed. Active: %s / %s\n", r.interp.Config.Provider, r.interp.Config.Model)

	// File tools
	case "read":
		if len(args) == 0 {
			red.Println("Usage: %%read <file> [n]")
			red.Println("  n = number of lines to show (default: all)")
			break
		}
		path := args[0]
		nLines := 0
		if len(args) > 1 {
			fmt.Sscan(args[1], &nLines)
		}
		if err := ReadFile(path, nLines); err != nil {
			red.Printf("Read error: %v\n", err)
		}

	case "write":
		if len(args) < 2 {
			red.Println("Usage: %%write <file> <content>")
			break
		}
		path := args[0]
		content := strings.Join(args[1:], " ")
		if err := WriteFile(path, content, false); err != nil {
			red.Printf("Write error: %v\n", err)
		}

	case "append":
		if len(args) < 2 {
			red.Println("Usage: %%append <file> <content>")
			break
		}
		path := args[0]
		content := strings.Join(args[1:], " ")
		if err := WriteFile(path, content, true); err != nil {
			red.Printf("Append error: %v\n", err)
		}

	case "grep":
		if len(args) < 2 {
			red.Printf("Usage: %%grep <pattern> <file> [-i]\n")
			red.Printf("  -i = case insensitive (default)\n")
			break
		}
		pattern := args[0]
		path := args[1]
		caseSensitive := false
		if len(args) > 2 && args[2] == "-i" {
			caseSensitive = true
		}
		if err := GrepFile(pattern, path, caseSensitive); err != nil {
			red.Printf("Grep error: %v\n", err)
		}

	case "tail":
		if len(args) == 0 {
			red.Printf("Usage: %%tail <file> [n]\n")
			red.Printf("  n = number of lines (default: 10)\n")
			break
		}
		path := args[0]
		n := 10
		if len(args) > 1 {
			fmt.Sscan(args[1], &n)
		}
		if err := TailFile(path, n); err != nil {
			red.Printf("Tail error: %v\n", err)
		}

	case "head":
		if len(args) == 0 {
			red.Println("Usage: %%head <file> [n]")
			red.Println("  n = number of lines (default: 10)")
			break
		}
		path := args[0]
		n := 10
		if len(args) > 1 {
			fmt.Sscan(args[1], &n)
		}
		if err := HeadFile(path, n); err != nil {
			red.Printf("Head error: %v\n", err)
		}

	case "ls":
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		files, err := ListFiles(path)
		if err != nil {
			red.Printf("List error: %v\n", err)
			break
		}
		for _, f := range files {
			fmt.Println(f)
		}

	// State management
	case "state_save":
		if len(args) < 2 {
			red.Printf("Usage: %%state_save <key> <value>\n")
			break
		}
		key := args[0]
		value := strings.Join(args[1:], " ")
		if err := StateSave(key, value); err != nil {
			red.Printf("State save error: %v\n", err)
		} else {
			green.Printf("Saved: %s = %s\n", key, value)
		}

	case "state_load":
		if len(args) == 0 {
			red.Printf("Usage: %%state_load <key>\n")
			break
		}
		key := args[0]
		value, exists, err := StateLoad(key)
		if err != nil {
			red.Printf("State load error: %v\n", err)
			break
		}
		if !exists {
			yellow.Printf("Key '%s' not found in state.\n", key)
		} else {
			green.Printf("%s = %s\n", key, value)
		}

	case "state_delete":
		if len(args) == 0 {
			red.Printf("Usage: %%state_delete <key>\n")
			break
		}
		key := args[0]
		if err := StateDelete(key); err != nil {
			red.Printf("State delete error: %v\n", err)
		} else {
			green.Printf("Deleted key: %s\n", key)
		}

	case "state_list":
		if err := PrintState(); err != nil {
			red.Printf("State list error: %v\n", err)
		}

	case "state_clear":
		if err := StateClear(); err != nil {
			red.Printf("State clear error: %v\n", err)
		} else {
			green.Println("State cleared.")
		}

	// Namespace state management
	case "ns_save":
		if len(args) < 3 {
			red.Println("Usage: %%ns_save <namespace> <key> <value>")
			break
		}
		namespace := args[0]
		key := args[1]
		value := strings.Join(args[2:], " ")
		if err := NamespaceStateSave(namespace, key, value); err != nil {
			red.Printf("Namespace save error: %v\n", err)
		} else {
			green.Printf("Saved: %s:%s = %s\n", namespace, key, value)
		}

	case "ns_load":
		if len(args) < 2 {
			red.Println("Usage: %%ns_load <namespace> <key>")
			break
		}
		namespace := args[0]
		key := args[1]
		value, exists, err := NamespaceStateLoad(namespace, key)
		if err != nil {
			red.Printf("Namespace load error: %v\n", err)
			break
		}
		if !exists {
			yellow.Printf("Key '%s:%s' not found in state.\n", namespace, key)
		} else {
			green.Printf("%s:%s = %s\n", namespace, key, value)
		}

	case "ns_list":
		if len(args) == 0 {
			red.Println("Usage: %%ns_list <namespace>")
			break
		}
		namespace := args[0]
		data, err := NamespaceStateList(namespace)
		if err != nil {
			red.Printf("Namespace list error: %v\n", err)
			break
		}
		if len(data) == 0 {
			yellow.Printf("Namespace '%s' is empty.\n", namespace)
		} else {
			green.Printf("Namespace '%s':\n", namespace)
			for key, value := range data {
				fmt.Printf("  %s = %s\n", key, value)
			}
		}

	case "ns_clear":
		if len(args) == 0 {
			red.Println("Usage: %%ns_clear <namespace>")
			break
		}
		namespace := args[0]
		if err := NamespaceStateClear(namespace); err != nil {
			red.Printf("Namespace clear error: %v\n", err)
		} else {
			green.Printf("Cleared namespace: %s\n", namespace)
		}

	case "exit":
		return true

	// Macro recording and playback
	case "macro_record":
		if len(args) == 0 {
			red.Println("Usage: %%macro_record <name>")
			break
		}
		name := args[0]
		if err := MacroRecord(name); err != nil {
			red.Printf("Macro record error: %v\n", err)
		}

	case "macro_stop":
		if err := MacroStop(); err != nil {
			red.Printf("Macro stop error: %v\n", err)
		}

	case "macro_play":
		if len(args) == 0 {
			red.Println("Usage: %%macro_play <name>")
			break
		}
		name := args[0]
		if err := MacroPlay(name); err != nil {
			red.Printf("Macro play error: %v\n", err)
		}

	case "macro_list":
		macros, err := MacroList()
		if err != nil {
			red.Printf("Macro list error: %v\n", err)
			break
		}
		if len(macros) == 0 {
			yellow.Println("No macros available.")
		} else {
			green.Println("Available macros:")
			for _, macro := range macros {
				fmt.Printf("  - %s\n", macro)
			}
		}

	case "macro_delete":
		if len(args) == 0 {
			red.Println("Usage: %%macro_delete <name>")
			break
		}
		name := args[0]
		if err := MacroDelete(name); err != nil {
			red.Printf("Macro delete error: %v\n", err)
		}

	case "macro_info":
		if len(args) == 0 {
			red.Println("Usage: %%macro_info <name>")
			break
		}
		name := args[0]
		if err := PrintMacroInfo(name); err != nil {
			red.Printf("Macro info error: %v\n", err)
		}

	case "macro_speed":
		speed := 1.0
		if len(args) > 0 {
			fmt.Sscan(args[0], &speed)
		}
		MacroSetSpeed(speed)

	case "macro_status":
		if IsRecording() {
			name := GetCurrentMacroName()
			if name == "" {
				yellow.Println("Recording is active but no macro name set.")
			} else {
				yellow.Printf("Currently recording macro: %s\n", name)
			}
		} else {
			yellow.Println("Not recording a macro.")
		}

	default:
		red.Printf("Unknown magic command: %%%s\n", cmd)
		fmt.Printf("Type %%help for available commands.\n")
	}

	return false
}
