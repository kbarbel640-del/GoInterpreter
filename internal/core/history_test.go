package core_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/core"
	"github.com/kbarbel640-del/GoInterpreter/internal/messages"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

func testInterpreter() *core.Interpreter {
	return core.New(&utils.Config{
		Provider:  "bigpickle",
		BaseURL:   "https://opencode.ai/zen/v1",
		Model:     "big-pickle",
		MaxTokens: 2000,
		SafeMode:  "off",
		AutoRun:   true,
		MaxOutput: 2800,
	})
}

func TestSaveAndLoadHistory(t *testing.T) {
	interp := testInterpreter()

	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "hello"},
		{Role: messages.RoleAssistant, Content: "hi there"},
		{Role: messages.RoleUser, Content: "what is 2+2?"},
		{Role: messages.RoleAssistant, Content: "4"},
	}

	path := filepath.Join(t.TempDir(), "history.json")

	if err := interp.SaveHistory(path); err != nil {
		t.Fatalf("SaveHistory() error: %v", err)
	}

	// File must exist and be non-empty.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	if info.Size() == 0 {
		t.Error("saved file is empty")
	}

	// Load into a fresh interpreter.
	interp2 := testInterpreter()
	if err := interp2.LoadHistory(path); err != nil {
		t.Fatalf("LoadHistory() error: %v", err)
	}

	if len(interp2.Messages) != 4 {
		t.Fatalf("expected 4 messages after load, got %d", len(interp2.Messages))
	}
	if interp2.Messages[0].Content != "hello" {
		t.Errorf("first message = %q, want 'hello'", interp2.Messages[0].Content)
	}
	if interp2.Messages[3].Content != "4" {
		t.Errorf("last message = %q, want '4'", interp2.Messages[3].Content)
	}
}

func TestSaveHistory_CreatesFile(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "test"},
	}

	path := filepath.Join(t.TempDir(), "sub", "history.json")
	// Parent dir doesn't exist → should fail cleanly.
	if err := interp.SaveHistory(path); err == nil {
		t.Error("expected error saving to non-existent directory, got nil")
	}
}

func TestLoadHistory_MissingFile(t *testing.T) {
	interp := testInterpreter()
	err := interp.LoadHistory("/tmp/nonexistent_gointerpreter_abc.json")
	if err == nil {
		t.Error("expected error loading missing file, got nil")
	}
}

func TestLoadHistory_PreservesToolCalls(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "run ls"},
		{
			Role: messages.RoleAssistant,
			ToolCalls: []messages.ToolCall{
				{
					ID:   "call_abc",
					Type: "function",
					Function: messages.Function{
						Name:      "run_shell",
						Arguments: `{"code":"ls"}`,
					},
				},
			},
		},
		{Role: messages.RoleTool, Content: "file1.txt\nfile2.txt", ToolCallID: "call_abc"},
	}

	path := filepath.Join(t.TempDir(), "history.json")
	if err := interp.SaveHistory(path); err != nil {
		t.Fatalf("SaveHistory: %v", err)
	}

	interp2 := testInterpreter()
	if err := interp2.LoadHistory(path); err != nil {
		t.Fatalf("LoadHistory: %v", err)
	}

	if len(interp2.Messages) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(interp2.Messages))
	}
	if len(interp2.Messages[1].ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call in assistant message, got %d", len(interp2.Messages[1].ToolCalls))
	}
	if interp2.Messages[1].ToolCalls[0].ID != "call_abc" {
		t.Errorf("tool call ID = %q, want 'call_abc'", interp2.Messages[1].ToolCalls[0].ID)
	}
	if interp2.Messages[2].ToolCallID != "call_abc" {
		t.Errorf("tool result ToolCallID = %q, want 'call_abc'", interp2.Messages[2].ToolCallID)
	}
}

func TestSaveHistory_RoundtripRoles(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleSystem, Content: "you are a test bot"},
		{Role: messages.RoleUser, Content: "hi"},
		{Role: messages.RoleAssistant, Content: "hello"},
		{Role: messages.RoleTool, Content: "output", ToolCallID: "id1"},
	}

	path := filepath.Join(t.TempDir(), "h.json")
	if err := interp.SaveHistory(path); err != nil {
		t.Fatal(err)
	}
	interp2 := testInterpreter()
	if err := interp2.LoadHistory(path); err != nil {
		t.Fatal(err)
	}

	roles := []messages.Role{messages.RoleSystem, messages.RoleUser, messages.RoleAssistant, messages.RoleTool}
	for idx, want := range roles {
		if interp2.Messages[idx].Role != want {
			t.Errorf("msg[%d].Role = %q, want %q", idx, interp2.Messages[idx].Role, want)
		}
	}
}
