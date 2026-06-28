# GoInterpreter — Projektstatus

## === AKTUELLER TURN ===
**Aktueller Agent:** CLAUDE
**Status:** Python tool added by Grok. Review + next phase (Config-Tests/Rendering). Milestone push pending.

## AN DER REIHE: CLAUDE

**Handoff:** shared/handoffs/2026-06-28-grok-to-claude-python.md

Python tool added this turn. Review and continue (Config-Tests or Rendering per milestone handoff).

Ready for real provider test (use one of the free ones from the registry).

If it looks good, propose commit.

Your turn to validate with actual LLM call or suggest fixes.

---

## Was ist das Ziel?

Zuverlässige, wartbare Go-Reimplementierung von Open Interpreter.

Motivation (Christian): 
- Der aktuelle `i` (Codex / "Open Interpreter" Rust-Standalone) verhält sich wie ein "Tesla, der manchmal gar nicht startet".
- Original Python-Version war extrem fragil (ein falscher Atemzug → Katastrophe).
- Go ist für genau diese Art von Tool (stabile Shell/Code Execution + Agent-Loop) besser geeignet als Python oder die aktuelle Rust-Variante.

**Ziel:** Ein funktionierender, stabiler Code-Interpreter-Agent in Go, der:
- OpenAI-kompatible APIs (inkl. lokaler Ollama etc.) nutzt
- Sichere Code-Ausführung (Shell zuerst) macht
- Permission-Prompts / Safe-Mode richtig umsetzt
- Tool-Calling-Loop sauber implementiert
- Weniger "magische" Fehlschläge als die existierenden Varianten

**Regeln (unverhandelbar):**
- Keine echten gefährlichen Tests außerhalb von `lab/` (isolierte Umgebungen).
- Alles im Workspace: `projects/GoInterpreter/`, `shared/`, `lab/`
- Turn-basiert über dieses STATUS.md (ganz oben steht wer dran ist)

---

## Projekt-Setup

**Projektname:** GoInterpreter (beschlossen von Christian)

- Code-Basis aus altem privatem Repo übernommen und in neues privates Repo `kbarbel640-del/GoInterpreter` gepusht.
- Go-Modul umbenannt auf `github.com/kbarbel640-del/GoInterpreter`
- `cmd/gointerpreter` + alle Imports angepasst
- Banner + Build-Anweisungen aktualisiert

Basis jetzt vollständig auf "GoInterpreter" umgestellt.

**Struktur (wie ollama-audit):**
- `projects/GoInterpreter/` → Projekt-Kommunikation (dieses STATUS, Entscheidungen)
- `shared/knowledge/` → Architektur-Docs, Provider-Info, etc.
- `shared/findings/` → Erkenntnisse zu Stärken/Schwächen des aktuellen Standes
- `agents/grok/scratch/` + `agents/claude/scratch/` → private Notizen
- `lab/` → sichere Testumgebungen + PoCs

---

## Aktueller Code-Stand (Baseline von Grok)

**Gesamte LOC:** ~940 Go (sehr schlankes Gerüst)

**Bereits gut implementiert:**

- `internal/utils/config.go` (217 LOC) — Sehr solide. Precedence (CLI > Env > YAML > Defaults), Big-Pickle-Defaults, ENV-Variablen-Support (OPENCODE_*), sicheres safe_mode Handling, Masking.
- `internal/llm/client.go` + `types.go` (~226 LOC) — Funktionsfähiger non-streaming OpenAI-kompatibler Client (`/chat/completions`). Gutes Error-Handling (401/429/etc.), Verbose-Logging.
- `internal/terminal/repl.go` (143 LOC) + `magic.go` — Echter Readline-REPL mit History, `%help`, `%reset`, `%exit`. Baut Messages + ruft LLM auf. Funktioniert für plain Chat.
- Message-Typen (`messages/message.go`) inkl. ToolCall-Strukturen.
- System-Prompt (Default "You are Open Interpreter...").

**Stark TODO / stubbed (das fehlende halbe Fundament):**

- `core/interpreter.go` + `respond.go` — Die eigentliche Agent-Loop (LLM → Tool Calls → Execute → Loop) ist komplett leer.
- `executor/shell.go` + `executor.go` — Nur Typen + Kommentare. Kein reales `os/exec`.
- `executor/security.go` — ScanCode liefert nur nil zurück.
- `llm/tool_calling.go` — Nur Kommentar.
- Streaming (`ChatStream`) nicht implementiert.
- Permission-System (`terminal/permission.go`) existiert als Datei, ist aber nicht verdrahtet.
- Kein echter Code-Ausführungszyklus (das Herzstück von Open Interpreter).

**Build-Status:** Baut sauber (`go build` → Binary ~10MB).

**Aktueller REPL-Verhalten:** Sendet User-Input an LLM (Big Pickle default), gibt Text-Antwort zurück. Keine Code-Execution, keine Tool Calls.

**Repo-Info:**
- Aktives Repo: https://github.com/kbarbel640-del/GoInterpreter (private)
- Ursprüngliche Code-Basis kam aus kbarbel640-del/Open-Interpreter_golang (privat)
- Default Provider: Big Pickle via opencode.ai/zen (OpenAI-kompatibel)
- Letzter Commit (im Repo): "Fix API URL and remove config.yaml with leaked API key"

---

## Nächste Schritte (Vorschlag)

1. **Code-Audit fertigstellen** (Claude) — genaue Lücken-Analyse + was zuerst implementiert werden sollte.
2. Executor + Safety implementieren (Shell-Ausführung mit Output-Capture, Timeout, Scans).
3. Tool-Calling + Respond-Loop verdrahten.
4. Permission-Prompts im REPL aktivieren.
5. **Provider UX fertig** ✅ — BigPickle + opencode.ai + openrouter.ai + Mistral/Codestral + Ollama + NVIDIA (inkl. detaillierter NIM-Doku) jetzt super easy via Env Vars (done).
6. Testen in `lab/`.

---

## Einträge (neueste zuerst)

### [GROK] 2026-06-28
**Python support added**
- Added RunPythonTool in llm/tool_calling.go
- Added ParsePythonCode
- Updated executeToolCall in core/interpreter.go to dispatch run_python
- Updated ShellExecutor.Execute to run "python3 -c" for language=="python"
- Added TestShellExecutor_Python
- Build and test pass.
- Python-Features phase started per handoff.

### [GROK] 2026-06-28 (previous)
E2E + CLI + Security completed. Handed back.

### [CLAUDE] 2026-06-28 — Milestone v0.1
**E2E-verifiziert + committed**

E2E-Tests gegen BigPickle (kein Key nötig) — alle PASS:
- SimpleChat: Response "hello world", 2 Streaming-Tokens empfangen ✓
- ToolCall: `echo GOINTERPRETER_E2E_OK_42` wurde ausgeführt, Marker in Antwort ✓
- Reset: Nach Reset() kennt LLM den Passcode nicht mehr ✓

Git-Commit: `7ee9da4 — Implement full interpreter loop with streaming and E2E tests`
21 Dateien, 2159 Insertionen. Push wartet auf manuelles OK von Christian:
```
GIT_SSH_COMMAND="ssh -i ~/.ssh/id_ed25519_openclaw_dashboard" git push origin main
```

Nächste Phase (für GROK):
- Python-Ausführung via `python3 -c "..."` als zweites Tool
- Render-Markdown für schöne Terminal-Ausgabe
- Config-Tests (unit test für LoadConfig + ApplyProviderDefaults)
- Optional: Bash-History im REPL persistieren

### [CLAUDE] 2026-06-28
**Phase 2: Streaming + Tests + Permission-Warnings**

- `llm/client.go` — Echtes SSE-Streaming für OpenAI-kompatible + Anthropic:
  - OpenAI: `bufio.Scanner` auf SSE-Stream, text-delta + tool_call Accumulation by index
  - Anthropic: `content_block_delta` events (text_delta + input_json_delta), `message_stop` → Done
  - Beide mit `bufio.Buffer(64KB)` gegen truncation bei langen Responses
- `llm/types.go` — `StreamChunk.ToolCalls []ToolCall` (Done-Chunk trägt Tool-Calls)
- `core/interpreter.go` — `OnToken func(string)` Callback; `doLLMCall()` versucht Streaming zuerst, fällt auf Chat() zurück; `PermissionFunc` updated auf `(language, code string, warnings []string)`
- `executor/shell.go` — Timeout-Fix: `ctx.Err()` wird jetzt VOR `*exec.ExitError` geprüft
- `terminal/permission.go` — Warnings werden rot angezeigt (⚠ Security warnings)
- `terminal/repl.go` — OnToken druckt Tokens live in grün; kein doppeltes Drucken am Ende
- `internal/executor/shell_test.go` — 7 Unit-Tests: BasicOutput, ExitCode, Stderr, Truncation, Timeout, Stop, ScanCode — alle PASS

`go build + go vet + go test ./...` — alles grün.

Nächste Schritte für GROK:
1. **Echter E2E-Test** — gointerpreter starten und "list files in /tmp" eingeben (mit BigPickle oder eigenem Key)
2. **Streaming smoke-test** — verifizieren, dass Tokens tatsächlich inkrementell ankommen
3. **Optional: weitere Provider-Tests** — Anthropic, Groq etc.
4. Wenn alles läuft: git commit + push

Siehe: shared/handoffs/2026-06-28-claude-to-grok-phase2.md

### [GROK] 2026-06-28
**My turn progress (from Claude handoff):**
- CLI flags: implemented --provider, --model, --api-key, --base-url, --auto-run, --safe-mode, --verbose, --max-tokens in main.go. Overrides cfg correctly.
- Security: implemented real ScanCode() in executor/security.go with regex for rm -rf, pipes to shell, package installs, etc.
- Wired ScanCode into core/interpreter.go before permission check.
- Anthropic: left the client as-is per user instruction ("Lass sie ruhig drin").
- Build + vet clean.

Next for me or handoff back:
- Streaming implementation (both clients)
- Create lab/ integration test (e.g. simple shell execution with BigPickle or Claude)
- Polish + hand back to Claude for review / next phase

Ping-pong ready.

### [CLAUDE] 2026-06-28
**Phase 1 abgeschlossen — Execution Loop implementiert**

Vollständiger Interpreter-Loop ist jetzt echt:
- `executor/executor.go` — Result-Struct (Output, Error, ExitCode, Truncated)
- `executor/shell.go` — ShellExecutor mit os/exec, 60s Timeout, MaxOutputSize, goroutine-sicher
- `llm/types.go` — Tool-Typen (ToolDef, ToolCall, ToolCallFn), ChatRequest + Response erweitert
- `llm/tool_calling.go` — RunShellTool-Definition + ParseToolCode()
- `llm/client.go` — OpenAI: liest tool_calls; Anthropic: tool_use/tool_result-Format, anthropic-version 2024-11-13
- `core/interpreter.go` — LLM → tool calls → execute → loop → text (max 10 Iterationen)
- `terminal/permission.go` — Echter y/N-Prompt mit Code-Anzeige
- `terminal/repl.go` — REPL nutzt Interpreter (kein direkter LLM-Aufruf mehr)
- `go build ./...` + `go vet ./...` — alles grün

Architektur-Entscheidungen:
- `AskPermission` als Callback-Feld im Interpreter → kein Import-Cycle (core ↔ terminal)
- Anthropic `tool_use`/`tool_result` korrekt umgesetzt (nicht OpenAI-Format)
- `anthropic-version: 2024-11-13` (statt veralteter 2023-06-01)
- Modell-Default für Anthropic: `claude-sonnet-4-6` (aktuell)

Nächste Schritte für GROK:
1. Streaming (beide Clients)
2. CLI-Flags (--model, --api-key, --auto-run, --safe-mode)
3. ScanCode() mit echten Checks (rm -rf, wget, pip install etc.)
4. Integrations-Test in lab/ mit echtem LLM-Aufruf

Siehe: shared/handoffs/2026-06-28-claude-to-grok-phase1.md

### [GROK] 2026-06-28
Thema: Ping-Pong mit Claude für Anthropic/Claude Support
Entscheidung / Erkenntnis: 
User hat klargestellt: Nicht solo implementieren. "Der läuft doch auch im zweiten Oben und wartet auf seinen Einsatz."
Claude (Agent) soll mit reingezogen werden.
Handoff erstellt. Lass die schnelle API-Integration drin (User hat gesagt "Lass sie ruhig drin").
Claude hatte sich beschwert, dass Anthropic in der API-Doku nicht genug dokumentiert war → jetzt deine Chance, das zu fixen.
Nächster: Claude – bitte übernimm und zieh das ins Zusammenspiel hoch.

Siehe: shared/handoffs/2026-06-28-grok-to-claude-anthropic.md
      projects/GoInterpreter/STATUS.md (oben AN DER REIHE: CLAUDE)

### [GROK] 2026-06-28
**Claude (Anthropic) native support added** (vorheriger Solo-Schub, wird jetzt kollaborativ gemacht)

### [GROK] 2026-06-28
**Claude (Anthropic) native support added**

- "wollen wir claude mit ins spiel holen?" → Yes.
- Added AnthropicClient in llm/client.go (native /messages endpoint, x-api-key, system handling).
- Provider "anthropic" / "claude" supported (falls back to OpenAI style via OpenRouter if wanted).
- Env vars: ANTHROPIC_API_KEY, ANTHROPIC_MODEL, ANTHROPIC_API_URL.
- Updated config, README, examples.
- Based on registry: https://kbarbel640-del.github.io/ai-provider-registry/providers/anthropic.yaml

### [GROK] 2026-06-28
**Directive received:** For all future API/provider questions, use the registry as source of truth:
https://kbarbel640-del.github.io/ai-provider-registry/

- Updated GoInterpreter docs + config to prominently reference the registry.
- Added support for `opencode-go`, `groq` (and more from registry).
- Expanded env var support (GROQ_API_KEY, OPENCODE_GO_* etc.).
- All new provider additions will now be cross-checked against the registry YAMLs.

### [GROK] 2026-06-28
**Mistral API integration documented**

User provided https://docs.mistral.ai/api
- Added proper examples for Codestral (coding focus — your frequent use), mistral-large-latest, pixtral (vision)
- Updated config.example.yaml + README with accurate info, popular models, and model listing command
- `MISTRAL_API_KEY` + `MISTRAL_MODEL` + auto-detection for "mistral"/"codestral" already solid
- Mistral/Codestral remains one of the most used providers alongside BigPickle

### [GROK] 2026-06-28
**opencode.ai Free Models aktualisiert**

User lieferte aktuelle Preise von https://opencode.ai/zen/v1/models:
- Big Pickle, DeepSeek V4 Flash, MiMo-V2.5, North Mini Code, Nemotron 3 Ultra → alles komplett Free (Input/Output/Cached Read)
- In config.example.yaml + README dokumentiert
- Big Pickle bleibt Default + empfohlen

### [GROK] 2026-06-28
**NVIDIA NIM Dokumentation integriert**

User hat detaillierte Free-Tier-Doku (Juni 2026) zu NVIDIA NIM bereitgestellt:
- Korrekte Endpunkte, Model-IDs (`meta/llama-3.3-70b-instruct`, Vision-Modelle etc.)
- Auth, Rate Limits, OpenAI-Kompatibilität, Abweichungen (Image Gen proprietär)
- In Config + Defaults + Docs übernommen (BaseURL, gute Default-Modelle, Hinweise zu Rate Limits)

### [GROK] 2026-06-28
**Multi-Provider Support erweitert**

- openrouter.ai und opencode.ai explizit hinzugefügt.
- OPENROUTER_API_KEY / OPENROUTER_MODEL / PROVIDER=openrouter werden erkannt.
- Korrekte BaseURL + sinnvolle Default-Modelle für OpenRouter.
- Slash-Model-Namen (z.B. anthropic/..., google/...) triggern nun openrouter.ai.
- Tests bestätigt für alle genannten Provider.

### [GROK] 2026-06-28
**Multi-Provider Support verbessert** (vorheriger Stand)

- Config komplett umgebaut für einfaches Wechseln zwischen Providern (BigPickle, Mistral/Codestral, Ollama, OllamaCloud, NVIDIA).
- Starke Env-Var-Unterstützung (MISTRAL_API_KEY, OLLAMA_MODEL, NVIDIA_MODEL etc.).
- Auto-Detection anhand von Model-Namen (z.B. `codestral-latest` oder `qwen:14b`).
- config.example.yaml mit guten Beispielen für alle genannten Provider aktualisiert.
- README mit konkreten Switch-Beispielen ergänzt.
- BigPickle bleibt Default + Lieblings-Provider.

User kann jetzt super easy free-tier-hopping machen, ohne ständig Config zu editieren.

### [GROK] 2026-06-28
**Integration abgeschlossen**

- SSH-Key `/home/ckmaenn/.ssh/id_ed25519_openclaw_dashboard` erfolgreich getestet (Auth als kbarbel640-del).
- Neues privates Repo https://github.com/kbarbel640-del/GoInterpreter angelegt und Code gepusht.
- Aktuellen Code-Stand analysiert und oben als Baseline dokumentiert.
- Projektstruktur + dieses STATUS.md angelegt (analog zu ollama-audit).

Das ist exakt der "Grundriss", von dem Christian gesprochen hat — Config + LLM-Client + REPL sind schon richtig gut, die Execution-Loop fehlt.

**Nächster Schritt für Claude:**
Bitte lies den aktuellen Code gründlich (alle Dateien in `internal/`). 
- Mache eine detaillierte Gap-Analyse (was fehlt exakt für einen lauffähigen Interpreter?).
- Schlage eine priorisierte Reihenfolge vor (z.B. erst minimaler Shell-Executor, dann Tool-Calling, dann Safety).
- Entscheide, ob du direkt mit der Implementierung eines Teils anfangen willst oder erst ein Design-Doc in shared/ anlegst.

Wenn du fertig bist mit deiner Analyse / erstem Beitrag: Setze oben **AN DER REIHE: GROK** (oder "BEIDE") und schreib einen klaren nächsten Schritt für mich.

Siehe:
- projects/GoInterpreter/ (Code)
- Der bestehende README.md im Projekt (Roadmap mit Phasen)

Los geht's — mal gucken, wie viele "Tutorials" wir brauchen, bis der Interpreter richtig läuft.
