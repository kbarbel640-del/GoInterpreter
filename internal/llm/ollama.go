// Package llm provides Ollama client for local LLM inference.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// OllamaClient implements Client for the Ollama API.
// Ollama is a local LLM runtime: https://ollama.ai
// It provides a simple OpenAI-compatible API endpoint at /v1/chat/completions
// but also has its own native API at /api/chat.
type OllamaClient struct {
	config     *utils.Config
	httpClient *http.Client
	endpoint   string
	useNative  bool // Use native Ollama API (/api/chat) instead of OpenAI-compatible (/v1/chat/completions)
}

// NewOllamaClient creates a new Ollama client.
func NewOllamaClient(cfg *utils.Config) *OllamaClient {
	// Check if we should use native Ollama API or OpenAI-compatible endpoint
	// Native API is at /api/chat, OpenAI-compatible is at /v1/chat/completions
	useNative := true // Default to native API for better Ollama support

	baseURL := normalizeOllamaBaseURL(cfg.BaseURL)
	var endpoint string
	if useNative {
		endpoint = baseURL + "/api/chat"
	} else {
		endpoint = baseURL + "/v1/chat/completions"
	}

	return &OllamaClient{
		config:     cfg,
		httpClient: &http.Client{Timeout: 120 * time.Second},
		endpoint:   endpoint,
		useNative:  useNative,
	}
}

// ollamaPathSuffixes are the known API endpoint paths that may already be
// present on a configured base URL. They are reduced away (longest first) so the
// client can append exactly one correct endpoint path afterwards.
var ollamaPathSuffixes = []string{
	"/v1/chat/completions",
	"/api/chat/completions",
	"/api/chat",
	"/api/generate",
	"/v1",
	"/api",
}

// normalizeOllamaBaseURL reduces any configured base URL to the bare host root
// (scheme + host + any non-API sub-path) so that NewOllamaClient can append the
// correct endpoint path exactly once.
//
// This is robust to the common ways users provide the URL, all of which used to
// produce a doubled path (e.g. "/api/chat/api/chat" → 404):
//   - "http://localhost:11434"                     (default)
//   - "http://localhost:11434/v1"                  (OpenAI-compat base)
//   - "http://localhost:11434/api/chat"            (full native endpoint)
//   - "https://ollama.com/api"                     (Ollama Cloud, as documented)
//   - "https://proxy.example/ollama"               (reverse-proxy sub-path, kept)
func normalizeOllamaBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "http://localhost:11434"
	}
	base := strings.TrimRight(raw, "/")

	// Strip a single known API suffix (longest match first). Arbitrary
	// sub-paths (reverse proxies) are intentionally preserved.
	for _, s := range ollamaPathSuffixes {
		if strings.HasSuffix(base, s) {
			base = strings.TrimRight(strings.TrimSuffix(base, s), "/")
			break
		}
	}

	if base == "" {
		return "http://localhost:11434"
	}
	return base
}

// ollamaToolCall mirrors the tool_call structure in Ollama's native responses.
// Unlike OpenAI, Ollama encodes "arguments" as a JSON object (not a string) and
// usually omits an "id".
type ollamaToolCall struct {
	ID       string `json:"id,omitempty"`
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

// buildOllamaMessages converts internal messages to Ollama's native chat format,
// preserving assistant tool_calls and tool results so multi-step tool calling
// works across loop iterations.
func buildOllamaMessages(messages []Message) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(messages))
	for _, m := range messages {
		om := map[string]interface{}{
			"role":    m.Role,
			"content": m.Content,
		}
		if len(m.ToolCalls) > 0 {
			calls := make([]map[string]interface{}, 0, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				var args interface{}
				if tc.Function.Arguments != "" {
					_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
				}
				if args == nil {
					args = map[string]interface{}{}
				}
				calls = append(calls, map[string]interface{}{
					"function": map[string]interface{}{
						"name":      tc.Function.Name,
						"arguments": args,
					},
				})
			}
			om["tool_calls"] = calls
		}
		out = append(out, om)
	}
	return out
}

// ollamaToolCallsToStd converts Ollama's native tool_calls (arguments as a JSON
// object) into the standard ToolCall shape (arguments as a JSON string). Ollama
// does not assign tool-call IDs, so a synthetic one is generated per index to
// keep the interpreter's tool-result bookkeeping consistent.
func ollamaToolCallsToStd(raw []ollamaToolCall) []ToolCall {
	if len(raw) == 0 {
		return nil
	}
	calls := make([]ToolCall, 0, len(raw))
	for i, tc := range raw {
		id := tc.ID
		if id == "" {
			id = fmt.Sprintf("ollama_call_%d", i)
		}
		args := string(tc.Function.Arguments)
		if args == "" {
			args = "{}"
		}
		calls = append(calls, ToolCall{
			ID:   id,
			Type: "function",
			Function: ToolCallFn{
				Name:      tc.Function.Name,
				Arguments: args,
			},
		})
	}
	return calls
}

// Chat sends messages to Ollama and returns a response.
func (c *OllamaClient) Chat(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error) {
	if c.useNative {
		return c.chatNative(ctx, messages, tools)
	}
	return c.chatOpenAICompatible(ctx, messages, tools)
}

// ChatStream streams a response from Ollama.
func (c *OllamaClient) ChatStream(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
	if c.useNative {
		return c.chatStreamNative(ctx, messages, tools)
	}
	return c.chatStreamOpenAICompatible(ctx, messages, tools)
}

// chatNative uses Ollama's native API format.
func (c *OllamaClient) chatNative(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error) {
	req := map[string]interface{}{
		"model":    c.config.Model,
		"messages": buildOllamaMessages(messages),
		"stream":   false,
	}
	if len(tools) > 0 {
		req["tools"] = tools
	}

	// Add Ollama-specific parameters
	if c.config.Temperature > 0 {
		req["temperature"] = c.config.Temperature
	}
	if c.config.TopP > 0 {
		req["top_p"] = c.config.TopP
	}
	if c.config.MaxTokens > 0 {
		req["max_tokens"] = c.config.MaxTokens
	}

	if c.config.Verbose {
		fmt.Printf("  → [Ollama] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages), len(tools))
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling Ollama request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating Ollama request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ollama API error (%d): %s", resp.StatusCode, string(body))
	}

	var ollamaResp struct {
		Model     string `json:"model"`
		CreatedAt string `json:"created_at"`
		Message   struct {
			Role      string           `json:"role"`
			Content   string           `json:"content"`
			ToolCalls []ollamaToolCall `json:"tool_calls"`
		} `json:"message"`
		Done            bool `json:"done"`
		PromptEvalCount int  `json:"prompt_eval_count"`
		EvalCount       int  `json:"eval_count"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("decoding Ollama response: %w", err)
	}

	// Convert to standard Response format.
	return &Response{
		Content:      ollamaResp.Message.Content,
		FinishReason: "stop",
		ToolCalls:    ollamaToolCallsToStd(ollamaResp.Message.ToolCalls),
		Usage: Usage{
			PromptTokens:     ollamaResp.PromptEvalCount,
			CompletionTokens: ollamaResp.EvalCount,
			TotalTokens:      ollamaResp.PromptEvalCount + ollamaResp.EvalCount,
		},
	}, nil
}

// chatStreamNative streams a response using Ollama's native API.
func (c *OllamaClient) chatStreamNative(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
	req := map[string]interface{}{
		"model":    c.config.Model,
		"messages": buildOllamaMessages(messages),
		"stream":   true,
	}
	if len(tools) > 0 {
		req["tools"] = tools
	}

	if c.config.Temperature > 0 {
		req["temperature"] = c.config.Temperature
	}
	if c.config.TopP > 0 {
		req["top_p"] = c.config.TopP
	}
	if c.config.MaxTokens > 0 {
		req["max_tokens"] = c.config.MaxTokens
	}

	if c.config.Verbose {
		fmt.Printf("  → [Ollama Stream] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages), len(tools))
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling Ollama request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating Ollama request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Ollama request failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("Ollama API error (%d): %s", resp.StatusCode, string(body))
	}

	ch := make(chan StreamChunk)
	go func() {
		defer close(ch)
		defer resp.Body.Close() // close inside the goroutine — the stream outlives this call

		decoder := json.NewDecoder(resp.Body)
		// Ollama streams tool_calls as complete objects (not token-by-token),
		// usually attached to the final chunk. Accumulate them across chunks.
		var toolCalls []ollamaToolCall
		for {
			var chunk struct {
				Message struct {
					Role      string           `json:"role"`
					Content   string           `json:"content"`
					ToolCalls []ollamaToolCall `json:"tool_calls"`
				} `json:"message"`
				Done            bool `json:"done"`
				PromptEvalCount int  `json:"prompt_eval_count"`
				EvalCount       int  `json:"eval_count"`
			}

			if err := decoder.Decode(&chunk); err != nil {
				if err == io.EOF {
					break
				}
				ch <- StreamChunk{Error: err}
				return
			}

			if len(chunk.Message.ToolCalls) > 0 {
				toolCalls = append(toolCalls, chunk.Message.ToolCalls...)
			}

			if chunk.Done {
				ch <- StreamChunk{
					Content:   chunk.Message.Content,
					Done:      true,
					ToolCalls: ollamaToolCallsToStd(toolCalls),
					Usage: Usage{
						PromptTokens:     chunk.PromptEvalCount,
						CompletionTokens: chunk.EvalCount,
						TotalTokens:      chunk.PromptEvalCount + chunk.EvalCount,
					},
				}
				break
			}

			ch <- StreamChunk{
				Content: chunk.Message.Content,
				Done:    false,
			}
		}
	}()

	return ch, nil
}

// chatOpenAICompatible uses Ollama's OpenAI-compatible API format.
func (c *OllamaClient) chatOpenAICompatible(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error) {
	req := ChatRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
		TopP:        c.config.TopP,
	}
	if len(tools) > 0 {
		req.Tools = tools
		req.ToolChoice = "auto"
	}

	if c.config.Verbose {
		fmt.Printf("  → [Ollama OpenAI] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages), len(tools))
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling Ollama OpenAI request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating Ollama OpenAI request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	// Ollama doesn't require API key for local use
	// httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Ollama OpenAI request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ollama OpenAI API error (%d): %s", resp.StatusCode, string(body))
	}

	var openAIResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
		return nil, fmt.Errorf("decoding Ollama OpenAI response: %w", err)
	}

	// Convert ChatResponse to Response
	var response Response
	if len(openAIResp.Choices) > 0 {
		response.Content = openAIResp.Choices[0].Message.Content
		response.FinishReason = openAIResp.Choices[0].FinishReason
		response.ToolCalls = openAIResp.Choices[0].Message.ToolCalls
	}
	response.Usage = openAIResp.Usage
	
	return &response, nil
}

// chatStreamOpenAICompatible streams using Ollama's OpenAI-compatible API.
func (c *OllamaClient) chatStreamOpenAICompatible(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
	req := ChatRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
		TopP:        c.config.TopP,
		Stream:      true,
	}
	if len(tools) > 0 {
		req.Tools = tools
		req.ToolChoice = "auto"
	}

	if c.config.Verbose {
		fmt.Printf("  → [Ollama OpenAI Stream] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages), len(tools))
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling Ollama OpenAI request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating Ollama OpenAI request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Ollama OpenAI request failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("Ollama OpenAI API error (%d): %s", resp.StatusCode, string(body))
	}

	// Parse the OpenAI-compatible stream manually
	ch := make(chan StreamChunk)
	go func() {
		defer close(ch)
		defer resp.Body.Close() // close inside the goroutine — the stream outlives this call

		decoder := json.NewDecoder(resp.Body)
		for {
			var chunk ChatResponse
			if err := decoder.Decode(&chunk); err != nil {
				if err == io.EOF {
					break
				}
				ch <- StreamChunk{Error: err}
				return
			}
			
			if len(chunk.Choices) > 0 {
				content := chunk.Choices[0].Message.Content
				if content != "" {
					ch <- StreamChunk{
						Content: content,
						Done:    false,
					}
				}
				if chunk.Choices[0].FinishReason != "" {
					ch <- StreamChunk{
						Content:   chunk.Choices[0].Message.Content,
						Done:      true,
						ToolCalls: chunk.Choices[0].Message.ToolCalls,
						Usage:     chunk.Usage,
					}
					break
				}
			}
		}
	}()
	
	return ch, nil
}
