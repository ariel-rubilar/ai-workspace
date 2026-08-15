# pr-summary-store

Local **markdown store** for PR summaries, implemented as an MCP server in Go. It only handles file storage — it does **not** touch git. The diff analysis lives in the `pr-summary` skill.

## Tools

| Tool | Description |
| ---- | ----------- |
| `save_pr_summary(path, content)` | Create or overwrite a summary file (relative `.md` path). |
| `update_pr_summary(path, section, new_content, mode)` | Update a `##` section. `mode`: `replace` (default) or `append`. Missing sections are appended at the end. |
| `read_pr_summary(path)` | Read a saved summary. |
| `list_pr_summaries()` | List summary files in the store. |
| `resolve_pr_summary_path(path)` | Resolve a relative path to its absolute full path on disk (the file need not exist). |

## Config

| Env | Default | Meaning |
| --- | ------- | ------- |
| `PR_SUMMARY_DIR` | `~/pr-summaries` | Root directory where summaries are stored. |

Paths are always resolved against the store root: absolute paths, `..` traversal, and non-`.md` files are rejected.

## Build and run

```sh
go build -o pr-summary-store .
PR_SUMMARY_DIR=/path/to/store ./pr-summary-store
```

Transport is stdio; the binary reads JSON-RPC messages from stdin and answers on stdout.

## Register

### opencode

Add to `~/.config/opencode/opencode.json`:

```json
{
  "mcp": {
    "pr-summary-store": {
      "type": "stdio",
      "command": "/path/to/pr-summary-store",
      "env": { "PR_SUMMARY_DIR": "/path/to/store" }
    }
  }
}
```

### Claude Code

Add to `.mcp.json` (same stdio convention):

```json
{
  "mcpServers": {
    "pr-summary-store": {
      "type": "stdio",
      "command": "/path/to/pr-summary-store",
      "env": { "PR_SUMMARY_DIR": "/path/to/store" }
    }
  }
}
```

### Kiro / other clients

Use the same `command` + `env` pair with that client's MCP registration format. See `../../scripts/setup-pr-summary.sh` to build the binary and print the config.

## Test

```sh
go test ./...
```
