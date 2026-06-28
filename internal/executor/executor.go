// Package executor handles code execution in sandboxed environments.
// Equivalent of Python's computer/terminal — runs code and captures output.
package executor

// Executor defines the interface for code execution backends.
type Executor interface {
	// Execute runs code in the specified language and returns the output.
	Execute(language, code string) (*Result, error)

	// Stop terminates any running execution.
	Stop() error
}

// Result holds the output of a code execution.
type Result struct {
	Output    string // stdout
	Error     string // stderr
	ExitCode  int
	Truncated bool // true if output was cut off at MaxOutputSize
}
