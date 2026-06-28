// tool_calling.go defines the tools exposed to the LLM and helpers for parsing tool calls.
package llm

import (
	"encoding/json"
	"fmt"
)

// RunShellTool is the tool definition sent to the LLM for shell code execution.
var RunShellTool = ToolDef{
	Type: "function",
	Function: ToolFunction{
		Name:        "run_shell",
		Description: "Execute shell commands on the user's machine and return the output. Use for file operations, running scripts, installing packages, and any system tasks.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The shell (bash) code to execute.",
				},
			},
			"required": []string{"code"},
		},
	},
}

// RunPythonTool for executing Python code.
var RunPythonTool = ToolDef{
	Type: "function",
	Function: ToolFunction{
		Name:        "run_python",
		Description: "Execute Python code on the user's machine using python3 and return the output. Use for data processing, scripting, calculations, and any Python tasks.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The Python code to execute.",
				},
			},
			"required": []string{"code"},
		},
	},
}

// DefaultTools is the set of tools always provided to the LLM.
var DefaultTools = []ToolDef{RunShellTool, RunPythonTool}

// ParseToolCode extracts the "code" argument from a run_shell tool call.
func ParseToolCode(call ToolCall) (string, error) {
	var args struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return "", fmt.Errorf("parsing tool arguments: %w", err)
	}
	if args.Code == "" {
		return "", fmt.Errorf("tool call missing 'code' argument")
	}
	return args.Code, nil
}

// ParsePythonCode extracts the "code" argument from a run_python tool call.
func ParsePythonCode(call ToolCall) (string, error) {
	var args struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return "", fmt.Errorf("parsing tool arguments: %w", err)
	}
	if args.Code == "" {
		return "", fmt.Errorf("tool call missing 'code' argument")
	}
	return args.Code, nil
}
