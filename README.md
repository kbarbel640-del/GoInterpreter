# GoInterpreter

**Workspace-Kontext:** Dieses Projekt wird im LingLongUndSeinDingDong Multi-Agent-Workspace bearbeitet (Christian + Claude + Grok). Alle Arbeit folgt dem Turn-basierten Protokoll über `STATUS.md`.

**Wichtige Regeln:**
- Tests / gefährliche Ausführung **ausschließlich** in `lab/`
- Turn-basiert: Oben in `STATUS.md` steht **AN DER REIHE: ...**
- Private Notizen nur in `agents/<name>/scratch/`
- Geteiltes Wissen in `shared/knowledge/` und `shared/findings/`

---

GoInterpreter — eine Go-Reimplementierung von [Open Interpreter](https://github.com/OpenInterpreter/open-interpreter).

**Repo:** https://github.com/kbarbel640-del/GoInterpreter (privat)

Ein stabiler Code-Interpreter-Agent in Go.

Default LLM: **Big Pickle** (via OpenCode Zen) — currently **Free** for input/output/cached.

Strong multi-provider support for:
- **BigPickle / opencode.ai** (many free models) + **opencode-go**
- **openrouter.ai**
- **Mistral** (Codestral etc.)
- **Anthropic Claude** (native: claude-3.5-sonnet, haiku, opus)
- Ollama + Ollama Cloud
- Groq, Together, Cerebras, etc.
- **NVIDIA NIM**
- Any other OpenAI-compatible endpoint

**Source of truth for providers & models:** https://kbarbel640-del.github.io/ai-provider-registry/
(Use `llms.txt` or `registry.json` for machine-readable data.)

All switching is done via environment variables (recommended for free tier hopping).

## Architecture (intern)

```
cmd/gointerpreter/       Entry point, CLI flag parsing
internal/
├── core/                  Interpreter orchestration (chat loop, response handling)
├── llm/                   LLM client — OpenAI-compatible (BigPickle, Mistral, OpenRouter, Ollama, NVIDIA, ...)
├── executor/              Code execution backends (shell, future: Python, JS)
├── terminal/              REPL, rendering, permission prompts
├── messages/              Message types and format conversion
└── utils/                 Config (YAML), truncation, shared helpers
config.example.yaml        Examples for BigPickle + Mistral + Ollama + NVIDIA
```

## Components

| Package    | Python Equivalent                          | Description                              |
|------------|--------------------------------------------|------------------------------------------|
| `core`     | `core/core.py`, `respond.py`              | Main Interpreter struct, chat loop       |
| `llm`      | `core/llm/`                               | OpenAI-compatible client (Big Pickle)    |
| `executor` | `core/computer/terminal/`                 | Code execution, output capture           |
| `terminal` | `terminal_interface/`                     | Interactive REPL, markdown rendering     |
| `messages` | `llm/utils/convert_to_openai_messages.py` | Message format conversion                |
| `utils`    | `core/utils/`                             | YAML config, output truncation           |

## Multi-Provider Support

GoInterpreter is built around **OpenAI-compatible APIs**, making it trivial to switch between providers.

### Quick Environment Variable Examples

```bash
# BigPickle (your favorite)
export OPENCODE_API_KEY=your-key
export OPENCODE_MODEL=big-pickle

# opencode.ai API (many free models)
export OPENCODE_API_KEY=your-key
export OPENCODE_MODEL=big-pickle
# Free models (as of June 2026):
#   Big Pickle, DeepSeek V4 Flash, MiMo-V2.5, North Mini Code, Nemotron 3 Ultra
# List models: curl https://opencode.ai/zen/v1/models

# openrouter.ai (routes to tons of models)
export OPENROUTER_API_KEY=sk-or-yourkey
export OPENROUTER_MODEL=anthropic/claude-3.5-sonnet
# examples: meta-llama/llama-3.1-70b, mistralai/codestral-22b, openai/gpt-4o

# Mistral / Codestral (very often used)
export MISTRAL_API_KEY=your-key
export MISTRAL_MODEL=codestral-latest
# Popular: codestral-latest (code), mistral-large-latest, pixtral-large-latest (vision)
# Docs: https://docs.mistral.ai/api
# Base: https://api.mistral.ai/v1

# Local Ollama
export OLLAMA_MODEL=qwen2.5-coder:14b
# (or deepseek-coder, llama3.1, etc.)

# Ollama Cloud
export OLLAMA_API_URL=https://ollama.com/api
export OLLAMA_MODEL=...

# NVIDIA API (NIM free tier)
export NVIDIA_API_KEY=nvapi-...
export NVIDIA_MODEL=meta/llama-3.3-70b-instruct
# Good free models: meta/llama-3.3-70b-instruct, qwen/qwen2.5-coder-32b-instruct, mistralai/mixtral-8x7b-instruct
# Vision: meta/llama-3.2-11b-vision-instruct
# Base: https://integrate.api.nvidia.com/v1

# Anthropic Claude (native support)
export ANTHROPIC_API_KEY=sk-ant-...
export ANTHROPIC_MODEL=claude-3.5-sonnet
```

Just run `./bin/gointerpreter` after setting the variables — no config.yaml needed for simple switches.

### opencode.ai Free Models
From https://opencode.ai/zen/v1/models (Pay-as-you-go, all listed are Free):

- Big Pickle (Input/Output/Cached Read: Free)
- DeepSeek V4 Flash
- MiMo-V2.5
- North Mini Code
- Nemotron 3 Ultra

You can list all available models with:
```bash
curl https://opencode.ai/zen/v1/models
```

Big Pickle is the recommended default (completely free).

### NVIDIA NIM Notes
- Key format: starts with `nvapi-` (get from build.nvidia.com)
- Endpoint: `https://integrate.api.nvidia.com/v1`
- Fully OpenAI-compatible for chat + vision (use the same `image_url` format).
- Free tier: ~40 requests per minute per model.
- Recommended current models (as of June 2026): `meta/llama-3.3-70b-instruct`, `qwen/qwen2.5-coder-32b-instruct`.
- Image generation uses a different proprietary endpoint (not supported via the generic client yet).

### Configuration File

```bash
cp config.example.yaml config.yaml
# Then edit base_url + model (or use env vars — they win)
```

See `config.example.yaml` for full examples of all supported providers.

## Building

```bash
go build -o bin/gointerpreter ./cmd/gointerpreter
```

## Running

```bash
./bin/gointerpreter
```

## Roadmap

- [ ] Phase 1: Project structure and interfaces (current)
- [ ] Phase 2: YAML config loader (Big Pickle defaults)
- [ ] Phase 3: LLM client with OpenCode Zen API (streaming + tool calling)
- [ ] Phase 4: Shell executor (bash/sh code execution)
- [ ] Phase 5: Terminal REPL with permission prompts
- [ ] Phase 6: Markdown rendering and syntax highlighting
- [ ] Phase 7: Safety features (code scanning, output truncation)
- [ ] Phase 8: Additional language support (Python, JavaScript)
