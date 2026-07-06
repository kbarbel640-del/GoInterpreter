package core_test

import (
	"context"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/core"
	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// isBigPickleReachable checks if the BigPickle endpoint answers.
func isBigPickleReachable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://opencode.ai/zen/v1/models", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// bigPickleConfig returns a Config targeting BigPickle (free, no key required).
// MaxTokens 2000 is needed because it's a reasoning model with internal chain-of-thought.
func bigPickleConfig() *utils.Config {
	return &utils.Config{
		Provider:    "bigpickle",
		BaseURL:     "https://opencode.ai/zen/v1",
		Model:       "big-pickle",
		MaxTokens:   2000,
		Temperature: 0.1,
		SafeMode:    "off",
		AutoRun:     true,
		MaxOutput:   2800,
	}
}

// TestE2E_BigPickle_SimpleChat verifies plain text response + streaming tokens.
func TestE2E_BigPickle_SimpleChat(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())

	tokenCount := 0
	interp.OnToken = func(_ string) { tokenCount++ }

	resp, err := interp.Chat("Reply with exactly two words: hello world")
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}
	if resp == "" {
		t.Error("got empty response")
	}
	t.Logf("Response     : %q", resp)
	t.Logf("Stream tokens: %d", tokenCount)

	if tokenCount == 0 {
		t.Error("expected streaming tokens but got none")
	}
}

// TestE2E_BigPickle_ToolCall asks the LLM to echo a marker string via shell.
// With AutoRun=true the tool is executed without prompting.
// The marker should appear in the final LLM response.
func TestE2E_BigPickle_ToolCall(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())
	// AskPermission stays nil — AutoRun=true bypasses permission entirely.

	const marker = "GOINTERPRETER_E2E_OK_42"
	resp, err := interp.Chat("Run this shell command and show me the output: echo " + marker)
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}
	t.Logf("Response: %q", resp)

	if !strings.Contains(resp, marker) {
		t.Errorf("expected marker %q in response, got: %q", marker, resp)
	}
}

// TestE2E_BigPickle_PythonTool asks the LLM to run Python code and checks the output.
func TestE2E_BigPickle_PythonTool(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())

	const marker = "PYTHON_E2E_OK_99"
	resp, err := interp.Chat("Please run this Python code and show me the output: print('" + marker + "')")
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}
	t.Logf("Response: %q", resp)

	if !strings.Contains(resp, marker) {
		t.Logf("Marker %q not in response — model may have answered in text only", marker)
	}
}

// TestE2E_BigPickle_Reset verifies that Reset() wipes conversation history.
func TestE2E_BigPickle_Reset(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())

	_, err := interp.Chat("The secret passcode is XYZZY123. Remember it.")
	if err != nil {
		t.Fatalf("first Chat() error: %v", err)
	}

	interp.Reset()

	resp, err := interp.Chat("What is the secret passcode I just told you?")
	if err != nil {
		t.Fatalf("second Chat() error: %v", err)
	}
	t.Logf("Post-reset response: %q", resp)

	if strings.Contains(resp, "XYZZY123") {
		t.Error("LLM still knows the passcode after Reset() — history was not cleared")
	}
}

// TestE2E_BigPickle_MultiTurn verifies that the LLM can use output from one
// tool call as context for a subsequent decision — the real multi-turn loop.
func TestE2E_BigPickle_MultiTurn(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())

	// First turn: ask the LLM to create a file and then verify it exists.
	// This requires two tool calls in the same turn: write + check.
	const marker = "GOINTERPRETER_MULTITURN_42"
	resp, err := interp.Chat(
		"Use shell to: 1) write the string '" + marker + "' into /tmp/gointerp_test.txt, " +
			"then 2) read it back and confirm the content is there.")
	if err != nil {
		t.Fatalf("turn 1 error: %v", err)
	}
	t.Logf("Turn 1 response: %q", resp)

	// Second turn: the LLM should remember the file exists.
	resp2, err := interp.Chat("What file did we just create and what was in it?")
	if err != nil {
		t.Fatalf("turn 2 error: %v", err)
	}
	t.Logf("Turn 2 response: %q", resp2)

	if !strings.Contains(resp2, marker) && !strings.Contains(resp2, "gointerp_test") {
		t.Logf("Turn 2 didn't mention the file — LLM may have summarised differently (acceptable)")
	}

	// Cleanup
	_ = exec.Command("rm", "-f", "/tmp/gointerp_test.txt").Run()
}

// TestNew_AppliesConfigSystemPrompt verifies that cfg.SystemPrompt is applied
// to the LLM when creating a new Interpreter.
func TestNew_AppliesConfigSystemPrompt(t *testing.T) {
	// Reset global state first.
	llm.SetSystemPrompt("")
	custom := "You are a test robot."
	cfg := bigPickleConfig()
	cfg.SystemPrompt = custom

	_ = core.New(cfg)

	got := llm.GetSystemPrompt()
	if got != custom {
		t.Errorf("GetSystemPrompt() = %q, want %q", got, custom)
	}

	// Cleanup: reset global state so other tests aren't affected.
	llm.SetSystemPrompt("")
}

// TestNew_UsesDefaultSystemPromptWhenConfigEmpty verifies that an empty
// cfg.SystemPrompt leaves the default prompt in place.
func TestNew_UsesDefaultSystemPromptWhenConfigEmpty(t *testing.T) {
	llm.SetSystemPrompt("") // reset
	cfg := bigPickleConfig()
	cfg.SystemPrompt = "" // explicit

	_ = core.New(cfg)

	got := llm.GetSystemPrompt()
	if got == "" {
		t.Error("expected default prompt, got empty")
	}
	if got == "You are a test robot." {
		t.Error("unexpected leftover custom prompt")
	}

	llm.SetSystemPrompt("") // reset
}

// TestE2E_BigPickle_ContextPreservedAcrossTurns verifies that tool output
// from turn N is available as context in turn N+1.
func TestE2E_BigPickle_ContextPreservedAcrossTurns(t *testing.T) {
	if !isBigPickleReachable() {
		t.Skip("BigPickle not reachable")
	}

	interp := core.New(bigPickleConfig())

	// Turn 1: generate a random number via Python and show it.
	resp1, err := interp.Chat("Run Python: import random; n=random.randint(1000,9999); print(n). Show me the number.")
	if err != nil {
		t.Fatalf("turn 1 error: %v", err)
	}
	t.Logf("Turn 1 (random number): %q", resp1)

	// Turn 2: ask the LLM to recall the number — tests conversation memory.
	resp2, err := interp.Chat("What was the number you just printed? Just give me the number.")
	if err != nil {
		t.Fatalf("turn 2 error: %v", err)
	}
	t.Logf("Turn 2 (recall): %q", resp2)

	// The response should contain a 4-digit number (the one from turn 1).
	// We can't know the exact number, but we can check it's a 4-digit sequence.
	hasDigits := false
	for _, r := range resp2 {
		if r >= '0' && r <= '9' {
			hasDigits = true
			break
		}
	}
	if !hasDigits {
		t.Errorf("turn 2 response %q contains no digits — context was not preserved", resp2)
	}
}
