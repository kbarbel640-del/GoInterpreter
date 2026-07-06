# Changelog

## v0.4.2 — 2026-07-06

### Endpoint fixes (Ollama 404 + Mistral TTS 404)

- **Ollama base URL:** `normalizeOllamaBaseURL` only stripped `/v1`, so any base
  URL containing `/api`, `/api/chat`, etc. produced a doubled path
  (`/api/chat/api/chat` → 404). It now reduces any configured URL to the host
  root (stripping `/v1`, `/api`, `/api/chat`, `/api/chat/completions`,
  `/v1/chat/completions`, `/api/generate`) while preserving reverse-proxy
  sub-paths, so the endpoint is appended exactly once. This also fixes the
  documented Ollama Cloud base (`https://ollama.com/api`).
- **Mistral TTS:** the narrator hit a non-existent endpoint/model/voice and
  mis-parsed the response. Fixed against the live API:
  - endpoint `/v1/audio/tts` → `/v1/audio/speech`
  - model `voxtral-tts` (never existed) → `voxtral-mini-tts-latest`
  - voice `de_helena_neutral` (invalid) → `en_paul_neutral` (a real slug from
    `GET /v1/audio/voices`)
  - response is JSON `{"audio_data": <base64 MP3>}`, not raw WAV — now decoded
    correctly, with legacy config values mapped to the valid defaults.
  - new `PlayAudioBytes` plays MP3 via ffplay/mpv/mpg123 (aplay is WAV-only).

### Tests

- Added table-driven tests for Ollama URL normalization and endpoint building,
  Mistral TTS response decoding + legacy-default mapping, and a network-gated
  live TTS synthesis test (skipped without `MISTRAL_API_KEY`).

## v0.4.1 — 2026-07-06

### Ollama tool calling

- The Ollama native client (`/api/chat`) now sends tool definitions and parses
  `tool_calls` from both non-streaming and streaming responses. Previously tools
  were silently dropped, so the interpreter could not execute code via Ollama.
- Message conversion now preserves assistant `tool_calls` and `tool` results
  across loop iterations (`buildOllamaMessages`); Ollama's object-form arguments
  are converted to the standard string form, with synthetic tool-call IDs when
  Ollama omits them. Token usage is mapped from `prompt_eval_count`/`eval_count`.
- Fixed a body-lifetime bug in both Ollama streaming paths: `resp.Body` was
  closed by the outer function's `defer` before the reader goroutine ran
  (`http: read on closed response body`). The close now happens inside the
  goroutine. Verified end-to-end against a local Ollama server.

### Safe mode semantics

- `safe_mode` is now fully wired as three states: `off` (no scanning), `ask`
  (scan + confirm, default), and `auto` (scan + auto-approve). `auto_run`
  remains an independent override that always skips the prompt. Documented in
  `README.md` and `config.example.yaml`.

### Fixes

- Corrected the Anthropic API version header to the stable `2023-06-01`
  (was an invalid `2024-11-13`).

### Docs / cleanup

- README architecture and feature table updated to reflect the voice, dashboard,
  memory, macro, file-tool and state subsystems.
- Removed stray throwaway files (`test_voice.go`, `macro.py`, `__pycache__/`).

## v0.4.0 — 2026-07-06

### Config Dashboard

- New TUI dashboard accessible via `%dashboard` inside the REPL or `--dashboard` on the CLI.
- Four tabs:
  1. **Provider** — select the active provider from the registry.
  2. **API Keys** — enter masked API keys per provider; only the active provider's key is saved to `config.yaml`.
  3. **Models** — manage a `favorite_models` list; favorites are the only models shown in `%menu`.
  4. **Preview & Save** — live YAML preview and `ctrl+s` to write `config.yaml`.
- New `utils.FavoriteModel` type and `favorite_models` config key.
- Model picker menu (`%menu`) now uses favorites when configured, otherwise falls back to the static default list.

### Misc

- Fixed pre-existing build issues in `internal/memory` (unused import, flaky ordering test).

## v0.3.2 — 2026-07-06

### Provider / model / API-key selection overhaul

- Centralized provider registry in `internal/utils/config.go` (`ProviderInfo`) with canonical names, aliases, default base URLs/models and env-var mappings.
- Added providers from the AI Provider Registry: **OpenAI**, **DeepSeek**, **Kimi / Moonshot**.
- Consistent env-var precedence:
  - `PROVIDER` env var and YAML `provider` are treated as explicit and block auto-switching to another provider.
  - When no provider is explicitly set, `*_API_KEY` or `*_MODEL` env vars automatically select the matching provider.
- Model-name heuristic now derives the provider at runtime: `codestral`→Mistral, `:`→Ollama, `/`→OpenRouter, `meta/`→NVIDIA, `gpt-`→OpenAI, `claude-`→Anthropic, `deepseek-`→DeepSeek, `kimi-`→Kimi.
- New `utils.SwitchModel()` helper used by `%model <name>` and the interactive menu so runtime model switches automatically update provider and base URL.

### Base URL / endpoint fixes

- OpenAI-compatible clients and Anthropic now append `/v1` automatically if the configured base URL is missing it.
- Ollama client normalizes the base URL by stripping a trailing `/v1`, so `/api/chat` is reached correctly.

### Build / REPL fixes

- Fixed `go vet` errors in `internal/terminal/magic.go` caused by `Println` calls containing format-like sequences.
- Interactive menu model selection now correctly updates provider and base URL via `SwitchModel()`.

### Tests

- Extended `internal/utils` and `internal/llm` tests for provider detection, model switching, env-var precedence, and base-URL normalization.
- Added `clearProviderEnv()` test helper to isolate tests from the calling shell environment.

### Docs

- Updated `README.md` and `config.example.yaml` with the new providers and corrected environment-variable examples.

---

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
