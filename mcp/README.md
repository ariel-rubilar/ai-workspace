# mcp/

Configs and documentation for **MCP servers** (Model Context Protocol).

## What goes here

- One subfolder or file per MCP server.
- What the server provides, its config JSON, and registration steps per client (opencode, Claude, etc.).

## Conventions

- Never commit API keys — use `<YOUR_API_KEY>` placeholders.
- Prefer linking to a canonical install doc instead of duplicating it.

## Servers

| Server | What it provides | Code / doc |
| ------ | ---------------- | ---------- |
| `pr-summary-store` | Local markdown store for PR summaries (Go, stdio). No git. | [pr-summary-store/](pr-summary-store/README.md) |
