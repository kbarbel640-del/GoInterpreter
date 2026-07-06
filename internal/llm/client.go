// Package llm provides the LLM client interface and OpenAI-compatible implementation.
// Supports providers via registry: https://kbarbel640-del.github.io/ai-provider-registry/
// Includes native support for openai-style and anthropic (Claude).
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// Client defines the interface for LLM communication.
type Client interface {
	// Chat sends messages and returns a complete response.
	// Pass tools to enable tool/function calling; pass nil for plain chat.
	Chat(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error)

	// ChatStream sends messages and streams response chunks.
	// Each text token arrives as a StreamChunk with Content set.
	// The final chunk has Done=true and may have ToolCalls set.
	ChatStream(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error)
}

// OpenAIClient implements Client for OpenAI-compatible APIs (Big Pickle, GPT-4, etc.).
type OpenAIClient struct {
	config     *utils.Config
	httpClient *http.Client
	endpoint   string
}

// AnthropicClient implements Client for the native Anthropic (Claude) API.
type AnthropicClient struct {
	config     *utils.Config
	httpClient *http.Client
	endpoint   string
}

// NewClient creates a new LLM client from the application config.
func NewClient(cfg *utils.Config) Client {
	provider := strings.ToLower(cfg.Provider)

	switch provider {
	case "anthropic", "claude":
		baseURL := ensureAPIVersion(strings.TrimRight(cfg.BaseURL, "/"), "/v1")
		return &AnthropicClient{
			config:     cfg,
			httpClient: &http.Client{Timeout: 120 * time.Second},
			endpoint:   baseURL + "/messages",
		}
	case "ollama":
		return NewOllamaClient(cfg)
	default:
		baseURL := ensureAPIVersion(strings.TrimRight(cfg.BaseURL, "/"), "/v1")
		return &OpenAIClient{
			config:     cfg,
			httpClient: &http.Client{Timeout: 120 * time.Second},
			endpoint:   baseURL + "/chat/completions",
		}
	}
}

// ensureAPIVersion appends version to baseURL when it is missing.
// It keeps the URL unchanged if it already ends with version or a more specific path.
func ensureAPIVersion(baseURL, version string) string {
	if baseURL == "" {
		return version
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasSuffix(baseURL, version) {
		return baseURL
	}
	return baseURL + version
}

// ── OpenAI non-streaming ──────────────────────────────────────────────────────

func (c *OpenAIClient) Chat(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error) {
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
		fmt.Printf("  → [OpenAI] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages), len(tools))
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, classifyHTTPError(httpResp.StatusCode, respBody)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("invalid API response: %w", err)
	}
	if chatResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", chatResp.Error.Message)
	}
	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("API returned empty response")
	}

	choice := chatResp.Choices[0]
	return &Response{
		Content:      choice.Message.Content,
		FinishReason: choice.FinishReason,
		ToolCalls:    choice.Message.ToolCalls,
		Usage:        chatResp.Usage,
	}, nil
}

// ── OpenAI streaming (SSE) ────────────────────────────────────────────────────

func (c *OpenAIClient) ChatStream(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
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

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.config.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, classifyHTTPError(httpResp.StatusCode, b)
	}

	ch := make(chan StreamChunk, 32)

	go func() {
		defer close(ch)
		defer httpResp.Body.Close()

		// Accumulate tool call arguments by streaming index.
		type accumTC struct {
			id   string
			typ  string
			name string
			args strings.Builder
		}
		toolMap := map[int]*accumTC{}

		scanner := bufio.NewScanner(httpResp.Body)
		scanner.Buffer(make([]byte, 64*1024), 64*1024)
		sawDone := false

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				sawDone = true
				// Collect tool calls in sorted index order so partial fills at any index work.
				keys := make([]int, 0, len(toolMap))
				for k := range toolMap {
					keys = append(keys, k)
				}
				sort.Ints(keys)
				var toolCalls []ToolCall
				for _, k := range keys {
					tc := toolMap[k]
					toolCalls = append(toolCalls, ToolCall{
						ID:   tc.id,
						Type: tc.typ,
						Function: ToolCallFn{
							Name:      tc.name,
							Arguments: tc.args.String(),
						},
					})
				}
				ch <- StreamChunk{Done: true, ToolCalls: toolCalls}
				return
			}

			var chunk struct {
				Choices []struct {
					Delta struct {
						Content   string `json:"content"`
						ToolCalls []struct {
							Index    int    `json:"index"`
							ID       string `json:"id"`
							Type     string `json:"type"`
							Function struct {
								Name      string `json:"name"`
								Arguments string `json:"arguments"`
							} `json:"function"`
						} `json:"tool_calls"`
					} `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(data), &chunk); err != nil || len(chunk.Choices) == 0 {
				continue
			}

			delta := chunk.Choices[0].Delta
			if delta.Content != "" {
				ch <- StreamChunk{Content: delta.Content}
			}

			for _, tc := range delta.ToolCalls {
				if _, exists := toolMap[tc.Index]; !exists {
					toolMap[tc.Index] = &accumTC{id: tc.ID, typ: tc.Type, name: tc.Function.Name}
				}
				a := toolMap[tc.Index]
				if tc.ID != "" {
					a.id = tc.ID
				}
				if tc.Type != "" {
					a.typ = tc.Type
				}
				if tc.Function.Name != "" {
					a.name = tc.Function.Name
				}
				a.args.WriteString(tc.Function.Arguments)
			}
		}

		if err := scanner.Err(); err != nil {
			ch <- StreamChunk{Error: fmt.Errorf("reading stream: %w", err)}
		} else if !sawDone {
			ch <- StreamChunk{Error: fmt.Errorf("stream ended without [DONE] sentinel (truncated response)")}
		}
	}()

	return ch, nil
}

// ── Anthropic non-streaming ───────────────────────────────────────────────────

func (c *AnthropicClient) Chat(ctx context.Context, messages []Message, tools []ToolDef) (*Response, error) {
	reqBody, _ := buildAnthropicRequest(c.config, messages, tools, false)

	if c.config.Verbose {
		fmt.Printf("  → [Anthropic] %s | msgs: %d | tools: %d\n", c.config.Model, len(messages)-countSystem(messages), len(tools))
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	setAnthropicHeaders(httpReq, c.config.APIKey)

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, classifyHTTPError(httpResp.StatusCode, respBody)
	}

	var anthroResp struct {
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text,omitempty"`
			ID    string          `json:"id,omitempty"`
			Name  string          `json:"name,omitempty"`
			Input json.RawMessage `json:"input,omitempty"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
		Usage      struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respBody, &anthroResp); err != nil {
		return nil, fmt.Errorf("invalid response: %w", err)
	}

	var textContent string
	var toolCalls []ToolCall
	for _, block := range anthroResp.Content {
		switch block.Type {
		case "text":
			textContent += block.Text
		case "tool_use":
			toolCalls = append(toolCalls, ToolCall{
				ID:   block.ID,
				Type: "function",
				Function: ToolCallFn{
					Name:      block.Name,
					Arguments: string(block.Input),
				},
			})
		}
	}

	return &Response{
		Content:      textContent,
		FinishReason: anthroResp.StopReason,
		ToolCalls:    toolCalls,
		Usage: Usage{
			PromptTokens:     anthroResp.Usage.InputTokens,
			CompletionTokens: anthroResp.Usage.OutputTokens,
			TotalTokens:      anthroResp.Usage.InputTokens + anthroResp.Usage.OutputTokens,
		},
	}, nil
}

// ── Anthropic streaming (SSE) ─────────────────────────────────────────────────

func (c *AnthropicClient) ChatStream(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
	reqBody, _ := buildAnthropicRequest(c.config, messages, tools, true)

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	setAnthropicHeaders(httpReq, c.config.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, classifyHTTPError(httpResp.StatusCode, b)
	}

	ch := make(chan StreamChunk, 32)

	go func() {
		defer close(ch)
		defer httpResp.Body.Close()

		// Accumulate tool inputs by content block index.
		type accumTool struct {
			id   string
			name string
			args strings.Builder
		}
		toolMap := map[int]*accumTool{}

		scanner := bufio.NewScanner(httpResp.Body)
		scanner.Buffer(make([]byte, 64*1024), 64*1024)

		for scanner.Scan() {
			line := scanner.Text()

			// Skip event-type lines, only process data lines.
			if strings.HasPrefix(line, "event: ") || line == "" {
				continue
			}
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")

			var ev map[string]interface{}
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				continue
			}

			eventType, _ := ev["type"].(string)
			switch eventType {

			case "content_block_start":
				idx := int(jsonFloat(ev, "index"))
				block, _ := ev["content_block"].(map[string]interface{})
				blockType, _ := block["type"].(string)
				if blockType == "tool_use" {
					toolMap[idx] = &accumTool{
						id:   jsonStr(block, "id"),
						name: jsonStr(block, "name"),
					}
				}

			case "content_block_delta":
				idx := int(jsonFloat(ev, "index"))
				delta, _ := ev["delta"].(map[string]interface{})
				deltaType, _ := delta["type"].(string)
				switch deltaType {
				case "text_delta":
					text := jsonStr(delta, "text")
					if text != "" {
						ch <- StreamChunk{Content: text}
					}
				case "input_json_delta":
					partial := jsonStr(delta, "partial_json")
					if ta, ok := toolMap[idx]; ok {
						ta.args.WriteString(partial)
					}
				}

			case "message_stop":
				keys := make([]int, 0, len(toolMap))
				for k := range toolMap {
					keys = append(keys, k)
				}
				sort.Ints(keys)
				var toolCalls []ToolCall
				for _, k := range keys {
					ta := toolMap[k]
					toolCalls = append(toolCalls, ToolCall{
						ID:   ta.id,
						Type: "function",
						Function: ToolCallFn{
							Name:      ta.name,
							Arguments: ta.args.String(),
						},
					})
				}
				ch <- StreamChunk{Done: true, ToolCalls: toolCalls}
				return
			}
		}

		if err := scanner.Err(); err != nil {
			ch <- StreamChunk{Error: fmt.Errorf("reading stream: %w", err)}
		}
	}()

	return ch, nil
}

// ── Shared Anthropic helpers ──────────────────────────────────────────────────

// buildAnthropicRequest converts messages + tools into the Anthropic API request body.
// Returns the request map and the extracted system prompt (for logging only).
func buildAnthropicRequest(cfg *utils.Config, messages []Message, tools []ToolDef, stream bool) (map[string]interface{}, string) {
	var system string
	var anthroMsgs []map[string]interface{}

	for _, m := range messages {
		if m.Role == "system" {
			system = m.Content
			continue
		}
		if m.Role == "tool" {
			anthroMsgs = append(anthroMsgs, map[string]interface{}{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type":        "tool_result",
						"tool_use_id": m.ToolCallID,
						"content":     m.Content,
					},
				},
			})
			continue
		}
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			blocks := []map[string]interface{}{}
			if m.Content != "" {
				blocks = append(blocks, map[string]interface{}{"type": "text", "text": m.Content})
			}
			for _, tc := range m.ToolCalls {
				var args interface{}
				_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
				blocks = append(blocks, map[string]interface{}{
					"type":  "tool_use",
					"id":    tc.ID,
					"name":  tc.Function.Name,
					"input": args,
				})
			}
			anthroMsgs = append(anthroMsgs, map[string]interface{}{"role": "assistant", "content": blocks})
			continue
		}
		anthroMsgs = append(anthroMsgs, map[string]interface{}{"role": m.Role, "content": m.Content})
	}

	req := map[string]interface{}{
		"model":       cfg.Model,
		"messages":    anthroMsgs,
		"max_tokens":  cfg.MaxTokens,
		"temperature": cfg.Temperature,
		"stream":      stream,
	}
	if system != "" {
		req["system"] = system
	}
	if len(tools) > 0 {
		anthroTools := make([]map[string]interface{}, len(tools))
		for i, t := range tools {
			anthroTools[i] = map[string]interface{}{
				"name":         t.Function.Name,
				"description":  t.Function.Description,
				"input_schema": t.Function.Parameters,
			}
		}
		req["tools"] = anthroTools
	}
	return req, system
}

// anthropicAPIVersion is the stable Anthropic API version header value.
// See https://docs.anthropic.com/en/api/versioning — "2023-06-01" is the
// long-lived stable version supported by all current Claude models.
const anthropicAPIVersion = "2023-06-01"

func setAnthropicHeaders(req *http.Request, apiKey string) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", anthropicAPIVersion)
}

// ── Error classification ──────────────────────────────────────────────────────

func classifyHTTPError(status int, body []byte) error {
	var errResp struct {
		Error struct{ Message string `json:"message"` } `json:"error"`
	}
	detail := ""
	if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
		detail = ": " + errResp.Error.Message
	}
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("invalid API key (401)%s", detail)
	case http.StatusForbidden:
		return fmt.Errorf("access denied (403)%s", detail)
	case http.StatusTooManyRequests:
		return fmt.Errorf("rate limit exceeded (429)%s", detail)
	case http.StatusNotFound:
		return fmt.Errorf("endpoint not found (404) — check base_url%s", detail)
	case http.StatusBadRequest:
		return fmt.Errorf("bad request (400)%s", detail)
	default:
		if status >= 500 {
			return fmt.Errorf("API server error (%d)%s", status, detail)
		}
		return fmt.Errorf("API error (%d)%s", status, detail)
	}
}

// ── JSON helpers ──────────────────────────────────────────────────────────────

func jsonStr(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func jsonFloat(m map[string]interface{}, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

func countSystem(msgs []Message) int {
	n := 0
	for _, m := range msgs {
		if m.Role == "system" {
			n++
		}
	}
	return n
}
