---
name: pr-summary
description: Use when the user wants to write, save, or update a PR summary for their current branch. Triggers on "PR summary", "resumen del PR", or "pr-summary".
---

# pr-summary

Write, save, and update **PR summaries** in Spanish as local markdown files, using the `pr-summary-store` MCP server for storage and native git commands for the diff.

## When to use

- The user wants to create a PR summary for their current branch.
- The user wants to update a previously saved PR summary (objective, main changes, or collateral changes).

## Prerequisites

- The `pr-summary-store` MCP server must be registered in the client. It exposes 4 tools:
  - `save_pr_summary(path, content)` — create/overwrite a summary file.
  - `update_pr_summary(path, section, new_content, mode)` — `mode` is `replace` or `append`.
  - `read_pr_summary(path)` — read a saved summary.
  - `list_pr_summaries()` — list files in the store.
- The working directory must be a git repo.
- Storage directory comes from the `PR_SUMMARY_DIR` env of the MCP server.

## Defaults

- **File name:** `<head-branch>.md` (e.g. `feature-hu-123.md`). Confirm with the user or let them override.
- **Base branch:** ask the user (e.g. `main`, `develop`). When unsure, ask rather than guess.
- **Language:** the generated summary is written in **Spanish**. Keep this file (the skill) in English.
- **Template** (Spanish headings, stable `##` markers used by `update_pr_summary`):

  ```markdown
  # PR Summary

  ## Objetivo del PR
  <why this PR exists>

  ## Cambios principales
  <changes that directly fulfill the objective>

  ## Cambios colaterales
  <supporting changes: base components, refactors, library setup, bug fixes>
  ```

## Workflow

### 1. Gather the objective

Ask the user (or take it from the prompt) what the PR aims to achieve. If not provided, ask a single, focused question. Do not start without an objective.

### 2. Read the diff with native git commands

Run these in the repo (base branch = user's base branch, head = current branch):

- `git branch --show-current` — confirm head branch.
- `git diff <base>...<head> --stat` — per-file change summary.
- `git diff <base>...<head>` — full diff (skip for very large diffs).
- `git log <base>..<head> --oneline` — commit messages for context.

`...` (three dots) means "changes on head since it diverged from base" — prefer it over `..`.

### 3. Classify the changes

Split the changed files/commits into two buckets:

- **Cambios principales:** the ones that directly implement the objective.
- **Cambios colaterales:** everything else, e.g.:
  - creation of base/shared components needed later,
  - refactors done before/around the main work,
  - library/tooling setup,
  - fixing pre-existing bugs found along the way,
  - formatting, renames, docs.

### 4. Generate the summary (two modes)

Ask the user which mode, or pick automatically if unspecified:

- **Auto mode:** draft the complete markdown (all 3 sections), save it, then show it to the user for review and edits.
- **Guided mode:** go section by section. Present the evidence (diff/file list) and ask one question per section (objective wording, which changes are main vs collateral), then save.

### 5. Save via the MCP store

Call `save_pr_summary` with `path` (default `<head-branch>.md`) and the full content. Confirm the file was saved and show the stored file path to the user.

### 6. Update on demand

When the user asks to change the summary:

- `read_pr_summary` first to get current content.
- Then `update_pr_summary` per section:
  - `section`: heading text without `##`, e.g. `Objetivo del PR`.
  - `mode: replace` to overwrite a section; `mode: append` to add to its end.

## Quality bar

- The objective must be one or two sentences: what problem the PR solves and for whom.
- Main changes must map back to the objective; if a change doesn't serve it, classify it as collateral.
- Collateral changes are a bullet list. Empty is acceptable: "N/A".
- Never invent changes that are not in the diff.
- Keep the summary in the user's language (Spanish by default).

## Troubleshooting

- **Tool `save_pr_summary` fails with path error:** the MCP server is not running, or the path is not relative/`.md`. Use a relative `.md` path.
- **`update_pr_summary` says section appended:** the heading text didn't match; re-read the file and use the exact heading.
- **No diff output:** confirm the base branch name and that you're in the right repo.
