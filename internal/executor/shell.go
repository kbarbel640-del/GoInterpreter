// shell.go implements the Executor interface for shell/bash execution.
// Equivalent of Python's subprocess_language.py.
package executor

// ShellExecutor runs code via the system shell (bash/sh).
type ShellExecutor struct {
	// TODO: Add fields:
	// - WorkingDir string
	// - Env []string
	// - Timeout time.Duration
	// - MaxOutputSize int
}

// NewShellExecutor creates a new shell executor.
func NewShellExecutor() *ShellExecutor {
	// TODO: Initialize with defaults
	return &ShellExecutor{}
}

// TODO: Implement Executor interface:
// - Execute: run code via os/exec, capture stdout/stderr
// - Stop: kill running process
