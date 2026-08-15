# PR Summary Studio — Design Spec

- **Date:** 2026-08-14
- **Status:** Approved
- **Goal:** Generate PR summaries in markdown (saved locally) while learning MCP, skills, and agents.

## Context

At work, branches are created per HU (user story) and PRs are opened against a base branch. Writing the PR summary takes too long. There is no access to GitHub MCP, so the tool must read the local diff and save the summary to a local markdown file. It must be portable across clients (opencode, Kiro, Copilot).

## Scope

### Goals

- MCP server in Go that is **only the markdown store** (no git).
- Skill with a workflow (2 modes: auto and guided) that reads the diff using the client's native git commands.
- Agent specialized in writing PR summaries.
- Generated summary in Spanish; docs/skill in English.
- Storage path configurable via env var (`PR_SUMMARY_DIR`).

### Non-Goals

- The MCP server does NOT read diffs or interact with git.
- No PR creation (only generates the markdown to copy/paste).
- No GitHub MCP connection.

## Architecture

```
Client (opencode/Kiro/Claude)
  └── Agent "pr-summary-writer"
        ├── uses Skill "pr-summary"
        │     ├── (1) asks user for the objective
        │     ├── (2) git diff/log/branch (client native tools)
        │     └── (3) classifies changes: main vs collateral
        └── calls MCP server (Go) — markdown store only
              ├── save_pr_summary(path, content)
              ├── update_pr_summary(path, section, new_content, mode)
              ├── read_pr_summary(path)
              └── list_pr_summaries()
```

## Components

### 1. MCP server in Go — `mcp/pr-summary-store/`

- `go.mod` with `github.com/mark3labs/mcp-go`.
- `main.go`: stdio server, reads `PR_SUMMARY_DIR` from env.
- 4 tools:
  - `save_pr_summary(path, content)` — create/overwrite.
  - `update_pr_summary(path, section, new_content, mode)` — `mode: replace | append`, updates by `##` heading.
  - `read_pr_summary(path)` — returns content.
  - `list_pr_summaries()` — lists store files.
- Security: paths always resolved against `PR_SUMMARY_DIR`, no `..` (anti path-traversal).
- `main_test.go`: tests for section update and path safety.
- `README.md`: build, run, per-client config JSON.

### 2. Skill — `skills/pr-summary/SKILL.md`

- Workflow: ask objective → git diff → classify → generate → save → review → update.
- Modes:
  - **Auto:** full draft, then user review.
  - **Guided:** one-by-one questions per section.
- Git commands: `git diff <base>...<head> --stat`, `git diff <base>...<head>`, `git log <base>..<head> --oneline`, `git branch --show-current`.
- Spanish template:
  ```markdown
  # PR Summary
  ## Objetivo del PR
  ## Cambios principales
  ## Cambios colaterales
  ```
- Default file name: `<head-branch>.md`.

### 3. Agent — `agents/pr-summary-writer/AGENTS.md`

- Persona specialized in PR summaries.
- References the skill and the 4 MCP tools.
- Classification criteria: main changes (fulfill the objective) vs collateral (base components, refactors, library setup, bug fixes).

### 4. Script — `scripts/setup-pr-summary.sh`

- Builds the Go binary.
- Creates `~/pr-summaries` by default.
- Prints registration JSON for opencode (and notes for Kiro/Claude).
- Idempotent and safe.

### 5. Docs and registration

- Register the server in local opencode config.
- Update root `README.md` and `mcp/README.md`.

### 6. Study notes — `notes/`

- `notes/mcp.md`, `notes/skills.md`, `notes/agents.md` (intuition + concrete example from this project + links).

## Implementation Checklist

- [ ] **1. MCP server Go**
  - [ ] `go.mod` + `mark3labs/mcp-go` dependency
  - [ ] `main.go` with stdio server and `PR_SUMMARY_DIR` env
  - [ ] Tool `save_pr_summary`
  - [ ] Tool `update_pr_summary` (replace/append by `##`)
  - [ ] Tool `read_pr_summary`
  - [ ] Tool `list_pr_summaries`
  - [ ] Path safety anti-traversal
  - [ ] `main_test.go` (section update + path safety)
  - [ ] `go build` + `go test` pass
  - [ ] Manual server test (run + try 1 tool)
- [ ] **2. Skill**
  - [ ] `skills/pr-summary/SKILL.md`
  - [ ] Auto and guided workflow
  - [ ] Spanish template + `<head-branch>.md` naming convention
- [ ] **3. Agent**
  - [ ] `agents/pr-summary-writer/AGENTS.md`
- [ ] **4. Script**
  - [ ] `scripts/setup-pr-summary.sh` (build + default dir + registration JSON)
- [ ] **5. Docs and registration**
  - [ ] `mcp/pr-summary-store/README.md`
  - [ ] Register in local opencode config
  - [ ] Update root `README.md` + `mcp/README.md`
- [ ] **6. Notes**
  - [ ] `notes/mcp.md`, `notes/skills.md`, `notes/agents.md`
- [ ] **7. End-to-end verification**
  - [ ] Test repo: create branch, changes, generate and update summary with full flow

## Verification

- `go build` and `go test` in `mcp/pr-summary-store/`.
- End-to-end flow in a real test repo.
- Summary generated in Spanish, saved to `PR_SUMMARY_DIR`, updatable by section.
