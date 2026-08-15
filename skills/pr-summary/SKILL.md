---
name: pr-summary
description: Writes, saves, and updates PR summaries in Spanish as local markdown files, analyzing the branch diff with native git commands and storing results via the pr-summary-store MCP server. Use when the user wants to create or update a PR summary, or mentions "PR summary", "resumen del PR", or "pr-summary".
compatibility: Requires git and the pr-summary-store MCP server registered in the client.
metadata:
  version: "1.1"
---

# pr-summary

Write, save, and update **PR summaries** in Spanish as local markdown files, using the `pr-summary-store` MCP server for storage and native git commands for the diff.

## When to use

- The user wants to create a PR summary for their current branch.
- The user wants to update a previously saved PR summary (objective, main changes, or collateral changes).

## Prerequisites

- The `pr-summary-store` MCP server must be registered in the client. It provides the storage tools (`save_pr_summary`, `update_pr_summary`, `read_pr_summary`, `list_pr_summaries`, `resolve_pr_summary_path`); their names, descriptions, and input schemas come from the MCP tool metadata, not from this skill.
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
  <why this PR exists: concrete problem + solution, for whom>

  ## Cambios principales
  <changes that directly fulfill the objective>

  ## Cambios colaterales
  <supporting changes: base components, refactors, library setup, bug fixes>

  ## Contexto
  <optional: linked issues (Closes #N / Related to #N), scope limits, non-goals>

  ## Notas para revisión
  <optional: breaking changes, special attention points, known limitations>
  ```

## Workflow

### 1. Gather the objective

Ask the user (or take it from the prompt) what the PR aims to achieve. If not provided, ask a single, focused question. Do not start without an objective.

### 2. Read the diff with native git commands

**Update refs before diffing.** A stale local branch makes the diff wrong and the summary unreliable. First run:

- `git fetch origin` — refresh remote refs. If the base branch lives only on the remote, also `git fetch origin <base>`.
- `git branch --show-current` — confirm head branch.

Then run (base branch = user's base branch, head = current branch; prefer `origin/<base>` after fetching so the diff reflects the latest remote state):

- `git diff origin/<base>...<head> --stat` — per-file change summary.
- `git diff origin/<base>...<head>` — full diff (skip for very large diffs).
- `git log origin/<base>..<head> --oneline` — commit messages for context.

`...` (three dots) means "changes on head since it diverged from base" — prefer it over `..`.

If the working tree is dirty or the local branch is behind its remote, do not pull or merge silently: ask the user whether they want to update the working tree (`git pull --ff-only`) before summarizing.

If the repo has a `.github/pull_request_template.md` or `CONTRIBUTING.md`, read them first: follow the repo's own structure where it applies.

### 3. Classify the changes

Split the changed files/commits into two buckets:

- **Cambios principales:** the ones that directly implement the objective.
- **Cambios colaterales:** everything else, e.g.:
  - creation of base/shared components needed later,
  - refactors done before/around the main work,
  - library/tooling setup,
  - fixing pre-existing bugs found along the way,
  - formatting, renames, docs.

**Weight the two buckets so the PR's real work is visible at a glance.** This is the standard reviewer expectation: principales are the story of the PR — each bullet names the behavior and why it matters; colaterales are the supporting cast — one short bullet per item, no rationale, and `N/A` if there are none. If a change could arguably be collateral but it is the actual reason for the PR, it is principal.

> Example: a PR to add a login screen.
>
> - **Principales:** add the login form + `/auth` endpoint; wire the session cookie.
> - **Colaterales:** extract a shared `Button` component; add a form-validation helper; fix a pre-existing redirect bug.

### 4. Generate the summary (two modes)

Ask the user which mode, or pick automatically if unspecified:

- **Auto mode:** draft the complete markdown (the core sections, plus `## Contexto` and `## Notas para revisión` where relevant), save it, then show it to the user for review and edits.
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

- The objective must be one or two sentences: what problem the PR solves and for whom. Lead with the **why** before the **what**.
- Main changes must map back to the objective; if a change doesn't serve it, classify it as collateral.
- Each bullet under `Cambios principales` should trace to the `Objetivo`; one that doesn't belongs in `Cambios colaterales`.
- Collateral changes are a bullet list, visibly lighter than the main ones: one short bullet each, no rationale. Empty is acceptable: "N/A".
- Never let collateral steal the PR's story: if a "supporting" change is the real reason for the PR, it is a main change.
- Never invent changes that are not in the diff.
- Cover the **net change** only: do not narrate attempts that were later undone.
- Write for a reviewer, not for git history: summarize behavior and decisions, not file lists.
- The summary should answer the reviewer's five questions:
  1. What problem does this solve?
  2. What meaningfully changes?
  3. How was it validated (if testing is relevant)?
  4. What deserves special attention (breaking changes, scope limits)?
  5. Is any context (issues, non-goals) needed to understand the PR?
- Keep the summary in the user's language (Spanish by default).

## Troubleshooting

- **Tool `save_pr_summary` fails with path error:** the MCP server is not running, or the path is not relative/`.md`. Use a relative `.md` path.
- **`update_pr_summary` says section appended:** the heading text didn't match; re-read the file and use the exact heading.
- **No diff output:** confirm the base branch name and that you're in the right repo. If the refs are stale, run `git fetch origin` first and diff against `origin/<base>`.
