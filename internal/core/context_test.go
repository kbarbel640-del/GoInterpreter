package core_test

import (
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/messages"
)

func TestEstimateTokens(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "hello world"}, // 11 chars → ~2 tokens
		{Role: messages.RoleAssistant, Content: "hi"},     // 2 chars → ~0 tokens
	}
	est := interp.EstimateTokens()
	if est < 1 || est > 20 {
		t.Errorf("EstimateTokens() = %d, expected between 1 and 20", est)
	}
}

func TestContextStats(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "a"},
		{Role: messages.RoleAssistant, Content: "b"},
		{Role: messages.RoleUser, Content: "c"},
		{Role: messages.RoleTool, Content: "d", ToolCallID: "x"},
		{Role: messages.RoleAssistant, Content: "e"},
	}
	u, a, tool := interp.ContextStats()
	if u != 2 {
		t.Errorf("user count = %d, want 2", u)
	}
	if a != 2 {
		t.Errorf("assistant count = %d, want 2", a)
	}
	if tool != 1 {
		t.Errorf("tool count = %d, want 1", tool)
	}
}

func TestTrimHistory_Basic(t *testing.T) {
	interp := testInterpreter()
	for i := 0; i < 10; i++ {
		interp.Messages = append(interp.Messages, messages.Message{
			Role: messages.RoleUser, Content: "msg",
		})
	}

	dropped := interp.TrimHistory(4)
	if dropped != 6 {
		t.Errorf("TrimHistory(4): dropped = %d, want 6", dropped)
	}
	if len(interp.Messages) != 4 {
		t.Errorf("after trim: len = %d, want 4", len(interp.Messages))
	}
}

func TestTrimHistory_KeepsSystemMessages(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleSystem, Content: "system prompt"},
		{Role: messages.RoleUser, Content: "a"},
		{Role: messages.RoleAssistant, Content: "b"},
		{Role: messages.RoleUser, Content: "c"},
		{Role: messages.RoleAssistant, Content: "d"},
	}

	interp.TrimHistory(2)

	// System message must still be first.
	if interp.Messages[0].Role != messages.RoleSystem {
		t.Errorf("system message removed after trim; first role = %q", interp.Messages[0].Role)
	}
	// Should keep last 2 non-system messages + system = 3 total.
	if len(interp.Messages) != 3 {
		t.Errorf("len = %d, want 3", len(interp.Messages))
	}
}

func TestTrimHistory_NopWhenSmall(t *testing.T) {
	interp := testInterpreter()
	interp.Messages = []messages.Message{
		{Role: messages.RoleUser, Content: "a"},
		{Role: messages.RoleAssistant, Content: "b"},
	}
	dropped := interp.TrimHistory(10)
	if dropped != 0 {
		t.Errorf("expected 0 dropped for small history, got %d", dropped)
	}
	if len(interp.Messages) != 2 {
		t.Errorf("history should be unchanged, len = %d", len(interp.Messages))
	}
}
