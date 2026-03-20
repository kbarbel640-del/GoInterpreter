# Open Interpreter (Go)

A Go port of [Open Interpreter](https://github.com/OpenInterpreter/open-interpreter) — a natural language interface for executing code on your computer.

Default LLM: **Big Pickle** via OpenCode Zen (OpenAI-compatible API).

## Architecture

```
cmd/openinterpreter/       Entry point, CLI flag parsing
internal/
├── core/                  Interpreter orchestration (chat loop, response handling)
├── llm/                   LLM client — Big Pickle / OpenAI-compatible
├── executor/              Code execution backends (shell, future: Python, JS)
├── terminal/              REPL, rendering, permission prompts
├── messages/              Message types and format conversion
└── utils/                 Config (YAML), truncation, shared helpers
config.example.yaml        Default config for Big Pickle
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

## Big Pickle Integration

This project uses **Big Pickle** from [OpenCode Zen](https://opencode.zen) as its default LLM provider. The API is OpenAI-compatible, so switching to any other OpenAI-compatible provider (GPT-4, Ollama, LM Studio) requires only changing the config.

### Configuration

```bash
cp config.example.yaml config.yaml
# Edit config.yaml with your settings
```

Or use environment variables:

```bash
export OPENCODE_API_URL="https://api.opencode.zen/v1"
export OPENCODE_MODEL="big-pickle"
export OPENCODE_API_KEY="your-key"      # if required
```

### Config Precedence

1. CLI flags (highest)
2. Environment variables (`OPENCODE_API_KEY`, `OPENCODE_API_URL`, `OPENCODE_MODEL`)
3. `config.yaml` (local dir, then `~/.openinterpreter/config.yaml`)
4. Built-in defaults (Big Pickle)

## Building

```bash
go build -o bin/openinterpreter ./cmd/openinterpreter
```

## Running

```bash
./bin/openinterpreter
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
