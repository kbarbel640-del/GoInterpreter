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
)

var (
	cyan   = color.New(color.FgCyan)
	green  = color.New(color.FgGreen)
	yellow = color.New(color.FgYellow)
	red    = color.New(color.FgRed)
)

// REPL is the Read-Eval-Print Loop for the interactive terminal.
type REPL struct {
	interp *core.Interpreter
	rl     *readline.Instance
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

	// Emit each streamed token in green immediately.
	interp.OnToken = func(token string) {
		green.Print(token)
	}

	return &REPL{interp: interp, rl: rl}, nil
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

		// Hand off to the interpreter (handles LLM + tool loop internally).
		// OnToken already printed text incrementally in green; just add spacing.
		fmt.Println() // blank line before response starts
		_, err = r.interp.Chat(input)
		if err != nil {
			fmt.Println() // close any partial line
			red.Printf("Error: %v\n", err)
			continue
		}
		fmt.Println() // blank line after response
	}
}
