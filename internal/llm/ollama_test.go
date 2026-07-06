package llm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// TestNormalizeOllamaBaseURL_ReducesToHostRoot guards against the doubled-path
// 404 (e.g. "/api/chat/api/chat"): every accepted base form must reduce to the
// host root so the client appends exactly one endpoint path.
func TestNormalizeOllamaBaseURL_ReducesToHostRoot(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", "http://localhost:11434"},
		{"http://localhost:11434", "http://localhost:11434"},
		{"http://localhost:11434/", "http://localhost:11434"},
		{"http://localhost:11434/v1", "http://localhost:11434"},
		{"http://localhost:11434/api", "http://localhost:11434"},
		{"http://localhost:11434/api/chat", "http://localhost:11434"},
		{"http://localhost:11434/api/chat/", "http://localhost:11434"},
		{"http://localhost:11434/api/generate", "http://localhost:11434"},
		{"http://localhost:11434/v1/chat/completions", "http://localhost:11434"},
		{"http://localhost:11434/api/chat/completions", "http://localhost:11434"},
		{"https://ollama.com/api", "https://ollama.com"},        // Cloud, as documented
		{"https://proxy.example/ollama", "https://proxy.example/ollama"}, // reverse-proxy sub-path kept
	}
	for _, c := range cases {
		if got := normalizeOllamaBaseURL(c.in); got != c.want {
			t.Errorf("normalizeOllamaBaseURL(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestOllamaEndpoint_NeverDoublesPath asserts the constructed endpoint is always
// exactly one "/api/chat", regardless of how the base URL was provided.
func TestOllamaEndpoint_NeverDoublesPath(t *testing.T) {
	for _, base := range []string{
		"http://localhost:11434",
		"http://localhost:11434/v1",
		"http://localhost:11434/api",
		"http://localhost:11434/api/chat",
		"https://ollama.com/api",
	} {
		c := NewOllamaClient(&utils.Config{Provider: "ollama", BaseURL: base, Model: "m:tag"})
		if strings.Count(c.endpoint, "/api/chat") != 1 {
			t.Errorf("base %q → endpoint %q must contain exactly one /api/chat", base, c.endpoint)
		}
	}
}

// TestBuildOllamaMessages_PreservesToolCallsAndResults verifies that assistant
// tool calls survive conversion (arguments as a JSON object) and tool results
// keep the "tool" role — the prerequisite for multi-step tool calling.
func TestBuildOllamaMessages_PreservesToolCallsAndResults(t *testing.T) {
	msgs := []Message{
		{Role: "user", Content: "list files"},
		{Role: "assistant", Content: "", ToolCalls: []ToolCall{{
			ID:       "x",
			Type:     "function",
			Function: ToolCallFn{Name: "run_shell", Arguments: `{"code":"ls"}`},
		}}},
		{Role: "tool", Content: "file1\nfile2", ToolCallID: "x"},
	}

	out := buildOllamaMessages(msgs)
	if len(out) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(out))
	}

	// Assistant message must carry tool_calls with arguments as an OBJECT.
	blob, _ := json.Marshal(out[1])
	s := string(blob)
	if !strings.Contains(s, `"tool_calls"`) {
		t.Errorf("assistant message missing tool_calls: %s", s)
	}
	if !strings.Contains(s, `"name":"run_shell"`) {
		t.Errorf("tool call missing name: %s", s)
	}
	// Object form (not a JSON string) — must contain {"code":"ls"} unescaped.
	if !strings.Contains(s, `"arguments":{"code":"ls"}`) {
		t.Errorf("arguments must be a JSON object, got: %s", s)
	}

	if out[2]["role"] != "tool" {
		t.Errorf("tool result role = %v, want tool", out[2]["role"])
	}
	if out[2]["content"] != "file1\nfile2" {
		t.Errorf("tool result content = %v", out[2]["content"])
	}
}

// TestOllamaToolCallsToStd_SyntheticIDAndStringArgs verifies Ollama's native
// tool_calls (object args, no id) become standard ToolCalls (string args, id).
func TestOllamaToolCallsToStd_SyntheticIDAndStringArgs(t *testing.T) {
	var tc ollamaToolCall
	tc.Function.Name = "run_shell"
	tc.Function.Arguments = json.RawMessage(`{"code":"ls"}`)

	std := ollamaToolCallsToStd([]ollamaToolCall{tc})
	if len(std) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(std))
	}
	if std[0].ID != "ollama_call_0" {
		t.Errorf("synthetic ID = %q, want ollama_call_0", std[0].ID)
	}
	if std[0].Type != "function" {
		t.Errorf("type = %q, want function", std[0].Type)
	}
	if std[0].Function.Name != "run_shell" {
		t.Errorf("name = %q", std[0].Function.Name)
	}
	if std[0].Function.Arguments != `{"code":"ls"}` {
		t.Errorf("arguments = %q, want string form", std[0].Function.Arguments)
	}
}

// TestOllamaToolCallsToStd_EmptyArgsAndNil covers the degenerate cases.
func TestOllamaToolCallsToStd_EmptyArgsAndNil(t *testing.T) {
	if got := ollamaToolCallsToStd(nil); got != nil {
		t.Errorf("nil input should yield nil, got %v", got)
	}

	var tc ollamaToolCall
	tc.Function.Name = "take_screenshot" // no arguments
	std := ollamaToolCallsToStd([]ollamaToolCall{tc})
	if len(std) != 1 || std[0].Function.Arguments != "{}" {
		t.Errorf("empty arguments should default to {}, got %+v", std)
	}
}

// TestOllamaToolCallsToStd_PreservesProvidedID keeps an id when Ollama sends one.
func TestOllamaToolCallsToStd_PreservesProvidedID(t *testing.T) {
	var tc ollamaToolCall
	tc.ID = "abc123"
	tc.Function.Name = "run_python"
	tc.Function.Arguments = json.RawMessage(`{"code":"print(1)"}`)

	std := ollamaToolCallsToStd([]ollamaToolCall{tc})
	if std[0].ID != "abc123" {
		t.Errorf("provided ID should be kept, got %q", std[0].ID)
	}
}
