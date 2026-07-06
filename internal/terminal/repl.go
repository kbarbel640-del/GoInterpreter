// Package terminal provides the interactive REPL and terminal UI.
package terminal

import (
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
	"github.com/fatih/color"

	"github.com/kbarbel640-del/GoInterpreter/internal/core"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
	"github.com/kbarbel640-del/GoInterpreter/internal/voice"
)

var (
	cyan   = color.New(color.FgCyan)
	green  = color.New(color.FgGreen)
	yellow = color.New(color.FgYellow)
	red    = color.New(color.FgRed)
	dim    = color.New(color.Faint)
)

// REPL is the Read-Eval-Print Loop for the interactive terminal.
type REPL struct {
	interp      *core.Interpreter
	renderer    *Renderer
	rl          *readline.Instance
	voiceMgr    *voice.EngineManager
	voiceActive bool // set via %voice toggle
	narrate     bool // set via %narrator toggle
}

// NewREPL creates a new REPL backed by a fully wired Interpreter.
func NewREPL(cfg *utils.Config) (*REPL, error) {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          cyan.Sprint("> "),
		HistoryFile:     "/tmp/gointerpreter_history",
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return nil, fmt.Errorf("initializing readline: %w", err)
	}

	interp := core.New(cfg)
	interp.AskPermission = AskPermission
	interp.PromptConfirm = promptConfirm

	// Initialize voice engines (may be no-ops if disabled).
	voiceMgr, err := voice.NewEngineManager(cfg)
	if err != nil {
		// Voice initialization failed — log but don't block startup.
		if cfg.Verbose {
			red.Printf("  Voice init: %v\n", err)
		}
		voiceMgr = &voice.EngineManager{}
	}

	// Initialize state manager for persistent storage.
	if err := InitStateManager(DefaultStatePath()); err != nil {
		if cfg.Verbose {
			red.Printf("  State init: %v\n", err)
		}
	}

	// Initialize macro recorder for automation.
	if err := InitMacroRecorder(DefaultMacrosDir()); err != nil {
		if cfg.Verbose {
			red.Printf("  Macro recorder init: %v\n", err)
		}
	}

	r := &REPL{
		interp:      interp,
		renderer:    NewRenderer(),
		rl:          rl,
		voiceMgr:    voiceMgr,
		voiceActive: cfg.Voice.VoiceModeEnabled,
		narrate:     cfg.Voice.NarratorEnabled,
	}
	r.configureDisplay()
	return r, nil
}

// configureDisplay wires the streaming/rendering mode based on renderer state.
// Called once at start and again when %glamour toggles the mode.
func (r *REPL) configureDisplay() {
	if r.renderer.Enabled() {
		// Glamour mode: buffer tokens silently, render complete markdown at end.
		r.interp.OnToken = nil
	} else {
		// Streaming mode: print each token live in green.
		r.interp.OnToken = func(token string) {
			green.Print(token)
		}
	}
}

// Run starts the REPL loop. Blocks until the user exits.
func (r *REPL) Run() error {
	defer r.rl.Close()

	for {
		line, err := r.rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				continue
			}
			if err == io.EOF {
				fmt.Println()
				yellow.Println("Goodbye!")
				return nil
			}
			return fmt.Errorf("reading input: %w", err)
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			yellow.Println("Goodbye!")
			return nil
		}

		if strings.HasPrefix(input, "%") {
			if r.handleMagic(input) {
				yellow.Println("Goodbye!")
				return nil
			}
			continue
		}

		r.runChat(input)
	}
}

// runChat sends a message to the interpreter and displays the response.
func (r *REPL) runChat(input string) {
	fmt.Println()

	var response string
	var err error

	if r.renderer.Enabled() {
		// Glamour mode: show "thinking" indicator, then render full response.
		dim.Print("  ⚙ thinking...")
		response, err = r.interp.Chat(input)
		// Clear the indicator line.
		fmt.Print("\r\033[K")
		if err != nil {
			red.Printf("Error: %v\n", err)
			return
		}
		fmt.Println(r.renderer.Render(response))
	} else {
		// Streaming mode: OnToken prints tokens live, just add spacing.
		response, err = r.interp.Chat(input)
		if err != nil {
			fmt.Println()
			red.Printf("Error: %v\n", err)
			return
		}
		fmt.Println()
	}

	// Speak the response if narrator is enabled.
	if r.narrate && response != "" && r.voiceMgr != nil && r.voiceMgr.TTS != nil {
		go func(text string) {
			if err := r.voiceMgr.TTS.Speak(text); err != nil {
				red.Printf("  [voice] TTS error: %v\n", err)
			}
		}(response)
	}
}
