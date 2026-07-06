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

// normalizeOllamaBaseURL strips a trailing /v1 path so that the Ollama client
// can append the correct endpoint path (/api/chat or /v1/chat/completions).
func normalizeOllamaBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "http://localhost:11434"
	}
	baseURL := strings.TrimRight(raw, "/")
	baseURL = strings.TrimSuffix(baseURL, "/v1")
	return baseURL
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
	// Convert messages to Ollama format
	ollamaMessages := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		ollamaMsg := map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		}
		// Ollama doesn't support tool calls in the same way, so we ignore tools for now
		ollamaMessages[i] = ollamaMsg
	}

	req := map[string]interface{}{
		"model":    c.config.Model,
		"messages": ollamaMessages,
		"stream":   false,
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
		fmt.Printf("  → [Ollama] %s | msgs: %d\n", c.config.Model, len(messages))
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
		Model      string `json:"model"`
		CreatedAt  string `json:"created_at"`
		Message    struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		Done       bool   `json:"done"`
		TotalDone bool   `json:"total_done"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("decoding Ollama response: %w", err)
	}

	// Convert to standard Response format
	return &Response{
		Content:      ollamaResp.Message.Content,
		FinishReason: "stop",
		Usage:        Usage{}, // Ollama doesn't provide usage stats in the same way
	}, nil
}

// chatStreamNative streams a response using Ollama's native API.
func (c *OllamaClient) chatStreamNative(ctx context.Context, messages []Message, tools []ToolDef) (<-chan StreamChunk, error) {
	// Convert messages to Ollama format
	ollamaMessages := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		ollamaMsg := map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		}
		ollamaMessages[i] = ollamaMsg
	}

	req := map[string]interface{}{
		"model":    c.config.Model,
		"messages": ollamaMessages,
		"stream":   true,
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
		fmt.Printf("  → [Ollama Stream] %s | msgs: %d\n", c.config.Model, len(messages))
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

	ch := make(chan StreamChunk)
	go func() {
		defer close(ch)
		
		decoder := json.NewDecoder(resp.Body)
		for {
			var chunk struct {
				Model      string `json:"model"`
				CreatedAt  string `json:"created_at"`
				Message    struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"message"`
				Done bool `json:"done"`
			}
			
			if err := decoder.Decode(&chunk); err != nil {
				if err == io.EOF {
					break
				}
				ch <- StreamChunk{Error: err}
				return
			}
			
			if chunk.Done {
				ch <- StreamChunk{
					Content: chunk.Message.Content,
					Done:    true,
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
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ollama OpenAI API error (%d): %s", resp.StatusCode, string(body))
	}

	// Parse the OpenAI-compatible stream manually
	ch := make(chan StreamChunk)
	go func() {
		defer close(ch)
		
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
