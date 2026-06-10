# Marcus Code — Agent Harness Builder Prompt

**Document type:** Master prompt / coding-ready product specification  
**Product name:** `marcus-code`  
**Goal:** Build a terminal-native coding agent harness inspired by Claude Code-style workflows, implemented with a Go-first architecture, while supporting Claude, OpenAI-compatible APIs, Gemini, Ollama, GitHub Copilot CLI, MCP tools, and local/custom providers.

---

## 0. Research Snapshot

Use this as the factual baseline when generating the implementation.

1. **Claude Agent SDK** gives application developers the same tools, agent loop, and context management that power Claude Code, and currently exposes programmable SDKs in **Python** and **TypeScript**. It includes built-in tools for reading files, running commands, and editing code.
   - Source: https://code.claude.com/docs/en/agent-sdk/overview
2. **Anthropic Claude API client SDKs** include a **Go SDK** for direct Messages API integrations, with type safety, streaming, retries, and error handling.
   - Source: https://platform.claude.com/docs/en/cli-sdks-libraries/overview
3. **Claude Code-style features** publicly documented include CLI sessions, pipe mode, resume/continue, MCP integration, hooks, skills, settings, checkpointing/reference pages, file editing, command execution, and permissions.
   - CLI: https://code.claude.com/docs/en/cli-reference
   - MCP: https://code.claude.com/docs/en/mcp
   - Hooks: https://code.claude.com/docs/en/hooks
   - Skills: https://code.claude.com/docs/en/skills
4. **MCP** is a JSON-RPC based protocol with a data layer and transport layer. Servers expose tools, resources, prompts, and notifications. Standard transports include `stdio` and `Streamable HTTP`.
   - Architecture: https://modelcontextprotocol.io/docs/learn/architecture
   - Transports: https://modelcontextprotocol.io/specification/2025-03-26/basic/transports
   - Resources: https://modelcontextprotocol.io/specification/2025-06-18/server/resources
5. **OpenAI platform** supports agent workflows through Agents SDK and Responses API, and supports grounding/actions via tools and MCP-style remote integrations.
   - Source: https://openai.com/api/
6. **Gemini API** supports function calling, standard generation, streaming, and real-time APIs. Function calling connects models to tools and external APIs.
   - Function calling: https://ai.google.dev/gemini-api/docs/function-calling
   - API reference: https://ai.google.dev/api
7. **Ollama API** provides local streaming endpoints such as `/api/generate` and `/api/chat`; `/api/chat` can accept messages and tools when supported.
   - Source: https://ollama.readthedocs.io/en/api/
8. **GitHub Copilot CLI** is terminal-native, can read/modify/execute files after approval, supports session resume, scheduled prompts, custom instructions, skills, and sandbox mode.
   - Source: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/overview
9. **Go** is suitable for a CLI/runtime harness because it has built-in concurrency, a strong standard library, and cross-platform distribution characteristics. Current stable baseline for this spec: **Go 1.26+**.
   - Source: https://go.dev/
   - Release notes: https://go.dev/doc/go1.26

**Important implementation implication:**  
Because Claude Agent SDK is Python/TypeScript, `marcus-code` must not pretend that Claude Agent SDK is Go-native. Use this architecture instead:

```text
Go core harness
  ├─ Direct provider adapters: Anthropic Go SDK, OpenAI-compatible REST, Gemini REST, Ollama REST
  ├─ Claude Agent SDK bridge: TypeScript or Python sidecar process
  ├─ MCP client: stdio + Streamable HTTP
  └─ External CLI provider bridge: GitHub Copilot CLI, custom CLIs
```

---

# 1. The Master Prompt

Copy the prompt below into Claude Code, Codex, or another coding agent to generate the project.

```text
You are a principal engineer and AI agent runtime architect.

Build a production-grade, open, terminal-native coding agent harness named `marcus-code`.

The product should be inspired by public Claude Code-style developer workflows, but it must not claim to be Claude Code, must not copy proprietary internals, and must not use Anthropic/Claude branding except where naming an integration adapter such as `anthropic` or `claude-agent-sdk-bridge`.

The goal is to build a Go-first agent harness that can:
- run autonomous or supervised coding sessions inside a repository,
- read/search/edit files,
- execute shell commands through a permission gate,
- connect to MCP servers,
- support hooks, skills, slash commands, subagents, memory, checkpoints, diffs, and tracing,
- integrate with multiple providers: Claude, OpenAI-compatible APIs, Gemini, Ollama, GitHub Copilot CLI, MCP tools, and OpenAI Chat Completions/Responses-style APIs.

Use the public documentation assumptions below:
- Claude Agent SDK is programmable in Python and TypeScript, not Go-native. Use it through a sidecar bridge.
- Anthropic Claude API has a Go SDK for direct API calls.
- MCP is JSON-RPC based and should support stdio and Streamable HTTP transports.
- Gemini supports function calling and REST APIs.
- Ollama supports local `/api/generate` and `/api/chat` APIs.
- GitHub Copilot CLI should be treated as an external CLI provider, not as an internal SDK. Never bypass its own user approval/trust model.

Deliver a complete repository skeleton with working core flows, clean interfaces, and enough implementation for a developer to run locally.

Use this tech stack:

Core:
- Go 1.26+
- Cobra for CLI commands
- Bubble Tea + Lip Gloss for optional TUI mode
- Viper for config loading
- SQLite for local sessions, traces, memory, and checkpoints
- OpenTelemetry for tracing/export
- Zap or Zerolog for structured logs
- Tree-sitter or ripgrep-based fallback for code search/indexing
- go-git or shell-based git adapter, with a shell fallback
- Docker-based sandbox runner where available

Sidecars:
- TypeScript sidecar for Claude Agent SDK bridge
- Optional Python sidecar for Claude Agent SDK bridge
- JSON-RPC over stdio between Go core and sidecars

External integrations:
- Anthropic Claude API via official Go SDK adapter
- OpenAI-compatible adapter via REST, configurable `base_url`, `api_key`, `model`, `mode: responses|chat_completions|legacy_completions`
- Gemini adapter via REST
- Ollama adapter via local HTTP API
- GitHub Copilot CLI adapter via controlled subprocess execution
- MCP client adapter supporting stdio and Streamable HTTP

Do not over-build the UI first. Build the harness runtime correctly first.

Repository name: `marcus-code`
Binary name: `marcus`
Default local config folder: `.marcus/`
Global config folder:
- Linux/macOS: `~/.marcus/`
- Windows: `%USERPROFILE%\.marcus\`

```

---

## 2. Product Definition

`marcus-code` is a **developer-agent harness**, not just a chatbot.

It owns the runtime loop:

```text
User intent
  → context load
  → planning
  → tool selection
  → permission decision
  → tool execution
  → observation
  → repair / retry / replan
  → verification
  → checkpoint
  → final answer
```

Core design principle:

```text
LLM provider is replaceable.
Harness behavior is stable.
Tools are permissioned.
Every decision is traceable.
```

---

## 3. Required Feature Set

### 3.1 CLI Modes

Implement these commands:

```bash
marcus                         # interactive session
marcus "explain this repo"      # start with initial prompt
marcus -p "summarize main.go"   # print mode, non-interactive
cat error.log | marcus -p "analyze"  # stdin pipe mode
marcus resume                   # resume latest session
marcus resume <session-id>      # resume specific session
marcus init                     # create .marcus config
marcus doctor                   # validate provider/tools/config
marcus providers list           # list configured providers
marcus mcp list                 # list MCP servers/tools
marcus skills list              # list available skills
marcus hooks list               # list hooks
marcus trace <session-id>       # view execution trace
marcus checkpoint list          # list checkpoints
marcus checkpoint restore <id>  # restore checkpoint
```

Interactive slash commands:

```text
/help
/init
/status
/provider <name>
/model <name>
/mcp list
/mcp add <name>
/skills
/hooks
/compact
/clear
/resume
/checkpoint
/diff
/approve
/deny
/sandbox on|off
/trace
/exit
```

### 3.2 Agent Loop

Implement a provider-neutral loop:

```text
while session.active:
  load user input
  load context budget
  ask planner/model for next action
  parse assistant action
  if action is tool_call:
    run permission policy
    execute tool
    append observation
    continue
  if action is final:
    render answer
    save trace
    break
```

Required action schema:

```json
{
  "type": "tool_call | final | plan | ask_user | error",
  "reason": "short reason",
  "tool": "optional tool name",
  "args": {},
  "risk": "low | medium | high",
  "requires_approval": true,
  "summary": "user-facing summary"
}
```

The loop must tolerate providers that do not support native function calling. For those providers, use a strict JSON action protocol in the prompt and validate the response.

### 3.3 Tool System

Implement these built-in tools:

```text
fs.read              Read file safely
fs.write             Write file with diff preview
fs.edit              Patch file using unified diff or structured replace
fs.search            Search text with ripgrep
fs.list              List directory
shell.run            Execute shell command through permission gate
git.status           Show git status
git.diff             Show diff
git.branch           Create/list branches
git.commit           Commit staged changes with generated message
git.remote           Inspect remotes
repo.index           Build/update repo index
repo.map             Summarize repository structure
test.run             Run test command from config
lint.run             Run lint command from config
mcp.call             Call MCP tool
memory.read          Read project/session memory
memory.write         Write project/session memory
trace.emit           Append trace event
checkpoint.create    Save workspace checkpoint
checkpoint.restore   Restore workspace checkpoint
```

Every tool must declare:

```json
{
  "name": "shell.run",
  "description": "Run a shell command after policy approval.",
  "input_schema": {},
  "risk_level": "medium|high",
  "side_effects": true,
  "requires_approval": true,
  "allowed_in_sandbox": true
}
```

### 3.4 Permission Gate

Implement risk-based approval:

```text
Read-only actions: auto-allow by default
File writes: ask unless allowlisted
Shell commands: ask unless allowlisted
Network calls: ask unless allowlisted
Git commit/branch: ask or configurable
Destructive commands: always ask
Secret access: always ask and mask in trace
```

Dangerous command examples that must be blocked or require explicit confirmation:

```text
rm -rf
format
mkfs
del /s
Remove-Item -Recurse
curl | sh
wget | sh
chmod -R 777
sudo
registry edits
credential dumps
private key reads
.env exfiltration
```

Approval choices:

```text
Allow once
Allow for this session
Allow for this project
Deny
Deny and add rule
```

### 3.5 Provider Architecture

Create a provider-neutral interface:

```go
type Provider interface {
    Name() string
    Capabilities() ProviderCapabilities
    Stream(ctx context.Context, req CompletionRequest) (<-chan ProviderEvent, error)
    Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
}
```

Capabilities:

```go
type ProviderCapabilities struct {
    Streaming       bool
    NativeTools     bool
    JSONMode        bool
    Vision          bool
    LongContext     bool
    Local           bool
    ExternalCLI     bool
    SupportsMCP     bool
}
```

Required adapters:

1. `anthropic-go`
   - Direct Anthropic Claude API via Go SDK.
   - Use this for normal Claude model calls.

2. `claude-agent-sdk-bridge`
   - Go core starts a TypeScript or Python sidecar.
   - Sidecar wraps Claude Agent SDK.
   - Communication: JSON-RPC over stdio.
   - Use this when user selects `mode: claude_agent_sdk`.
   - Do not reimplement Claude Agent SDK internals.

3. `openai-compatible`
   - Supports configurable base URL.
   - Modes:
     - `responses`
     - `chat_completions`
     - `legacy_completions`
   - Useful for OpenAI, OpenRouter, LiteLLM, local gateways, company gateways.

4. `gemini`
   - Use Gemini REST API.
   - Support function-calling-compatible tool conversion.

5. `ollama`
   - Use local HTTP API.
   - Support `/api/chat` and `/api/generate`.
   - For models without tool calling, fallback to JSON action protocol.

6. `copilot-cli`
   - Execute installed `copilot` command as an external provider.
   - Treat as delegated agent, not a raw model.
   - Never auto-approve actions on behalf of Copilot CLI.
   - Capture transcript and outputs into Marcus trace.

7. `mock`
   - Deterministic provider for tests.

### 3.6 MCP Client

Implement MCP client with:

```text
stdio transport
Streamable HTTP transport
tool discovery
resource discovery
prompt discovery
capability negotiation
per-server config
per-tool permission policy
trace integration
```

MCP config example:

```yaml
mcp_servers:
  filesystem:
    transport: stdio
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "."]
  company-api:
    transport: streamable_http
    url: "https://mcp.company.local/mcp"
    headers:
      Authorization: "Bearer ${COMPANY_MCP_TOKEN}"
```

### 3.7 Skills

Implement skill loading from:

```text
.marcus/skills/<skill-name>/SKILL.md
~/.marcus/skills/<skill-name>/SKILL.md
```

Skill format:

```markdown
---
name: code-review
description: Review code changes for correctness, security, maintainability, and tests.
allowed_tools:
  - fs.read
  - fs.search
  - git.diff
  - shell.run
---

# Instructions

Use this skill when the user asks for code review...
```

Rules:

```text
Only load skill body when invoked or semantically relevant.
Show available skills through /skills.
Skills can add tool allowlists but cannot bypass global deny rules.
```

### 3.8 Hooks

Implement hook events:

```text
SessionStart
UserPromptSubmit
BeforeModelCall
AfterModelCall
PreToolUse
PermissionRequest
PostToolUse
ToolFailure
FileChanged
CheckpointCreated
PreCompact
PostCompact
SessionEnd
```

Hook handlers:

```text
shell command
HTTP endpoint
LLM prompt hook
```

Hook config:

```yaml
hooks:
  PostToolUse:
    - name: gofmt-after-edit
      matcher:
        tools: ["fs.write", "fs.edit"]
        paths: ["**/*.go"]
      run: "gofmt -w {{changed_files}}"
  PreToolUse:
    - name: block-env-read
      matcher:
        tools: ["fs.read"]
        paths: [".env", "**/*.pem", "**/id_rsa"]
      decision: deny
      message: "Protected secret file."
```

### 3.9 Memory

Implement layered memory:

```text
Global memory       ~/.marcus/MARCUS.md
Project memory      .marcus/MARCUS.md
Session memory      SQLite session table
Auto memory         extracted stable facts after explicit approval
Repo memory         commands, build/test notes, architecture notes
```

Rules:

```text
Do not store secrets.
Do not store private personal data unless explicitly requested.
Show memory writes to user before saving.
Allow /memory view, /memory edit, /memory forget.
```

### 3.10 Checkpointing and Diff

Implement checkpoint system:

```text
Before file edits, create checkpoint automatically.
After task completion, create checkpoint with summary.
Allow restore.
Show diff before writes when interactive.
Keep binary files out of automatic checkpoint unless configured.
```

Checkpoint storage options:

```text
Default: SQLite metadata + patch files under .marcus/checkpoints/
Optional: git worktree/stash strategy
```

### 3.11 Context Manager

Implement context packing:

```text
System prompt
Developer policy
Project memory
Repo map
Relevant files
Recent tool observations
Conversation summary
Current user prompt
```

Context policy:

```text
Prefer repo map before full files.
Prefer exact file excerpts over whole repo dumps.
Use search to locate relevant files.
Compact old turns into summary.
Never include secrets in model context.
```

### 3.12 Tracing

Every session must produce a trace.

Trace event schema:

```json
{
  "session_id": "...",
  "turn_id": "...",
  "event_id": "...",
  "timestamp": "...",
  "type": "model_call|tool_call|permission|observation|checkpoint|error|final",
  "provider": "anthropic-go|openai-compatible|gemini|ollama|copilot-cli|claude-agent-sdk-bridge",
  "model": "...",
  "input_tokens": 0,
  "output_tokens": 0,
  "latency_ms": 0,
  "tool": "...",
  "args_redacted": {},
  "result_summary": "...",
  "risk": "low|medium|high",
  "approved_by": "user|policy|denied",
  "error": null
}
```

Commands:

```bash
marcus trace latest
marcus trace <session-id>
marcus trace export <session-id> --format json
marcus trace export <session-id> --format markdown
```

### 3.13 Security Requirements

Must implement:

```text
Secret redaction in logs/traces/prompts
Path traversal protection
Workspace root enforcement
Symlink safety checks
Command allow/deny policy
Network allow/deny policy
Environment variable filtering
MCP server trust levels
Provider data routing disclosure
Sandbox mode
```

Provider routing must show:

```text
This request will be sent to: Anthropic/OpenAI/Gemini/Ollama/local/custom provider
Files included: list of paths
Tools available: list of tools
```

### 3.14 Sandbox

Implement sandbox modes:

```text
none        normal local execution with permission gate
soft        workspace-root restriction + deny dangerous commands
docker      run commands inside Docker container
readonly    no file writes or shell side effects
```

Config:

```yaml
sandbox:
  mode: soft
  docker_image: golang:1.26
  network: disabled
  mounts:
    - source: "."
      target: "/workspace"
      readonly: false
```

---

## 4. Architecture Diagram

Generate and keep this Mermaid diagram in `docs/architecture.md`.

```mermaid
flowchart TB
    U[User / Terminal] --> CLI[Marcus CLI / TUI]
    CLI --> Session[Session Manager]
    Session --> Context[Context Manager]
    Session --> Orchestrator[Agent Orchestrator]

    Orchestrator --> Planner[Planner / Action Parser]
    Planner --> ProviderRouter[Provider Router]

    ProviderRouter --> Anthropic[Anthropic Go SDK Adapter]
    ProviderRouter --> ClaudeBridge[Claude Agent SDK Bridge\nTS/Python Sidecar]
    ProviderRouter --> OpenAI[OpenAI-Compatible Adapter\nResponses / Chat / Legacy]
    ProviderRouter --> Gemini[Gemini Adapter]
    ProviderRouter --> Ollama[Ollama Local Adapter]
    ProviderRouter --> Copilot[GitHub Copilot CLI Adapter]

    Orchestrator --> ToolRegistry[Tool Registry]
    ToolRegistry --> Permission[Permission Gate]
    Permission --> Builtins[Built-in Tools\nFS / Shell / Git / Test / Lint]
    Permission --> MCP[MCP Client\nstdio / Streamable HTTP]
    MCP --> MCPServers[MCP Servers]

    Orchestrator --> Memory[Memory Manager]
    Orchestrator --> Checkpoint[Checkpoint Manager]
    Orchestrator --> Hooks[Hook Engine]
    Orchestrator --> Trace[Trace Store]

    Trace --> SQLite[(SQLite)]
    Memory --> SQLite
    Checkpoint --> PatchStore[Patch Files / Git Strategy]
```

---

## 5. Sequence Diagram

Generate and keep this in `docs/runtime-loop.md`.

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Orchestrator
    participant Context
    participant Provider
    participant Permission
    participant Tool
    participant Trace

    User->>CLI: "Fix login bug"
    CLI->>Orchestrator: Start turn
    Orchestrator->>Context: Build context pack
    Context-->>Orchestrator: Context pack
    Orchestrator->>Provider: Request next action
    Provider-->>Orchestrator: tool_call fs.search
    Orchestrator->>Permission: Evaluate fs.search
    Permission-->>Orchestrator: allowed
    Orchestrator->>Tool: Execute fs.search
    Tool-->>Orchestrator: observation
    Orchestrator->>Trace: Record tool call
    Orchestrator->>Provider: Continue with observation
    Provider-->>Orchestrator: tool_call fs.edit
    Orchestrator->>Permission: Ask approval
    Permission-->>User: Show diff/risk
    User-->>Permission: approve once
    Orchestrator->>Tool: Apply edit
    Tool-->>Orchestrator: changed files
    Orchestrator->>Tool: run tests
    Tool-->>Orchestrator: test result
    Orchestrator->>Trace: Record verification
    Provider-->>Orchestrator: final answer
    Orchestrator-->>CLI: Render summary
```

---

## 6. Repository Structure

Generate this repository layout:

```text
marcus-code/
├─ cmd/
│  └─ marcus/
│     └─ main.go
├─ internal/
│  ├─ app/
│  ├─ cli/
│  ├─ tui/
│  ├─ orchestrator/
│  ├─ planner/
│  ├─ providers/
│  │  ├─ anthropic/
│  │  ├─ claudeagentbridge/
│  │  ├─ openaicompat/
│  │  ├─ gemini/
│  │  ├─ ollama/
│  │  ├─ copilotcli/
│  │  └─ mock/
│  ├─ tools/
│  │  ├─ filesystem/
│  │  ├─ shell/
│  │  ├─ git/
│  │  ├─ repoindex/
│  │  ├─ test/
│  │  ├─ lint/
│  │  └─ mcp/
│  ├─ permissions/
│  ├─ sandbox/
│  ├─ memory/
│  ├─ contextpack/
│  ├─ hooks/
│  ├─ skills/
│  ├─ checkpoints/
│  ├─ trace/
│  ├─ config/
│  └─ security/
├─ sidecars/
│  ├─ claude-agent-sdk-ts/
│  │  ├─ package.json
│  │  ├─ tsconfig.json
│  │  └─ src/index.ts
│  └─ claude-agent-sdk-python/
│     ├─ pyproject.toml
│     └─ marcus_claude_bridge/__init__.py
├─ docs/
│  ├─ architecture.md
│  ├─ runtime-loop.md
│  ├─ providers.md
│  ├─ permissions.md
│  ├─ mcp.md
│  ├─ skills.md
│  ├─ hooks.md
│  └─ tracing.md
├─ examples/
│  ├─ marcus.yaml
│  ├─ skills/code-review/SKILL.md
│  └─ hooks/marcus.yaml
├─ scripts/
│  ├─ install.ps1
│  ├─ install.sh
│  ├─ dev.ps1
│  └─ dev.sh
├─ tests/
├─ go.mod
├─ go.sum
├─ README.md
└─ LICENSE
```

---

## 7. Config Schema

Create `examples/marcus.yaml`:

```yaml
version: 1
project: marcus-code

provider:
  default: anthropic-go
  fallback: ollama

providers:
  anthropic-go:
    type: anthropic
    model: claude-sonnet-latest
    api_key_env: ANTHROPIC_API_KEY

  claude-agent-sdk-bridge:
    type: claude_agent_sdk_bridge
    runtime: typescript
    command: node
    args: ["sidecars/claude-agent-sdk-ts/dist/index.js"]
    model: claude-sonnet-latest

  openai:
    type: openai_compatible
    base_url: https://api.openai.com/v1
    api_key_env: OPENAI_API_KEY
    model: gpt-5.5
    mode: responses

  openrouter:
    type: openai_compatible
    base_url: https://openrouter.ai/api/v1
    api_key_env: OPENROUTER_API_KEY
    model: openai/gpt-5.4-mini
    mode: chat_completions

  company-gateway:
    type: openai_compatible
    base_url: https://ai-gateway.company.local/v1
    api_key_env: COMPANY_AI_GATEWAY_KEY
    model: qwen3:8b
    mode: chat_completions

  gemini:
    type: gemini
    api_key_env: GEMINI_API_KEY
    model: gemini-2.5-flash

  ollama:
    type: ollama
    base_url: http://localhost:11434
    model: qwen3:8b
    mode: chat

  copilot-cli:
    type: external_cli
    command: copilot
    mode: delegated_agent

permissions:
  default_write_policy: ask
  default_shell_policy: ask
  allow_read_paths:
    - "**/*"
  deny_read_paths:
    - ".env"
    - "**/*.pem"
    - "**/id_rsa"
  deny_commands:
    - "rm -rf"
    - "curl * | sh"
    - "wget * | sh"
    - "chmod -R 777"

sandbox:
  mode: soft
  network: ask

context:
  max_files_per_turn: 12
  max_file_bytes: 60000
  compact_after_turns: 12

tracing:
  enabled: true
  store: sqlite
  export_otlp: false

memory:
  global_enabled: true
  project_enabled: true
  auto_write: ask
```

---

## 8. Implementation Phases

Generate code in these phases. Do not skip tests.

### Phase 1 — CLI foundation

Deliver:

```text
Cobra CLI
config loader
session creation
print mode
interactive prompt loop
SQLite bootstrap
basic trace store
```

Acceptance:

```bash
marcus doctor
marcus -p "hello"
marcus init
```

### Phase 2 — Provider abstraction

Deliver:

```text
Provider interface
mock provider
openai-compatible provider
ollama provider
anthropic-go provider skeleton
provider routing
streaming event model
```

Acceptance:

```bash
marcus providers list
marcus -p "say ok" --provider mock
marcus -p "say ok" --provider ollama
```

### Phase 3 — Built-in tools and permissions

Deliver:

```text
fs.read/fs.search/fs.edit
shell.run
git.status/git.diff
permission gate
risk classifier
redaction
```

Acceptance:

```bash
marcus "search for TODO and summarize"
marcus "run go test and fix failure"
```

### Phase 4 — Agent loop

Deliver:

```text
planner/action protocol
JSON action parser
native tool adapter where provider supports it
fallback JSON protocol
observation loop
repair loop
final response rendering
```

Acceptance:

```bash
marcus "make a small change, show diff, run tests"
```

### Phase 5 — MCP

Deliver:

```text
MCP stdio client
MCP Streamable HTTP client
list tools/resources/prompts
mcp.call tool
permission per MCP tool
```

Acceptance:

```bash
marcus mcp list
marcus "use MCP filesystem to inspect this repo"
```

### Phase 6 — Claude Agent SDK bridge

Deliver:

```text
TypeScript sidecar
JSON-RPC protocol
Go bridge client
session lifecycle
stream events
error mapping
```

Acceptance:

```bash
marcus -p "explain this repo" --provider claude-agent-sdk-bridge
```

### Phase 7 — Skills/hooks/memory/checkpoints

Deliver:

```text
skill loader
hook engine
memory manager
checkpoint create/restore
diff UI
```

Acceptance:

```bash
marcus skills list
marcus hooks list
marcus checkpoint list
```

### Phase 8 — TUI and polish

Deliver:

```text
Bubble Tea TUI
live tool timeline
approval modal
diff viewer
trace viewer
status panel
```

Acceptance:

```bash
marcus --tui
```

---

## 9. README Requirements

Generate `README.md` with:

```text
What Marcus Code is
What it is not
Feature table
Architecture diagram
Install instructions for Windows/macOS/Linux
Quickstart
Provider configuration
MCP configuration
Skills
Hooks
Permissions
Sandboxing
Tracing
Development setup
Security model
Roadmap
```

Include this exact positioning:

```text
Marcus Code is an open agent harness for developer workflows. It is inspired by modern terminal-native coding agents, but it is provider-neutral and implementation-transparent.
```

---

## 10. Quality Bar

The generated repository must:

```text
compile on Go 1.26+
run on Windows/macOS/Linux
avoid hidden global state
have unit tests for parser, permissions, config, redaction, trace store
have integration test stubs for providers
handle missing API keys gracefully
never leak secrets in traces
never run shell commands without permission unless policy allows
store all session events
show clear errors
```

---

## 11. Output Format for the Coding Agent

When implementing, respond with:

```text
1. Files created/modified
2. How to run
3. What works now
4. What remains stubbed
5. Known limitations
6. Next recommended implementation step
```

Do not respond with vague architecture only. Create files.
```

---

## 12. Recommended First Sprint Scope

For a realistic first implementation, build only this MVP first:

```text
marcus init
marcus doctor
marcus -p "..." with mock/openai-compatible/ollama
interactive loop
fs.read/fs.search/fs.edit
shell.run with approval
SQLite trace store
basic repo map
basic permission policy
basic README
```

Defer these until after MVP:

```text
full TUI
Claude Agent SDK sidecar
Gemini native tool conversion
Copilot CLI adapter
full checkpoint restore
HTTP hook handlers
advanced MCP resources/prompts
```

---

## 13. Feature Matrix

| Feature | MVP | Full version |
|---|---:|---:|
| Interactive CLI | Yes | Yes |
| Print mode | Yes | Yes |
| Resume session | Basic | Full |
| File read/search/edit | Yes | Yes |
| Shell execution | Permissioned | Permissioned + sandbox |
| Git diff/status | Yes | Full Git workflow |
| Provider router | Yes | Yes |
| Anthropic Go SDK | Skeleton | Full |
| Claude Agent SDK bridge | No | Yes |
| OpenAI-compatible API | Yes | Full |
| Gemini | Stub | Full |
| Ollama | Yes | Full |
| Copilot CLI adapter | No | Delegated external agent |
| MCP stdio | Basic | Full |
| MCP Streamable HTTP | No | Full |
| Skills | No | Yes |
| Hooks | No | Yes |
| Memory | Basic | Full |
| Checkpoints | Basic | Full restore |
| Trace store | Yes | OpenTelemetry + export |
| TUI | No | Yes |

---

## 14. Naming Rules

Use these names consistently:

```text
Project: Marcus Code
Binary: marcus
Go module: github.com/lazymarcus005/marcus-code
Config folder: .marcus
Global folder: ~/.marcus
Session DB: .marcus/marcus.db
```

Avoid:

```text
Do not call the product Claude Code.
Do not use Claude logo, Anthropic logo, or misleading branding.
Do not imply compatibility with private Claude Code internals.
```

---

## 15. Final Instruction to the Coding Agent

Start by generating the repository skeleton and Phase 1-2 implementation. Then stop and provide exact run commands. Keep all code clean, typed, tested, and cross-platform.

