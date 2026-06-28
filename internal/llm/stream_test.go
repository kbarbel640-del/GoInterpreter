package llm_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// makeOpenAIStreamServer creates a test SSE server for OpenAI-compatible streaming.
func makeOpenAIStreamServer(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, body)
	}))
}

// openAIStreamClient returns a Client pointing at the test server.
func openAIStreamClient(serverURL string) llm.Client {
	cfg := &utils.Config{
		Provider:    "openai",
		BaseURL:     serverURL,
		Model:       "test-model",
		MaxTokens:   100,
		Temperature: 0,
	}
	return llm.NewClient(cfg)
}

// ── OpenAI streaming tests ────────────────────────────────────────────────────

func TestOpenAIStream_TextAccumulation(t *testing.T) {
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\", world\"},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"!\"},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n" +
		"data: [DONE]\n"

	srv := makeOpenAIStreamServer(sse)
	defer srv.Close()

	ch, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "hi"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var text string
	for chunk := range ch {
		if chunk.Error != nil {
			t.Fatalf("chunk error: %v", chunk.Error)
		}
		text += chunk.Content
	}
	if text != "Hello, world!" {
		t.Errorf("accumulated text = %q, want %q", text, "Hello, world!")
	}
}

func TestOpenAIStream_ToolCallSingleChunk(t *testing.T) {
	// Tool call with complete arguments in one chunk (most common case).
	// JSON value for {"code":"ls"} encoded as a JSON string: {\"code\":\"ls\"}
	sse := "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"type\":\"function\",\"function\":{\"name\":\"run_shell\",\"arguments\":\"{\\\"code\\\":\\\"ls\\\"}\"}}]},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n" +
		"data: [DONE]\n"

	srv := makeOpenAIStreamServer(sse)
	defer srv.Close()

	ch, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "list files"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var finalChunk llm.StreamChunk
	for c := range ch {
		if c.Error != nil {
			t.Fatalf("chunk error: %v", c.Error)
		}
		if c.Done {
			finalChunk = c
		}
	}

	if len(finalChunk.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(finalChunk.ToolCalls))
	}
	tc := finalChunk.ToolCalls[0]
	if tc.ID != "call_1" {
		t.Errorf("tool call ID = %q, want call_1", tc.ID)
	}
	if tc.Function.Name != "run_shell" {
		t.Errorf("tool name = %q, want run_shell", tc.Function.Name)
	}
	want := `{"code":"ls"}`
	if tc.Function.Arguments != want {
		t.Errorf("arguments = %q, want %q", tc.Function.Arguments, want)
	}
}

func TestOpenAIStream_ToolCallFragmentedArgs(t *testing.T) {
	// Arguments sent across multiple SSE chunks (fragmentation in real streaming).
	// Each chunk's "arguments" field is a plain fragment (no special chars needed).
	sse := "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_2\",\"type\":\"function\",\"function\":{\"name\":\"run_shell\",\"arguments\":\"\"}}]},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\"hello\"}}]},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\" world\"}}]},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n" +
		"data: [DONE]\n"

	srv := makeOpenAIStreamServer(sse)
	defer srv.Close()

	ch, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "hi"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var finalChunk llm.StreamChunk
	for c := range ch {
		if c.Error != nil {
			t.Fatalf("chunk error: %v", c.Error)
		}
		if c.Done {
			finalChunk = c
		}
	}

	if len(finalChunk.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(finalChunk.ToolCalls))
	}
	if finalChunk.ToolCalls[0].Function.Arguments != "hello world" {
		t.Errorf("fragmented args = %q, want 'hello world'", finalChunk.ToolCalls[0].Function.Arguments)
	}
}

func TestOpenAIStream_TextBeforeTool(t *testing.T) {
	// LLM emits text, then a tool call in a later chunk — both must be captured.
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"I will run ls.\"},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_3\",\"type\":\"function\",\"function\":{\"name\":\"run_shell\",\"arguments\":\"ls\"}}]},\"finish_reason\":null}]}\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n" +
		"data: [DONE]\n"

	srv := makeOpenAIStreamServer(sse)
	defer srv.Close()

	ch, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "list files"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var text string
	var finalChunk llm.StreamChunk
	for c := range ch {
		if c.Error != nil {
			t.Fatalf("chunk error: %v", c.Error)
		}
		text += c.Content
		if c.Done {
			finalChunk = c
		}
	}

	if text != "I will run ls." {
		t.Errorf("text = %q, want 'I will run ls.'", text)
	}
	if len(finalChunk.ToolCalls) != 1 {
		t.Errorf("expected 1 tool call, got %d", len(finalChunk.ToolCalls))
	}
}

func TestOpenAIStream_CleanEOFWithoutDONE(t *testing.T) {
	// Stream ends without [DONE] — must return an error chunk, not silently succeed.
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"},\"finish_reason\":null}]}\n"

	srv := makeOpenAIStreamServer(sse)
	defer srv.Close()

	ch, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "hi"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() setup error: %v", err)
	}

	var sawError bool
	for c := range ch {
		if c.Error != nil {
			sawError = true
		}
	}
	if !sawError {
		t.Error("expected an error chunk for EOF without [DONE], got none")
	}
}

func TestOpenAIStream_ServerError401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"Invalid API key"}}`)
	}))
	defer srv.Close()

	_, err := openAIStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "hi"},
	}, nil)
	if err == nil {
		t.Fatal("expected error for 401 response, got nil")
	}
	if !strings.Contains(err.Error(), "401") && !strings.Contains(strings.ToLower(err.Error()), "invalid") {
		t.Errorf("error = %q — expected mention of 401 or 'invalid'", err.Error())
	}
}

// ── Anthropic streaming tests ─────────────────────────────────────────────────

func makeAnthropicStreamServer(events string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, events)
	}))
}

func anthropicStreamClient(serverURL string) llm.Client {
	cfg := &utils.Config{
		Provider:    "anthropic",
		BaseURL:     serverURL,
		Model:       "claude-3-5-sonnet",
		MaxTokens:   100,
		Temperature: 0,
		APIKey:      "test-key",
	}
	return llm.NewClient(cfg)
}

func TestAnthropicStream_TextAccumulation(t *testing.T) {
	// Anthropic uses event + data lines for text deltas.
	sse := "event: content_block_delta\n" +
		"data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\", world\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"!\"}}\n\n" +
		"event: message_stop\n" +
		"data: {\"type\":\"message_stop\"}\n\n"

	srv := makeAnthropicStreamServer(sse)
	defer srv.Close()

	ch, err := anthropicStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "hi"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var text string
	for chunk := range ch {
		if chunk.Error != nil {
			t.Fatalf("chunk error: %v", chunk.Error)
		}
		text += chunk.Content
		if chunk.Done {
			break
		}
	}
	if text != "Hello, world!" {
		t.Errorf("accumulated text = %q, want %q", text, "Hello, world!")
	}
}

func TestAnthropicStream_ToolCall(t *testing.T) {
	// Tool use start + json delta for Anthropic.
	sse := "event: content_block_start\n" +
		"data: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"tool_use\",\"id\":\"tool_1\",\"name\":\"run_shell\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"code\\\":\\\"ls\\\"}\"}}\n\n" +
		"event: message_stop\n" +
		"data: {\"type\":\"message_stop\"}\n\n"

	srv := makeAnthropicStreamServer(sse)
	defer srv.Close()

	ch, err := anthropicStreamClient(srv.URL).ChatStream(context.Background(), []llm.Message{
		{Role: "user", Content: "list files"},
	}, nil)
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var finalChunk llm.StreamChunk
	for c := range ch {
		if c.Error != nil {
			t.Fatalf("chunk error: %v", c.Error)
		}
		if c.Done {
			finalChunk = c
		}
	}

	if len(finalChunk.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(finalChunk.ToolCalls))
	}
	tc := finalChunk.ToolCalls[0]
	if tc.ID != "tool_1" {
		t.Errorf("tool call ID = %q, want tool_1", tc.ID)
	}
	if tc.Function.Name != "run_shell" {
		t.Errorf("tool name = %q, want run_shell", tc.Function.Name)
	}
	if tc.Function.Arguments != `{"code":"ls"}` {
		t.Errorf("arguments = %q, want {\"code\":\"ls\"}", tc.Function.Arguments)
	}
}
