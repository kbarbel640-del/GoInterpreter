package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

func TestClassifyHTTPError(t *testing.T) {
	tests := []struct {
		status int
		body   string
		want   string
	}{
		{401, `{"error":{"message":"bad key"}}`, "invalid API key (401): bad key"},
		{403, "", "access denied (403)"},
		{429, "", "rate limit exceeded (429)"},
		{404, "", "endpoint not found (404) — check base_url"},
		{400, `{"error":{"message":"bad"}}`, "bad request (400): bad"},
		{500, "", "API server error (500)"},
		{418, "", "API error (418)"},
	}

	for _, tt := range tests {
		err := classifyHTTPError(tt.status, []byte(tt.body))
		if err == nil || err.Error() != tt.want {
			t.Errorf("classifyHTTPError(%d, %q) = %v, want %q", tt.status, tt.body, err, tt.want)
		}
	}
}

func TestChatRequestSerialization(t *testing.T) {
	req := ChatRequest{
		Model:       "test-model",
		Messages:    []Message{{Role: "user", Content: "hi"}},
		MaxTokens:   100,
		Temperature: 0.5,
		Tools:       []ToolDef{{Type: "function", Function: ToolFunction{Name: "foo"}}},
		ToolChoice:  "auto",
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	if got["model"] != "test-model" {
		t.Errorf("model = %v", got["model"])
	}
	if len(got["tools"].([]interface{})) != 1 {
		t.Error("tools not serialized")
	}
}

func TestNewClient_ProviderSelection(t *testing.T) {
	cfg := &utils.Config{Provider: "anthropic", BaseURL: "https://api.anthropic.com/v1", Model: "claude-3"}
	c := NewClient(cfg)
	if _, ok := c.(*AnthropicClient); !ok {
		t.Error("expected AnthropicClient for anthropic")
	}

	cfg.Provider = "groq"
	c = NewClient(cfg)
	if _, ok := c.(*OpenAIClient); !ok {
		t.Error("expected OpenAIClient for groq")
	}
}

func TestNewClient_OllamaBaseURLNormalization(t *testing.T) {
	cfg := &utils.Config{Provider: "ollama", BaseURL: "http://localhost:11434/v1", Model: "qwen2.5-coder:14b"}
	c := NewClient(cfg)
	oc, ok := c.(*OllamaClient)
	if !ok {
		t.Fatal("expected OllamaClient for ollama")
	}
	if !strings.HasSuffix(oc.endpoint, "/api/chat") {
		t.Errorf("expected Ollama endpoint to end with /api/chat, got %q", oc.endpoint)
	}
	if strings.Contains(oc.endpoint, "/v1/api/chat") {
		t.Errorf("Ollama endpoint should not contain /v1/api/chat, got %q", oc.endpoint)
	}
}

func TestNewClient_AnthropicBaseURLNormalization(t *testing.T) {
	cfg := &utils.Config{Provider: "anthropic", BaseURL: "https://api.anthropic.com", Model: "claude-3"}
	c := NewClient(cfg)
	ac, ok := c.(*AnthropicClient)
	if !ok {
		t.Fatal("expected AnthropicClient for anthropic")
	}
	if !strings.HasSuffix(ac.endpoint, "/v1/messages") {
		t.Errorf("expected Anthropic endpoint to end with /v1/messages, got %q", ac.endpoint)
	}
}

func TestNewClient_OpenAIBaseURLNormalization(t *testing.T) {
	cfg := &utils.Config{Provider: "openai", BaseURL: "https://api.openai.com", Model: "gpt-4o"}
	c := NewClient(cfg)
	oc, ok := c.(*OpenAIClient)
	if !ok {
		t.Fatal("expected OpenAIClient for openai")
	}
	if !strings.HasSuffix(oc.endpoint, "/v1/chat/completions") {
		t.Errorf("expected OpenAI endpoint to end with /v1/chat/completions, got %q", oc.endpoint)
	}
}

// Simple mock server test for error path
func TestOpenAIClient_ErrorHandling(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":{"message":"invalid"}}`))
	}))
	defer ts.Close()

	cfg := &utils.Config{BaseURL: ts.URL, Model: "test"}
	c := &OpenAIClient{config: cfg, httpClient: ts.Client(), endpoint: ts.URL + "/chat/completions"}

	_, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid API key") {
		t.Errorf("got %q", err.Error())
	}
}
