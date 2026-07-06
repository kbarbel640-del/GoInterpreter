package core

import (
	"encoding/json"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/executor"
	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// recordingExecutor records whether Execute was called.
type recordingExecutor struct {
	called bool
}

func (r *recordingExecutor) Execute(language, code string) (*executor.Result, error) {
	r.called = true
	return &executor.Result{Output: "ok"}, nil
}

func (r *recordingExecutor) Stop() error { return nil }

// newGateInterp builds an interpreter wired to a recording executor. It does not
// set AskPermission — each test installs its own handler so it can observe calls.
func newGateInterp(autoRun bool, safeMode string) (*Interpreter, *recordingExecutor) {
	cfg := &utils.Config{
		Provider:  "bigpickle",
		Model:     "big-pickle",
		SafeMode:  safeMode,
		AutoRun:   autoRun,
		MaxOutput: 2800,
	}
	exec := &recordingExecutor{}
	interp := New(cfg)
	interp.Executor = exec
	return interp, exec
}

func shellCall(code string) llm.ToolCall {
	args, _ := json.Marshal(map[string]string{"code": code})
	return llm.ToolCall{
		ID:       "call_1",
		Type:     "function",
		Function: llm.ToolCallFn{Name: "run_shell", Arguments: string(args)},
	}
}

// TestSafeModeAuto_SkipsPrompt_AndExecutes verifies "auto" auto-approves.
func TestSafeModeAuto_SkipsPrompt_AndExecutes(t *testing.T) {
	interp, exec := newGateInterp(false, "auto")

	promptCalled := false
	interp.AskPermission = func(language, code string, warnings []string) (bool, error) {
		promptCalled = true
		return true, nil
	}

	if _, err := interp.executeToolCall(shellCall("echo hi")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if promptCalled {
		t.Error("SafeMode=auto must skip the permission prompt")
	}
	if !exec.called {
		t.Error("SafeMode=auto must execute the code")
	}
}

// TestSafeModeAsk_PromptsWithWarnings verifies "ask" scans and prompts.
func TestSafeModeAsk_PromptsWithWarnings(t *testing.T) {
	interp, exec := newGateInterp(false, "ask")

	promptCalled := false
	var gotWarnings []string
	interp.AskPermission = func(language, code string, warnings []string) (bool, error) {
		promptCalled = true
		gotWarnings = warnings
		return true, nil
	}

	// Dangerous code so ScanCode produces at least one warning.
	if _, err := interp.executeToolCall(shellCall("rm -rf /")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !promptCalled {
		t.Fatal("SafeMode=ask must call the permission prompt")
	}
	if len(gotWarnings) == 0 {
		t.Error("SafeMode=ask must pass security warnings to the prompt")
	}
	if !exec.called {
		t.Error("approved code must execute")
	}
}

// TestSafeModeOff_SkipsScanButStillPrompts verifies "off" disables scanning
// but keeps the confirmation prompt.
func TestSafeModeOff_SkipsScanButStillPrompts(t *testing.T) {
	interp, _ := newGateInterp(false, "off")

	promptCalled := false
	var gotWarnings []string
	interp.AskPermission = func(language, code string, warnings []string) (bool, error) {
		promptCalled = true
		gotWarnings = warnings
		return true, nil
	}

	// Even dangerous code must yield no warnings when scanning is off.
	if _, err := interp.executeToolCall(shellCall("rm -rf /")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !promptCalled {
		t.Error("SafeMode=off must still call the permission prompt")
	}
	if len(gotWarnings) != 0 {
		t.Errorf("SafeMode=off must not scan: expected no warnings, got %v", gotWarnings)
	}
}

// TestAutoRun_SkipsPrompt verifies AutoRun overrides the prompt independently
// of SafeMode.
func TestAutoRun_SkipsPrompt(t *testing.T) {
	interp, exec := newGateInterp(true, "ask")

	promptCalled := false
	interp.AskPermission = func(language, code string, warnings []string) (bool, error) {
		promptCalled = true
		return true, nil
	}

	if _, err := interp.executeToolCall(shellCall("echo hi")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if promptCalled {
		t.Error("AutoRun must skip the permission prompt")
	}
	if !exec.called {
		t.Error("AutoRun must execute the code")
	}
}

// TestDeniedExecution_DoesNotRun verifies a denied prompt blocks execution.
func TestDeniedExecution_DoesNotRun(t *testing.T) {
	interp, exec := newGateInterp(false, "ask")
	interp.AskPermission = func(language, code string, warnings []string) (bool, error) {
		return false, nil
	}
	out, err := interp.executeToolCall(shellCall("echo hi"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exec.called {
		t.Error("denied execution must not call the executor")
	}
	if out != "User denied execution." {
		t.Errorf("unexpected output: %q", out)
	}
}
