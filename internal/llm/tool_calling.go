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

// TakeScreenshotTool captures a screenshot of the primary display.
var TakeScreenshotTool = ToolDef{
	Type: "function",
	Function: ToolFunction{
		Name:        "take_screenshot",
		Description: "Take a screenshot of the screen and save it to a file. Use this for any screenshot requests. Returns the absolute path to the saved image.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Optional filename (default: screenshot.png). Relative paths are resolved from the current working directory.",
				},
			},
		},
	},
}

// OcrImageTool runs OCR (Optical Character Recognition) on an image file.
var OcrImageTool = ToolDef{
	Type: "function",
	Function: ToolFunction{
		Name:        "ocr_image",
		Description: "Run OCR on an image file and return the recognized text. Use this to extract text from screenshots or images. Requires tesseract-ocr to be installed.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Path to the image file (e.g. screenshot.png).",
				},
				"lang": map[string]interface{}{
					"type":        "string",
					"description": "Language code for OCR (default: deu+eng). Examples: 'eng', 'deu', 'deu+eng'.",
				},
			},
			"required": []string{"path"},
		},
	},
}

// DefaultTools is the set of tools always provided to the LLM.
var DefaultTools = []ToolDef{RunShellTool, RunPythonTool, TakeScreenshotTool, OcrImageTool}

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

// ScreenshotArgs holds the parsed arguments for take_screenshot.
type ScreenshotArgs struct {
	Path string `json:"path"`
}

// ParseScreenshotArgs extracts arguments from a take_screenshot tool call.
func ParseScreenshotArgs(call ToolCall) (*ScreenshotArgs, error) {
	var args ScreenshotArgs
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return nil, fmt.Errorf("parsing take_screenshot arguments: %w", err)
	}
	return &args, nil
}

// OcrArgs holds the parsed arguments for ocr_image.
type OcrArgs struct {
	Path string `json:"path"`
	Lang string `json:"lang"`
}

// ParseOcrArgs extracts arguments from an ocr_image tool call.
func ParseOcrArgs(call ToolCall) (*OcrArgs, error) {
	var args OcrArgs
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return nil, fmt.Errorf("parsing ocr_image arguments: %w", err)
	}
	if args.Path == "" {
		return nil, fmt.Errorf("ocr_image missing required 'path' argument")
	}
	return &args, nil
}
