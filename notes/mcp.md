# MCP (Model Context Protocol)

## Intuition

MCP is a standard **protocol for connecting AI models to tools and data**. Think of it like **USB-C for AI**: instead of every agent client wiring its own adapters to every tool, each tool exposes a standard interface (an MCP *server*) and every client (opencode, Claude Code, Kiro) speaks the same protocol to use it.

A server exposes three kinds of capabilities:

- **Tools** — functions the model can *call* (e.g. "save a file", "query a DB"). Inputs and outputs are JSON.
- **Resources** — data the model can *read* (like `file://` URIs).
- **Prompts** — reusable prompt templates.

The server runs as a separate process and talks to the client over **stdio** (JSON-RPC messages on stdin/stdout) or HTTP.

## Concrete example (this repo)

`mcp/pr-summary-store/` is an MCP server written in Go using the `mark3labs/mcp-go` SDK. It exposes the storage tools:

```
save_pr_summary(path, content)                     → write a markdown file
update_pr_summary(path, section, new_content, mode) → edit one ## section
read_pr_summary(path)                              → read a file
list_pr_summaries()                                → list files
resolve_pr_summary_path(path)                      → absolute path of a file
```

Key learning points from building it:

1. **The client doesn't know how files are stored.** It just sees tool names, descriptions, and JSON schemas (the `tools/list` response). All storage logic lives in the server.
2. **Config lives on the client side.** Each client registers the server with a `command` + `env` (e.g. `PR_SUMMARY_DIR`), so the same binary is portable across opencode, Claude Code, and Kiro.
3. **A server is "dumb" about context.** It has no idea which repo or branch you're in — the caller passes everything explicitly. That's why the *diff* logic lives in the skill, not here.
4. **stdio discipline:** stdout is the protocol channel — any logging must go to **stderr** or you corrupt the stream.

## Going deeper

- Protocol spec: https://modelcontextprotocol.io/specification
- Go SDK: https://github.com/mark3labs/mcp-go (see `examples/`)
- TypeScript SDK: https://github.com/modelcontextprotocol/typescript-sdk
- Official reference servers (filesystem, git, fetch): https://github.com/modelcontextprotocol/servers

## Related

- [skills.md](skills.md) — the skill decides *when* to call these tools.
- [agents.md](agents.md) — the agent decides *which* tools to call for a goal.
