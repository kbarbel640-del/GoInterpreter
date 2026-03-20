// Package core contains the main Interpreter struct and orchestration logic.
// This is the equivalent of Python's core.py — it ties together LLM, executor,
// and terminal components.
package core

// Interpreter holds the configuration and state for an Open Interpreter session.
type Interpreter struct {
	// TODO: Add fields:
	// - LLM client (llm.Client interface)
	// - Executor (executor.Executor interface)
	// - SystemMessage string
	// - Messages []messages.Message (conversation history)
	// - AutoRun bool (skip permission prompts)
	// - Model string
}

// New creates a new Interpreter with default settings.
func New() *Interpreter {
	// TODO: Initialize with defaults (model, system message, etc.)
	return &Interpreter{}
}

// Chat sends a user message and returns the assistant's response.
// This is the main entry point for a single turn of conversation.
func (i *Interpreter) Chat(userMessage string) error {
	// TODO: Implement conversation loop:
	// 1. Append user message to history
	// 2. Send to LLM (with tool definitions)
	// 3. If LLM returns tool call → execute via Executor
	// 4. Append tool result to history
	// 5. Loop back to step 2 until LLM returns final text
	return nil
}

// Reset clears the conversation history.
func (i *Interpreter) Reset() {
	// TODO: Clear messages slice
}
