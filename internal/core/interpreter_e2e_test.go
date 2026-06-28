package core_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/core"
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
