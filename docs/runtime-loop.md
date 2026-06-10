# Runtime Loop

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
