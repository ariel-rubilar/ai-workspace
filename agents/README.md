# agents/

Definitions of **agents and personas** for AI tools.

## What goes here

- Agent/persona definitions (system prompts, roles).
- Reusable AGENTS.md templates.
- Notes on which agent configs map to which tools.

## Conventions

- Keep definitions generic and reusable — avoid repo-specific or personal details.
- One file per agent or persona.

## Agents

| Agent | What it does |
| ----- | ------------ |
| `pr-summary-writer` | Writes, saves, and updates PR summaries using the `pr-summary` skill and the `pr-summary-store` MCP server. |
| `code-reviewer` | Reviews code changes (branch diff, unstaged/staged, commit range, path) for bugs, best practices, performance, and regression risk in untested legacy code. Uses the `code-review` skill. Read-only; saves reports outside the repo. |
