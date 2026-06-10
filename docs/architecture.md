# Architecture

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
