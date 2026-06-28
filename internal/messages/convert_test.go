package messages

import (
	"encoding/json"
	"testing"
)

func TestToOpenAIMessages_PlainChat(t *testing.T) {
	msgs := []Message{
		{Role: RoleSystem, Content: "you are helpful"},
		{Role: RoleUser, Content: "hello"},
		{Role: RoleAssistant, Content: "hi there"},
	}

	out := ToOpenAIMessages(msgs)

	if len(out) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(out))
	}
	if out[0]["role"] != "system" {
		t.Errorf("first role = %v, want system", out[0]["role"])
	}
	if out[2]["content"] != "hi there" {
		t.Errorf("assistant content = %v", out[2]["content"])
	}
}

func TestToOpenAIMessages_ToolCall(t *testing.T) {
	msgs := []Message{
		{
			Role: RoleAssistant,
			ToolCalls: []ToolCall{
				{ID: "call_1", Type: "function", Function: Function{Name: "run_shell", Arguments: `{"code":"ls"}`}},
			},
		},
		{Role: RoleTool, Content: "file.txt", ToolCallID: "call_1"},
	}

	out := ToOpenAIMessages(msgs)

	if len(out) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(out))
	}

	// Assistant message must have tool_calls.
	calls, ok := out[0]["tool_calls"].([]map[string]interface{})
	if !ok || len(calls) != 1 {
		t.Fatalf("expected tool_calls slice of len 1, got %v", out[0]["tool_calls"])
	}
	if calls[0]["id"] != "call_1" {
		t.Errorf("tool call id = %v, want call_1", calls[0]["id"])
	}

	// Tool result message must have tool_call_id.
	if out[1]["tool_call_id"] != "call_1" {
		t.Errorf("tool result tool_call_id = %v, want call_1", out[1]["tool_call_id"])
	}
}

func TestFromOpenAIResponse_PlainText(t *testing.T) {
	raw := map[string]interface{}{
		"role":    "assistant",
		"content": "hello world",
	}

	msg, err := FromOpenAIResponse(raw)
	if err != nil {
		t.Fatalf("FromOpenAIResponse error: %v", err)
	}
	if msg.Role != RoleAssistant {
		t.Errorf("role = %q, want assistant", msg.Role)
	}
	if msg.Content != "hello world" {
		t.Errorf("content = %q", msg.Content)
	}
}

func TestFromOpenAIResponse_ToolCall(t *testing.T) {
	raw := map[string]interface{}{
		"role":    "assistant",
		"content": nil,
		"tool_calls": []interface{}{
			map[string]interface{}{
				"id":   "call_abc",
				"type": "function",
				"function": map[string]interface{}{
					"name":      "run_shell",
					"arguments": `{"code":"echo hi"}`,
				},
			},
		},
	}

	msg, err := FromOpenAIResponse(raw)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(msg.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(msg.ToolCalls))
	}
	if msg.ToolCalls[0].ID != "call_abc" {
		t.Errorf("tool call id = %q", msg.ToolCalls[0].ID)
	}
	if msg.ToolCalls[0].Function.Name != "run_shell" {
		t.Errorf("tool name = %q", msg.ToolCalls[0].Function.Name)
	}
}

func TestFromOpenAIResponse_MissingRole(t *testing.T) {
	_, err := FromOpenAIResponse(map[string]interface{}{"content": "hi"})
	if err == nil {
		t.Error("expected error for missing role, got nil")
	}
}

func TestMarshalJSON_Roundtrip(t *testing.T) {
	orig := Message{
		Role:    RoleAssistant,
		Content: "hello",
		ToolCalls: []ToolCall{
			{ID: "c1", Type: "function", Function: Function{Name: "run_shell", Arguments: `{"code":"ls"}`}},
		},
	}

	data, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got Message
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.Role != orig.Role {
		t.Errorf("Role = %q", got.Role)
	}
	if got.Content != orig.Content {
		t.Errorf("Content = %q", got.Content)
	}
	if len(got.ToolCalls) != 1 || got.ToolCalls[0].ID != "c1" {
		t.Errorf("ToolCalls not preserved: %+v", got.ToolCalls)
	}
}
