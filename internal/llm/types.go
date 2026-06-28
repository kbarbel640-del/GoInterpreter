// Package llm defines the request/response types for OpenAI-compatible LLM APIs.
package llm

// Message represents a single message in a chat conversation.
// Supports plain text, assistant tool calls, and tool results.
type Message struct {
	Role       string     `json:"role"`                   // "user", "assistant", "system", "tool"
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // assistant → LLM wants to call tools
	ToolCallID string     `json:"tool_call_id,omitempty"` // tool → which call this result belongs to
}

// ToolDef is the tool definition sent to the LLM in a request.
type ToolDef struct {
	Type     string       `json:"type"` // always "function"
	Function ToolFunction `json:"function"`
}

// ToolFunction describes a callable function for the LLM.
type ToolFunction struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"` // JSON Schema object
}

// ToolCall represents a tool invocation returned by the LLM.
type ToolCall struct {
	ID       string     `json:"id"`
	Type     string     `json:"type"` // "function"
	Function ToolCallFn `json:"function"`
}

// ToolCallFn holds the name and JSON-encoded arguments of a tool call.
type ToolCallFn struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// ChatRequest is the payload sent to the /chat/completions endpoint.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	TopP        float64   `json:"top_p,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
	Tools       []ToolDef `json:"tools,omitempty"`
	ToolChoice  string    `json:"tool_choice,omitempty"` // "auto" when tools are provided
}

// ChatResponse is the full response from the /chat/completions endpoint.
type ChatResponse struct {
	ID      string    `json:"id"`
	Object  string    `json:"object"`
	Created int64     `json:"created"`
	Model   string    `json:"model"`
	Choices []Choice  `json:"choices"`
	Usage   Usage     `json:"usage"`
	Error   *APIError `json:"error,omitempty"`
}

// Choice represents a single completion choice.
type Choice struct {
	Index        int           `json:"index"`
	Message      ChoiceMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

// ChoiceMessage is the message within a choice, including optional tool calls.
type ChoiceMessage struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// Usage tracks token consumption.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// APIError represents an error returned by the API.
type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

// Response is the simplified result returned to callers.
type Response struct {
	Content      string
	FinishReason string
	ToolCalls    []ToolCall
	Usage        Usage
}

// StreamChunk represents a single chunk in a streaming response.
// Content chunks arrive incrementally. The final chunk has Done=true and
// may contain ToolCalls if the LLM wants to invoke a tool instead of returning text.
type StreamChunk struct {
	Content   string
	ToolCalls []ToolCall // non-empty on final Done chunk when LLM wants tool calls
	Usage     Usage      // on final Done chunk
	Done      bool
	Error     error
}
