// Package llm provides the LLM client interface and OpenAI-compatible implementation.
// Default provider: Big Pickle via OpenCode Zen.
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

	"github.com/openinterpreter/openinterpreter-go/internal/utils"
)

// Client defines the interface for LLM communication.
type Client interface {
	// Chat sends messages and returns a complete response.
	Chat(ctx context.Context, messages []Message) (*Response, error)

	// ChatStream sends messages and streams response chunks via a channel.
	ChatStream(ctx context.Context, messages []Message) (<-chan StreamChunk, error)
}

// OpenAIClient implements Client for OpenAI-compatible APIs (Big Pickle, GPT-4, etc.).
type OpenAIClient struct {
	config     *utils.Config
	httpClient *http.Client
	endpoint   string // full URL: baseURL + "/chat/completions"
}

// NewClient creates a new LLM client from the application config.
func NewClient(cfg *utils.Config) Client {
	baseURL := strings.TrimRight(cfg.OpenCodeAPIURL, "/")
	return &OpenAIClient{
		config:     cfg,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		endpoint:   baseURL + "/chat/completions",
	}
}

// Chat sends a non-streaming chat completion request.
func (c *OpenAIClient) Chat(ctx context.Context, messages []Message) (*Response, error) {
	req := ChatRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
		TopP:        c.config.TopP,
		Stream:      false,
	}

	if c.config.Verbose {
		fmt.Printf("  → Calling %s API...\n", c.config.Model)
		fmt.Printf("    Model: %s\n", c.config.Model)
		fmt.Printf("    Messages: %d\n", len(messages))
		fmt.Printf("    Tokens: max %d\n", c.config.MaxTokens)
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

	// Handle HTTP errors
	if httpResp.StatusCode != http.StatusOK {
		return nil, classifyHTTPError(httpResp.StatusCode, respBody)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("invalid API response: %w", err)
	}

	// Check for API-level error in response body
	if chatResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("API returned empty response (no choices)")
	}

	result := &Response{
		Content:      chatResp.Choices[0].Message.Content,
		FinishReason: chatResp.Choices[0].FinishReason,
		Usage:        chatResp.Usage,
	}

	if c.config.Verbose {
		fmt.Printf("  ← Response received (%d tokens)\n", chatResp.Usage.CompletionTokens)
	}

	return result, nil
}

// ChatStream sends a streaming chat completion request.
// Not yet implemented — returns an error.
func (c *OpenAIClient) ChatStream(ctx context.Context, messages []Message) (<-chan StreamChunk, error) {
	return nil, fmt.Errorf("streaming not implemented yet")
}

// classifyHTTPError returns a user-friendly error for common HTTP status codes.
func classifyHTTPError(status int, body []byte) error {
	// Try to extract error message from response body
	var errResp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	detail := ""
	if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
		detail = ": " + errResp.Error.Message
	}

	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("invalid API key (401 Unauthorized)%s", detail)
	case http.StatusForbidden:
		return fmt.Errorf("access denied (403 Forbidden)%s", detail)
	case http.StatusTooManyRequests:
		return fmt.Errorf("rate limit exceeded, try again later (429)%s", detail)
	case http.StatusNotFound:
		return fmt.Errorf("API endpoint not found (404) — check opencode_api_url in config%s", detail)
	case http.StatusBadRequest:
		return fmt.Errorf("bad request (400)%s", detail)
	default:
		if status >= 500 {
			return fmt.Errorf("API server error (%d)%s", status, detail)
		}
		return fmt.Errorf("API error (%d)%s", status, detail)
	}
}
