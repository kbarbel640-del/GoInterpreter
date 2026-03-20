// respond.go handles streaming LLM responses and processing tool calls.
// Equivalent of Python's respond.py — the generator that yields response chunks.
package core

// Respond sends the current conversation to the LLM and processes the response.
// It handles the loop of: get LLM response → execute tool calls → continue.
func (i *Interpreter) Respond() error {
	// TODO: Implement response streaming:
	// 1. Convert messages to OpenAI format
	// 2. Call LLM with streaming
	// 3. Yield text chunks to terminal
	// 4. If tool call received, execute and loop
	return nil
}
