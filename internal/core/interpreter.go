// Package core contains the main Interpreter struct and orchestration logic.
package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/executor"
	"github.com/kbarbel640-del/GoInterpreter/internal/llm"
	"github.com/kbarbel640-del/GoInterpreter/internal/messages"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// PermissionFunc is called before executing code.
// warnings contains any security issues detected by ScanCode.
// Returns true if the user approves execution.
// Injected by the caller to avoid import cycles with the terminal package.
type PermissionFunc func(language, code string, warnings []string) (bool, error)

// ConfirmFunc is called for generic yes/no prompts (e.g. dependency installation).
// Returns true if the user approves.
type ConfirmFunc func(msg string) bool

// Interpreter orchestrates the LLM ↔ executor loop.
type Interpreter struct {
	Config        *utils.Config
	LLMClient     llm.Client
	Executor      executor.Executor
	Messages      []messages.Message
	AskPermission PermissionFunc  // nil = always deny (safe default)
	PromptConfirm ConfirmFunc     // nil = skip non-code prompts (safe default)
	OnToken       func(string)    // called for each streamed text token; nil = no streaming display
	TotalUsage    llm.Usage

	// Internal: tracks whether screenshot deps have been checked.
	screenshotDepsChecked bool
}

// New creates a ready-to-use Interpreter with default executor.
func New(cfg *utils.Config) *Interpreter {
	// Apply custom system prompt from config before building messages.
	if cfg.SystemPrompt != "" {
		llm.SetSystemPrompt(cfg.SystemPrompt)
	}
	return &Interpreter{
		Config:    cfg,
		LLMClient: llm.NewClient(cfg),
		Executor:  executor.NewShellExecutor("", cfg.MaxOutput),
		Messages:  make([]messages.Message, 0),
	}
}

// Chat processes one user turn and returns the final assistant text.
// It runs the tool-calling loop internally: LLM → execute → LLM → … → text.
// If OnToken is set, text tokens are emitted to it in real-time (streaming).
func (i *Interpreter) Chat(userMessage string) (string, error) {
	// Snapshot length so we can roll back ALL messages added by this call on error.
	savedLen := len(i.Messages)
	i.Messages = append(i.Messages, messages.Message{
		Role:    messages.RoleUser,
		Content: userMessage,
	})

	const maxIterations = 10
	for iter := 0; iter < maxIterations; iter++ {
		// Auto-trim context if over limit
		if i.Config.MaxContextTokens > 0 {
			est := i.EstimateTokens()
			if est > i.Config.MaxContextTokens {
				keep := 2
				if len(i.Messages)/2 > keep {
					keep = len(i.Messages) / 2
				}
				dropped := i.TrimHistory(keep)
				if i.Config.Verbose {
					fmt.Printf("  [context] trimmed %d messages (est %d > %d)\n", dropped, est, i.Config.MaxContextTokens)
				}
			}
		}

		llmMsgs := i.buildLLMMessages()

		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		text, toolCalls, err := i.doLLMCall(ctx, llmMsgs)
		cancel()

		if err != nil {
			i.Messages = i.Messages[:savedLen] // roll back unconditionally
			return "", err
		}

		// No tool calls → LLM is done, return the text.
		if len(toolCalls) == 0 {
			i.Messages = append(i.Messages, messages.Message{
				Role:    messages.RoleAssistant,
				Content: text,
			})
			return text, nil
		}

		// Store the assistant message that contains the tool call(s).
		i.Messages = append(i.Messages, messages.Message{
			Role:      messages.RoleAssistant,
			Content:   text,
			ToolCalls: convertToolCalls(toolCalls),
		})

		// Execute each tool call and append results.
		for _, call := range toolCalls {
			output, execErr := i.executeToolCall(call)
			if execErr != nil {
				output = fmt.Sprintf("Error: %v", execErr)
			}
			i.Messages = append(i.Messages, messages.Message{
				Role:       messages.RoleTool,
				Content:    output,
				ToolCallID: call.ID,
			})
		}
	}

	return "", fmt.Errorf("interpreter loop exceeded %d iterations without a final answer", maxIterations)
}

// doLLMCall tries streaming first; falls back to non-streaming on error.
// Returns (text, toolCalls, error). Text is emitted to OnToken incrementally.
func (i *Interpreter) doLLMCall(ctx context.Context, msgs []llm.Message) (string, []llm.ToolCall, error) {
	// Try streaming.
	ch, streamErr := i.LLMClient.ChatStream(ctx, msgs, llm.DefaultTools)
	if streamErr == nil {
		return i.readStream(ch)
	}

	// Streaming unavailable — fall back to blocking Chat().
	resp, err := i.LLMClient.Chat(ctx, msgs, llm.DefaultTools)
	if err != nil {
		return "", nil, err
	}
	// Emit via OnToken so the display behaviour is consistent.
	if i.OnToken != nil && resp.Content != "" {
		i.OnToken(resp.Content)
	}
	i.TotalUsage.PromptTokens += resp.Usage.PromptTokens
	i.TotalUsage.CompletionTokens += resp.Usage.CompletionTokens
	i.TotalUsage.TotalTokens += resp.Usage.TotalTokens
	return resp.Content, resp.ToolCalls, nil
}

// readStream drains the streaming channel, calling OnToken for each text chunk.
func (i *Interpreter) readStream(ch <-chan llm.StreamChunk) (string, []llm.ToolCall, error) {
	var textBuf strings.Builder
	var finalToolCalls []llm.ToolCall

	for chunk := range ch {
		if chunk.Error != nil {
			return "", nil, chunk.Error
		}
		if chunk.Content != "" {
			textBuf.WriteString(chunk.Content)
			if i.OnToken != nil {
				i.OnToken(chunk.Content)
			}
		}
		if chunk.Done {
			finalToolCalls = chunk.ToolCalls
			i.TotalUsage.PromptTokens += chunk.Usage.PromptTokens
			i.TotalUsage.CompletionTokens += chunk.Usage.CompletionTokens
			i.TotalUsage.TotalTokens += chunk.Usage.TotalTokens
		}
	}

	return textBuf.String(), finalToolCalls, nil
}

// EnsureScreenshotDeps checks and optionally installs missing screenshot
// dependencies (pyautogui, pytesseract, tesseract-ocr, etc.).
// Returns true if all deps are available after the call.
func (i *Interpreter) EnsureScreenshotDeps() bool {
	if i.screenshotDepsChecked {
		return true
	}

	moduleDir := executor.FindModuleDir()
	report, err := executor.CheckScreenshotDeps(moduleDir)
	if err != nil {
		if i.Config.Verbose {
			fmt.Fprintf(os.Stderr, "  [deps] check error: %v\n", err)
		}
		return false
	}

	if report.AllOK {
		if i.Config.Verbose {
			fmt.Fprintf(os.Stderr, "  [deps] screenshot-Abhaengigkeiten OK\n")
		}
		i.screenshotDepsChecked = true
		return true
	}

	// Dependencies missing — show user what's needed.
	fmt.Fprintf(os.Stderr, "\n  Fehlende Abhaengigkeiten fuer Screenshot-Funktionen:\n%s\n\n", report.Details)

	if i.PromptConfirm == nil {
		fmt.Fprintf(os.Stderr, "  Nutze %%setup zur Installation.\n")
		return false
	}

	ok := i.PromptConfirm("Soll ich die fehlenden Pakete automatisch installieren?")
	if !ok {
		fmt.Fprintf(os.Stderr, "  Installation abgelehnt.\n")
		return false
	}

	instResult := executor.InstallScreenshotDeps(report, func(msg string) bool {
		return i.PromptConfirm(msg)
	})

	if instResult.Success {
		i.screenshotDepsChecked = true
		fmt.Fprintf(os.Stderr, "  Abhaengigkeiten erfolgreich installiert.\n")
		return true
	}

	for _, e := range instResult.Errors {
		fmt.Fprintf(os.Stderr, "  Fehler: %s\n", e)
	}
	return false
}

// executeToolCall runs a single tool call (with permission check + security scan).
func (i *Interpreter) executeToolCall(call llm.ToolCall) (string, error) {
	// Native Go tools — execute directly without shell subprocess.
	switch call.Function.Name {
	case "take_screenshot":
		args, err := llm.ParseScreenshotArgs(call)
		if err != nil {
			return "", err
		}
		// Ensure dependencies for screenshot
		if !i.screenshotDepsChecked {
			depsOK := i.EnsureScreenshotDeps()
			if !depsOK {
				return "Screenshot-Abhaengigkeiten nicht verfuegbar. Nutze %setup.", nil
			}
		}
		path, err := executor.TakeScreenshot(args.Path)
		if err != nil {
			return fmt.Sprintf("Screenshot fehlgeschlagen: %v", err), nil
		}
		return fmt.Sprintf("Screenshot gespeichert unter: %s", path), nil

	case "ocr_image":
		args, err := llm.ParseOcrArgs(call)
		if err != nil {
			return "", err
		}
		text, err := executor.OcrImage(args.Path, args.Lang)
		if err != nil {
			// If tesseract is missing, suggest setup
			if !i.screenshotDepsChecked {
				i.EnsureScreenshotDeps()
			}
			return fmt.Sprintf("OCR fehlgeschlagen: %v", err), nil
		}
		return fmt.Sprintf("OCR-Ergebnis fuer %s:\n%s", args.Path, text), nil
	}

	// Legacy tools — shell/Python subprocess.
	var language, code string
	var parseErr error

	switch call.Function.Name {
	case "run_shell":
		language = "shell"
		code, parseErr = llm.ParseToolCode(call)
	case "run_python":
		language = "python"
		code, parseErr = llm.ParsePythonCode(call)
	default:
		return "", fmt.Errorf("unknown tool: %s", call.Function.Name)
	}

	if parseErr != nil {
		return "", parseErr
	}

	// SafeMode controls the security scanner:
	//   "off"  → no scanning (no warnings computed)
	//   "ask"  → scan; warnings are shown in the permission prompt (default)
	//   "auto" → scan; execution is auto-approved (prompt skipped)
	var warnings []string
	if i.Config.SafeMode != "off" {
		warnings = executor.ScanCode(language, code)
	}

	// The interactive prompt is skipped when AutoRun is set OR SafeMode is "auto".
	// These are two independent overrides of the confirmation step.
	skipPrompt := i.Config.AutoRun || i.Config.SafeMode == "auto"

	// When the prompt is bypassed, surface any security warnings to stderr so
	// the user still sees them.
	if len(warnings) > 0 && skipPrompt {
		fmt.Fprintf(os.Stderr, "  ⚠ Security warnings: %v\n", warnings)
	}

	if !skipPrompt {
		if i.AskPermission == nil {
			return "Execution denied (no permission handler configured).", nil
		}
		approved, err := i.AskPermission(language, code, warnings)
		if err != nil {
			return "", fmt.Errorf("permission check: %w", err)
		}
		if !approved {
			return "User denied execution.", nil
		}
	}

	result, err := i.Executor.Execute(language, code)
	if err != nil {
		return fmt.Sprintf("Execution failed: %v", err), nil
	}

	// Auto-detect missing screenshot dependencies and offer to install.
	if language == "python" && !i.screenshotDepsChecked {
		output := result.Output + " " + result.Error
		if depHintInOutput(output) {
			fmt.Fprintf(os.Stderr, "\n  Erkannt: Fehlende Abhaengigkeiten fuer Screenshot-Funktionen.\n")
			if i.EnsureScreenshotDeps() {
				fmt.Fprintf(os.Stderr, "  Wiederhole den Befehl...\n")
				result, err = i.Executor.Execute(language, code)
				if err != nil {
					return fmt.Sprintf("Execution failed: %v", err), nil
				}
			}
		}
	}

	return formatResult(result), nil
}

// depHintInOutput checks if a tool call output hints at missing screenshot deps.
func depHintInOutput(output string) bool {
	hints := []string{
		"No module named 'pyautogui'",
		"No module named 'pytesseract'",
		"No module named 'PIL'",
		"No module named 'Image'",
		"tesseract is not installed",
		"TesseractNotFoundError",
		"pyautogui ist nicht installiert",
		"pytesseract ist nicht installiert",
		"Pillow (PIL) ist nicht installiert",
		"gointerpreter_screenshot",
	}
	lower := strings.ToLower(output)
	for _, hint := range hints {
		if strings.Contains(lower, strings.ToLower(hint)) {
			return true
		}
	}
	return false
}

// Reset clears the conversation history.
func (i *Interpreter) Reset() {
	i.Messages = i.Messages[:0]
}

// RebuildClient recreates the LLM client from the current Config.
// Call this after changing Config.Model, Config.Provider, or Config.BaseURL at runtime.
func (i *Interpreter) RebuildClient() {
	i.LLMClient = llm.NewClient(i.Config)
}

// buildLLMMessages converts internal message history to the llm.Message format.
func (i *Interpreter) buildLLMMessages() []llm.Message {
	out := make([]llm.Message, 0, len(i.Messages)+1)
	out = append(out, llm.Message{Role: "system", Content: llm.GetSystemPrompt()})

	for _, m := range i.Messages {
		msg := llm.Message{
			Role:       string(m.Role),
			Content:    m.Content,
			ToolCallID: m.ToolCallID,
		}
		if len(m.ToolCalls) > 0 {
			msg.ToolCalls = make([]llm.ToolCall, len(m.ToolCalls))
			for j, tc := range m.ToolCalls {
				msg.ToolCalls[j] = llm.ToolCall{
					ID:   tc.ID,
					Type: tc.Type,
					Function: llm.ToolCallFn{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				}
			}
		}
		out = append(out, msg)
	}
	return out
}

// convertToolCalls maps llm.ToolCall → messages.ToolCall for history storage.
func convertToolCalls(calls []llm.ToolCall) []messages.ToolCall {
	out := make([]messages.ToolCall, len(calls))
	for i, c := range calls {
		out[i] = messages.ToolCall{
			ID:   c.ID,
			Type: c.Type,
			Function: messages.Function{
				Name:      c.Function.Name,
				Arguments: c.Function.Arguments,
			},
		}
	}
	return out
}

// formatResult combines stdout/stderr/exit-code into one string for the LLM.
func formatResult(r *executor.Result) string {
	var sb strings.Builder
	if r.Output != "" {
		sb.WriteString(r.Output)
	}
	if r.Error != "" {
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("STDERR: ")
		sb.WriteString(r.Error)
	}
	if r.ExitCode != 0 {
		fmt.Fprintf(&sb, "\n[exit code %d]", r.ExitCode)
	}
	if sb.Len() == 0 {
		return "(no output)"
	}
	return sb.String()
}

// SaveHistory serializes the conversation to a JSON file.
func (i *Interpreter) SaveHistory(path string) error {
	data, err := json.MarshalIndent(i.Messages, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// LoadHistory loads conversation from JSON file.
func (i *Interpreter) LoadHistory(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var msgs []messages.Message
	if err := json.Unmarshal(data, &msgs); err != nil {
		return err
	}
	i.Messages = msgs
	return nil
}
