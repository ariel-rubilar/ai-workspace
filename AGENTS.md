# AGENTS.md

Instructions for AI agents working in this repository.

## Context

This is a personal **AI study workspace**. It is the central hub where I keep MCP server configs, agent skills, agent definitions, and study notes about AI concepts. The repo is currently in an early scaffolded state: folders exist with READMEs but little content.

## Language

- All documentation is written in **English**.
- Keep new content (notes, READMEs, comments) in English unless I ask otherwise.

## Conventions

- **One topic per file**: study notes go in `notes/`, one markdown file per concept (e.g., `notes/rag.md`).
- **Link, don't duplicate**: when a config or skill is documented elsewhere, reference it instead of copying content.
- **Prefer didactic explanations**: this repo is for learning. When adding notes, include a short intuition, a concrete example, and pointers for going deeper.
- **No secrets**: never commit API keys, tokens, or personal data. Use placeholders like `<YOUR_API_KEY>` and keep real values in `.env` or system secrets.

## Area-specific guidance

| Area | What to do here |
| ---- | --------------- |
| `mcp/` | Document MCP servers: what they provide, config JSON, registration steps per client (opencode/Claude). |
| `skills/` | Version skills (own or downloaded). Note source, install command, and usage. |
| `agents/` | Define agents/personas and AGENTS.md templates. Keep reusable, generic definitions. |
| `notes/` | Study notes on AI concepts. Add links between related concepts. |
| `scripts/` | Shell/Python helpers to install or symlink configs into the system. Make them idempotent and safe. |
| `docs/` | Longer-form guides. One folder or file per topic. |

## Before changing something

- Match the existing style of the folder's README (short, table-driven).
- If a change affects how configs are applied to the system, mention how it should be installed/linked.
- Prefer small, focused changes; this is a scaffolded repo, don't over-engineer.
