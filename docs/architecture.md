# Danaco Console: Architecture overview

The diagram shows the main parts of the product and the direction of requests. It omits hosts, addresses and implementation details.

```mermaid
flowchart LR
    U([User])
    C0["Desktop shell<br/><small>Tauri 2</small>"]
    C1["Interface<br/><small>TypeScript</small>"]
    C2["Core<br/><small>Go with a local store</small>"]
    C3["Desktop tools<br/><small>MCP server</small>"]
    U --> C0
    C0 --> C1
    C0 --> C2
    C0 --> C3
```

| Part | Role |
|---|---|
| Desktop shell | Tauri 2 |
| Interface | TypeScript |
| Core | Go with a local store |
| Desktop tools | MCP server |
