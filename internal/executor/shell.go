// shell.go implements the Executor interface for shell/bash execution.
package executor

import (
	"bytes"
	"context"
	"os/exec"
	"sync"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

const defaultTimeout = 60 * time.Second

// ShellExecutor runs code via bash.
type ShellExecutor struct {
	WorkingDir    string
	Timeout       time.Duration
	MaxOutputSize int

	mu     sync.Mutex
	cancel context.CancelFunc
}

// NewShellExecutor creates a shell executor with sensible defaults.
func NewShellExecutor(workingDir string, maxOutputSize int) *ShellExecutor {
	if maxOutputSize == 0 {
		maxOutputSize = 2800
	}
	return &ShellExecutor{
		WorkingDir:    workingDir,
		Timeout:       defaultTimeout,
		MaxOutputSize: maxOutputSize,
	}
}

// Execute runs code via the appropriate command based on language.
func (s *ShellExecutor) Execute(language, code string) (*Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		s.cancel = nil // mark as idle so Stop() doesn't double-fire stale cancel
		s.mu.Unlock()
	}()

	var cmd *exec.Cmd
	if language == "python" {
		cmd = exec.CommandContext(ctx, "python3", "-c", code)
	} else {
		cmd = exec.CommandContext(ctx, "bash", "-c", code)
	}
	if s.WorkingDir != "" {
		cmd.Dir = s.WorkingDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	// Check context first: a killed-by-timeout process also returns *exec.ExitError.
	if ctx.Err() == context.DeadlineExceeded {
		return &Result{
			Output:   stdout.String(),
			Error:    "Command timed out",
			ExitCode: -1,
		}, nil
	}

	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, runErr
		}
	}

	out := stdout.String()
	errStr := stderr.String()
	truncated := false

	if len(out) > s.MaxOutputSize {
		out = utils.TruncateOutput(out, s.MaxOutputSize)
		truncated = true
	}

	return &Result{
		Output:    out,
		Error:     errStr,
		ExitCode:  exitCode,
		Truncated: truncated,
	}, nil
}

// Stop cancels any running execution.
func (s *ShellExecutor) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	return nil
}
