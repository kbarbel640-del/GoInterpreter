// system_message.go defines the default system prompt for the interpreter.
// Equivalent of Python's default_system_message.py.
package core

// DefaultSystemMessage returns the system prompt that instructs the LLM
// how to behave as a code interpreter.
func DefaultSystemMessage() string {
	// TODO: Port the system message from Python
	// Key instructions:
	// - You are Open Interpreter, a code-executing assistant
	// - You can run code in the user's terminal
	// - Always confirm before executing code (unless auto_run)
	// - Use markdown code blocks for code
	return ""
}
