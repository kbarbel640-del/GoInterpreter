// Package terminal provides the interactive REPL and terminal UI.
// Equivalent of Python's terminal_interface — handles user input,
// output rendering, and permission prompts.
package terminal

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
	"github.com/fatih/color"

	"github.com/openinterpreter/openinterpreter-go/internal/llm"
	"github.com/openinterpreter/openinterpreter-go/internal/messages"
	"github.com/openinterpreter/openinterpreter-go/internal/utils"
)

var (
	cyan   = color.New(color.FgCyan)
	green  = color.New(color.FgGreen)
	yellow = color.New(color.FgYellow)
	red    = color.New(color.FgRed)
)

// REPL is the Read-Eval-Print Loop for the interactive terminal.
type REPL struct {
	Config    *utils.Config
	Messages  []messages.Message
	llmClient llm.Client
	rl        *readline.Instance
}

// NewREPL creates a new REPL instance with readline support and LLM client.
func NewREPL(cfg *utils.Config) (*REPL, error) {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          cyan.Sprint("> "),
		HistoryFile:     "/tmp/openinterpreter_history",
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return nil, fmt.Errorf("initializing readline: %w", err)
	}

	return &REPL{
		Config:    cfg,
		Messages:  make([]messages.Message, 0),
		llmClient: llm.NewClient(cfg),
		rl:        rl,
	}, nil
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

		// Exit commands
		if input == "exit" || input == "quit" {
			yellow.Println("Goodbye!")
			return nil
		}

		// Magic commands
		if strings.HasPrefix(input, "%") {
			if r.handleMagic(input) {
				yellow.Println("Goodbye!")
				return nil
			}
			continue
		}

		// Add user message to history
		r.Messages = append(r.Messages, messages.Message{
			Role:    messages.RoleUser,
			Content: input,
		})

		// Build LLM messages: system prompt + conversation history
		llmMessages := r.buildLLMMessages()

		// Call LLM
		ctx := context.Background()
		response, err := r.llmClient.Chat(ctx, llmMessages)
		if err != nil {
			red.Printf("Error: %v\n", err)
			// Remove the user message so they can retry
			r.Messages = r.Messages[:len(r.Messages)-1]
			continue
		}

		// Store assistant response
		r.Messages = append(r.Messages, messages.Message{
			Role:    messages.RoleAssistant,
			Content: response.Content,
		})

		fmt.Println()
		fmt.Println(green.Sprint(response.Content))
		fmt.Println()
	}
}

// buildLLMMessages converts internal messages to LLM format with system prompt prepended.
func (r *REPL) buildLLMMessages() []llm.Message {
	llmMsgs := make([]llm.Message, 0, len(r.Messages)+1)

	// System prompt first
	llmMsgs = append(llmMsgs, llm.Message{
		Role:    "system",
		Content: llm.GetSystemPrompt(),
	})

	// Then all conversation messages
	for _, msg := range r.Messages {
		llmMsgs = append(llmMsgs, llm.Message{
			Role:    string(msg.Role),
			Content: msg.Content,
		})
	}

	return llmMsgs
}
