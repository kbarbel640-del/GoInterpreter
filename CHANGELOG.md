# Changelog

## v0.1.0 — 2026-06-28

Initial release of GoInterpreter — a stable Go reimplementation of Open Interpreter.

### Features

**Core interpreter loop**
- LLM → tool call → execute → loop until final text answer (max 10 iterations)
- Shell execution (`run_shell`) via `bash -c` with timeout, output capture, and size limits
- Python execution (`run_python`) via `python3 -c`
- SSE streaming for both OpenAI-compatible and Anthropic native APIs
- Live token display via configurable `OnToken` callback
- Glamour markdown rendering in REPL (toggle with `%glamour`)

**Multi-provider support**
- BigPickle / opencode.ai (default, free, no key required)
- Anthropic Claude (native `/messages` API, `tool_use`/`tool_result` format)
- Mistral / Codestral
- OpenRouter
- NVIDIA NIM
- Groq
- Ollama (local and cloud)
- Any OpenAI-compatible endpoint

**Security**
- Permission prompts with `y/N` before code execution
- Security scanner (`ScanCode`) detects: `rm -rf /`, `curl|bash`, `pip install`, `dd if=`, fork bombs, and more
- `AutoRun=true` suppresses the prompt but always prints warnings to stderr
- `SafeMode=off` suppresses warning display but never skips the prompt
- History files saved with `0o600` permissions (owner-only)

**Configuration**
- Precedence: CLI flags > environment variables > YAML file > defaults
- 9+ provider shortcuts via env vars (`ANTHROPIC_API_KEY`, `MISTRAL_API_KEY`, etc.)
- `config.example.yaml` with documented examples for all providers

**REPL magic commands**

| Command | Description |
|---|---|
| `%help` | List commands |
| `%reset` | Clear history |
| `%history` | Show conversation with colors |
| `%context` | Message count + ~token estimate |
| `%trim [N]` | Keep last N messages (default: 20) |
| `%tokens` | Session token usage |
| `%glamour` | Toggle markdown rendering |
| `%auto` | Toggle auto-run |
| `%verbose` | Toggle verbose logging |
| `%model [name]` | Show or switch model |
| `%save [file]` | Save history to JSON |
| `%load [file]` | Load history from JSON |
| `%exit` | Quit |

**CLI flags**
```
--provider, --model, --api-key, --base-url
--auto-run, --safe-mode, --verbose, --max-tokens
--version
```

### Bug fixes (from ultracode multi-agent review)

- **Permission bypass**: AutoRun and SafeMode were previously ANDed together, allowing either flag alone to bypass all security. Now independent: AutoRun=true suppresses the prompt but always shows warnings; SafeMode=off only suppresses warning display.
- **Chat() history corruption**: Failed LLM calls after the first iteration left orphaned messages in the conversation history. Fixed with `savedLen` snapshot + unconditional rollback.
- **OpenAI SSE truncation**: Stream ending without `[DONE]` sentinel now returns an error instead of silently returning a partial response as success.
- **SSE tool call index gaps**: Tool call accumulation used sequential index iteration (`for i := 0; i < len(map)`) which dropped entries at non-sequential indices. Now uses `sort.Ints` over map keys.
- **Anthropic HTTP errors**: Non-200 responses now use `classifyHTTPError()` for user-friendly messages (same as OpenAI client), instead of dumping raw JSON.
- **ShellExecutor Stop() race**: `s.cancel` is now cleared to `nil` under mutex after execution ends, accurately representing idle state.
- **Config provider override**: `applyProviderDefaults` no longer overrides BaseURL for explicitly-set providers when `NVIDIA_API_KEY` or `OPENROUTER_API_KEY` are present in the environment.

### Test coverage

~63 unit and integration tests across 6 packages:
- `internal/core`: interpreter loop, history save/load, context management, permission interface
- `internal/executor`: shell execution, Python, timeout, truncation, security scan
- `internal/llm`: SSE streaming (8 tests: OpenAI + Anthropic), client construction, error handling
- `internal/messages`: OpenAI format conversion, JSON roundtrip
- `internal/terminal`: glamour renderer
- `internal/utils`: config loading, provider defaults, YAML parsing, env vars

4 E2E tests against BigPickle (free, no key): SimpleChat, ToolCall (shell), PythonTool, Reset.

### Known limitations

- No streaming display during tool-call iterations (only final text response streams)
- No context-limit auto-detection (use `%trim` manually or `TrimHistory()`)
- Dual message type system (`messages.Message` vs `llm.Message`) with redundant conversion paths — architectural cleanup planned for v0.2
- Anthropic streaming tests cover basic cases; complex multi-tool scenarios untested with real API
