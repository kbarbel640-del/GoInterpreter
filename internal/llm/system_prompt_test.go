package llm

import "testing"

func TestGetSystemPrompt_Default(t *testing.T) {
	SetSystemPrompt("") // ensure clean state
	p := GetSystemPrompt()
	if p == "" {
		t.Error("default system prompt should not be empty")
	}
	if p != DefaultSystemPrompt {
		t.Error("expected DefaultSystemPrompt when no override is set")
	}
}

func TestSetSystemPrompt_Override(t *testing.T) {
	defer SetSystemPrompt("") // reset after test

	SetSystemPrompt("You are a pirate.")
	if GetSystemPrompt() != "You are a pirate." {
		t.Errorf("GetSystemPrompt() = %q, want pirate prompt", GetSystemPrompt())
	}
}

func TestSetSystemPrompt_Reset(t *testing.T) {
	SetSystemPrompt("temporary")
	SetSystemPrompt("")
	if GetSystemPrompt() != DefaultSystemPrompt {
		t.Error("empty SetSystemPrompt should restore default")
	}
}
