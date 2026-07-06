# GoInterpreter

A stable, fast Go reimplementation of [Open Interpreter](https://github.com/OpenInterpreter/open-interpreter).

**Why Go?** The Python original and current Rust port are fragile. Go gives you a single static binary with reliable process management, clean concurrency, and no dependency hell.

**Default LLM:** Big Pickle via opencode.ai — completely **free** (no key required for basic use).

---

## Quick Start

```bash
# Build
go build -o bin/gointerpreter ./cmd/gointerpreter

# Run (no config needed — uses Big Pickle free tier by default)
./bin/gointerpreter

# With a specific model
ANTHROPIC_API_KEY=sk-ant-... ./bin/gointerpreter

# Flags
./bin/gointerpreter --version
./bin/gointerpreter --model codestral-latest --provider mistral
./bin/gointerpreter --auto-run          # skip permission prompts
./bin/gointerpreter --safe-mode off     # disable security scanning
./bin/gointerpreter --verbose           # show API calls
./bin/gointerpreter --web-dashboard     # start the web dashboard on http://localhost:8080
./bin/gointerpreter --web-dashboard --web-port 3000
```

---

## Features

| Feature | Status |
|---|---|
| Shell code execution (`run_shell`) | ✅ |
| Python code execution (`run_python`) | ✅ |
| Tool-calling loop (LLM → execute → loop) | ✅ |
| SSE streaming + tool calling (OpenAI-compatible, Anthropic native, Ollama native) | ✅ |
| Native screenshot + OCR tools (`take_screenshot`, `ocr_image`) | ✅ |
| Glamour markdown rendering | ✅ |
| Security scanning (rm -rf, curl\|bash, etc.) | ✅ |
| Permission prompts with warning display | ✅ |
| Safe mode (off / ask / auto) + `--auto-run` override | ✅ |
| Multi-provider support (12+ providers) | ✅ |
| CLI flags (--model, --api-key, --provider, ...) | ✅ |
| YAML config + env var override | ✅ |
| Conversation history (save/load JSON) | ✅ |
| Token usage tracking | ✅ |
| Context trimming (avoid token limit errors) | ✅ |
| Voice input / output (STT + TTS, Mistral & local) | ✅ |
| Config dashboard (Bubble Tea TUI) | ✅ |
| Web dashboard (React + Go HTTP server) | ✅ |
| Macro recording & playback + persistent key/value state | ✅ |
| SQLite memory store (sessions / decisions / learnings) | ⚠ built, not yet wired |

---

## Magic Commands (in REPL)

| Command | Description |
|---|---|
| `%help` | List all commands |
| `%reset` | Clear conversation history |
| `%history` | Show conversation with role colors |
| `%context` | Message count + estimated token usage |
| `%trim [N]` | Keep only last N messages (default: 20) |
| `%tokens` | Total API token usage this session |
| `%context` | Current messages + ~token estimate (auto-trim at 8000) |
| `%verbose` | Toggle verbose API logging |
| `%glamour` | Toggle markdown rendering vs. streaming |
| `%auto` | Toggle auto-run (skip permission prompts) |
| `%model` | Show current provider/model/URL |
| `%model <name>` | Switch model mid-session |
| `%dashboard` | TUI dashboard: providers, API keys, favorite models |
| `%menu` | Interactive settings menu |
| `%save [file]` | Save history to JSON (default: history.json) |
| `%load [file]` | Restore history from JSON |
| `%exit` | Exit |

---

## Provider Setup

All switching is via environment variables — no config file needed.

```bash
# Big Pickle (default, free, no key needed for basic use)
./bin/gointerpreter

# Anthropic Claude
export ANTHROPIC_API_KEY=sk-ant-...
export ANTHROPIC_MODEL=claude-3.5-sonnet
./bin/gointerpreter

# Mistral / Codestral (great for code)
export MISTRAL_API_KEY=your-key
export MISTRAL_MODEL=codestral-latest
./bin/gointerpreter

# OpenRouter (routes to any model)
export OPENROUTER_API_KEY=sk-or-...
export OPENROUTER_MODEL=anthropic/claude-3.5-sonnet
./bin/gointerpreter

# Groq (fast inference)
export GROQ_API_KEY=gsk_...
export GROQ_MODEL=llama-3.3-70b-versatile
./bin/gointerpreter

# NVIDIA NIM (free tier)
export NVIDIA_API_KEY=nvapi-...
export NVIDIA_MODEL=meta/llama-3.3-70b-instruct
./bin/gointerpreter

# OpenAI
export OPENAI_API_KEY=sk-...
export OPENAI_MODEL=gpt-4o
./bin/gointerpreter

# DeepSeek
export DEEPSEEK_API_KEY=...
export DEEPSEEK_MODEL=deepseek-chat
./bin/gointerpreter

# Kimi (Moonshot AI)
export MOONSHOT_API_KEY=...
export MOONSHOT_MODEL=kimi-k2.5
./bin/gointerpreter

# Local Ollama
export OLLAMA_MODEL=qwen2.5-coder:14b
./bin/gointerpreter

# Additional from registry (examples)
# export TOGETHER_API_KEY=... ; export TOGETHER_MODEL=meta-llama/Llama-3.3-70B-Instruct-Turbo
# export CEREBRAS_API_KEY=... ; export CEREBRAS_MODEL=llama-3.3-70b
```

Config file alternative (`config.yaml`, see `config.example.yaml`):
```yaml
provider: mistral
model: codestral-latest
api_key: your-key
safe_mode: ask      # off = no scan · ask = scan + confirm · auto = scan + run without prompt
auto_run: false     # independent override that always skips the confirmation prompt
max_tokens: 4096
max_context_tokens: 8000  # auto-trim if over
```

**Source of truth for all providers:** https://kbarbel640-del.github.io/ai-provider-registry/

---

## Config Dashboard

### TUI Dashboard

Open the interactive TUI configurator with:

```bash
./bin/gointerpreter
%dashboard
```

Or launch directly:

```bash
./bin/gointerpreter --dashboard
```

The TUI dashboard has four tabs:

1. **Provider** — pick the active provider
2. **API Keys** — enter keys per provider (masked; only the active provider's key is saved)
3. **Models** — manage a favorite-model list; only favorites appear in `%menu`
4. **Preview & Save** — YAML preview and `ctrl+s` to write `config.yaml`

### Web Dashboard

Launch the React-based web dashboard:

```bash
./bin/gointerpreter --web-dashboard        # http://localhost:8080
./bin/gointerpreter --web-dashboard --web-port 3000
```

The web dashboard reads sessions, decisions, learnings, macros, and search results from the embedded SQLite memory store and lets you view and update providers and settings.

Build the frontend first (output is embedded into the Go binary):

```bash
cd dashboard/app
npm install
npm run build
cd ../..
go build -o bin/gointerpreter ./cmd/gointerpreter
```

Favorite models in `config.yaml`:

```yaml
favorite_models:
  - name: codestral-latest
    provider: mistral
  - name: qwen2.5-coder:14b
    provider: ollama
```

---

## Architecture

```
cmd/gointerpreter/          Entry point, CLI flags, --dashboard, --web-dashboard, version
internal/
├── core/                   Interpreter loop (LLM ↔ executor), context trimming, history
├── llm/                    Clients: OpenAI-compatible, Anthropic native, Ollama native
│                           (all with SSE streaming + tool calling); system prompt, tool defs
├── executor/               Shell + Python execution, security scanning, screenshot/OCR,
│                           dependency auto-install
├── terminal/               REPL, glamour rendering, permission prompts, magic commands,
│                           file tools, key/value state, macro recorder, interactive menu
│   └── dashboard/          Bubble Tea TUI config (Provider / API Keys / Models / Preview)
├── webdashboard/           Go HTTP server + embedded React SPA + REST API
├── voice/                  Speech-to-text + text-to-speech (Mistral + local), race STT,
│                           wake-word detection
├── messages/               Message types, OpenAI format conversion
├── memory/                 Embedded SQLite store (sessions, decisions, learnings, macros,
│                           FTS5 search) — implemented + tested, not yet wired into the loop
└── utils/                  Provider registry + YAML config (CLI > env > file > defaults)
```

---

## Building and Testing

```bash
go build ./...                    # compile everything
go test ./...                     # run all tests (~50 unit + E2E tests)
go test ./internal/core/ -run E2E # only E2E tests (requires internet for BigPickle)
go build -o bin/gointerpreter ./cmd/gointerpreter && ./bin/gointerpreter --version
```

---

## Workspace Note

This project is developed in the [LingLongUndSeinDingDong](../../README.md) multi-agent workspace (Christian + Claude + Grok + Mistral im Aufbau). All work follows the turn-based protocol in `STATUS.md` and `shared/handoffs/`. Tests and dangerous execution happen only in `lab/`.

Provider details come from the [AI Provider Registry](https://kbarbel640-del.github.io/ai-provider-registry/).
