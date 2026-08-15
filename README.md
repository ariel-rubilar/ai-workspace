# ai-workspace

Central hub for my AI study and experiments. This repo is the single source of truth for the AI-related tooling I collect, build, and learn from: **MCP servers, agent skills, agent definitions, and study notes**.

## Purpose

- **Learn**: study notes on AI concepts, with practical examples.
- **Collect**: MCP configs, skills, and agent personas, versioned in one place.
- **Install on demand**: `scripts/` will hold helpers to link or install these configs into `~/.config`, `~/.agents`, etc.

## Structure

| Path        | What lives here                                                        |
| ----------- | ---------------------------------------------------------------------- |
| `mcp/`      | MCP server configs and how to register them (opencode, Claude, etc.).  |
| `skills/`   | Agent skills (own or downloaded), with install instructions.           |
| `agents/`   | Agent definitions, personas, and AGENTS.md templates.                  |
| `notes/`    | Study notes on AI concepts, one note per topic.                        |
| `scripts/`  | Helpers to install/link configs into the system.                       |
| `docs/`     | Longer guides and deep dives.                                          |
| `AGENTS.md` | Instructions for AI agents working in this repo.                       |

## How to use

1. **Edit**: add or change configs/notes in the relevant folder.
2. **Commit**: keep every change versioned here.
3. **Apply** (when scripts exist): run `scripts/setup.sh` to link or install configs into your system.

## Status

Scaffolded — empty placeholders ready for content.

Working projects so far:

- **PR Summary Studio** — a learning project that combines an MCP server (Go), a skill, and an agent to write PR summaries locally. Spec: `docs/specs/2026-08-14-pr-summary-studio-design.md`.
- **Code Reviewer** — a portable agent + skill that reviews changes for bugs, best practices, performance, and regression risk against untested legacy code, saving severity-ranked reports outside the repo. Spec: `docs/specs/2026-08-14-code-reviewer-design.md`.

## Language

All documentation is written in English.
