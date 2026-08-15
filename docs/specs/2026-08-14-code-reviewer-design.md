# Code Reviewer — Design Spec

- **Date:** 2026-08-14
- **Status:** Approved
- **Goal:** A portable agent that reviews code changes for bugs, best practices, performance, and regression risk against legacy untested code, delivering a severity-ranked report in chat and as a saved markdown file.

## Context

The user works on a very legacy, poorly structured codebase with **no tests**. Every new change risks breaking old spaghetti code that other parts of the system silently depend on. The agent must therefore review more than the diff in isolation: it must trace how a change interacts with existing callers and history.

The agent is portable (no opencode frontmatter) so it works in any AI client. It is read-only with respect to the repo: it never edits code and never runs builds/linters/tests. The only write it performs is saving the review report to a directory outside the repo.

## Scope

### Goals

- Agent + skill only. No MCP server.
- Review source is user-selected each time: branch diff, unstaged changes, staged changes, commit range, or a specific path.
- Two-phase review:
  - **Phase 1 — Diff review:** bugs, best practices, performance.
  - **Phase 2 — Regression pass:** trace callers/usages of every changed function/API/behavior and cross-check git history for the touched files, hunting for breaks to untested legacy code.
- Severity-ranked report (Critical/High/Medium/Low) with `file:line`, why it matters, and a suggested fix.
- Report delivered in chat and saved to a markdown file outside the repo (default `~/code-reviews/`).
- Fully portable: plain AGENTS.md + SKILL.md, no tool-specific frontmatter.
- Read-only: no edits to the repo, no build/lint/test commands.

### Non-Goals

- No MCP server, no report storage server.
- No PR creation or GitHub integration.
- No automated linter/test runner integration.
- No subagent-based researcher/reviewer split (not portable across clients).

## Architecture

```
Client (any AI tool that reads AGENTS.md + SKILL.md)
  └── Agent "code-reviewer"  (agents/code-reviewer/AGENTS.md)
        └── uses Skill "code-review"  (skills/code-review/SKILL.md)
              ├── (1) asks for review source (branch diff / unstaged / staged / range / path)
              ├── (2) Phase 1: diff review (bugs, best practices, performance)
              ├── (3) Phase 2: regression pass (caller tracing + git history)
              ├── (4) severity-ranked report (chat)
              └── (5) saves report markdown to ~/code-reviews/ (write outside repo)
```

Setup is a script that symlinks the agent and skill into `~/.agents/`.

## Components

### 1. Agent — `agents/code-reviewer/AGENTS.md`

- Portable persona, no opencode frontmatter (per user choice: "fully portable").
- States when to use it, capabilities, behavior, and guardrails.
- Read-only rule: never edit repo files; the only write is the report file.
- References the `code-review` skill and follows its workflow.

### 2. Skill — `skills/code-review/SKILL.md`

Workflow:

1. **Confirm the source.** Ask the user to pick: branch diff (which base branch), unstaged changes, staged changes, a commit range, or a specific path. Never guess.
2. **Phase 1 — Diff review.** Read the diff with native git commands. Check:
   - **Bugs:** logic errors, edge cases, null/undefined handling, off-by-one, wrong comparisons, resource leaks, race conditions, behavior changes.
   - **Best practices:** naming, structure, DRY, error handling, readability, code organization.
   - **Performance:** N+1 queries, unnecessary work in hot paths, avoidable allocations.
3. **Phase 2 — Regression pass.** For every changed function/API/behavior:
   - Trace callers and usages across the repo (bounded: ~2 hops of caller tracing).
   - Cross-check `git log -p`/blame for the touched files to understand prior intent.
   - Ask specifically: *does untested legacy code depend on the old behavior?*
   - List anything the change could break silently (no tests to catch it).
4. **Report.** Severity-ranked findings:
   - **Critical:** will break existing behavior or cause data loss.
   - **High:** likely bug or clear best-practice violation.
   - **Medium:** potential issue or improvement.
   - **Low:** nit, style, suggestion.
   - Each finding: `file:line`, what's wrong, why it matters, suggested fix.
   - Include a "Regression risks" section summarizing Phase 2.
   - Include a short verdict (approve / needs changes).
5. **Save.** Write the report to `CODE_REVIEW_DIR` (default `~/code-reviews/`), named by date + source, e.g. `2026-08-14-branch-vs-main.md`. Show the path to the user.

### 3. Script — `scripts/setup-code-reviewer.sh`

- Symlinks `agents/code-reviewer/` into `~/.agents/agents/` and `skills/code-review/` into `~/.agents/skills/`.
- Idempotent and safe (no clobbering existing files without a backup/notice).
- Flags: `--force` (replace existing symlinks), `--print-paths` (show target locations).

### 4. Docs and registration

- Update root `README.md`, `agents/README.md`, `skills/README.md`.

### 5. Study note — `notes/code-review.md`

- Intuition: why reviewing a diff is not enough in untested legacy code; the regression-pass idea; links to related notes (`notes/agents.md`, `notes/skills.md`).

## Report template

```markdown
# Code Review — <date>

- **Source:** <branch diff vs main / unstaged / staged / range / path>
- **Verdict:** <approve / needs changes>

## Critical
## High
## Medium
## Low
## Regression risks
## Notes
```

## Guardrails

- **Read-only with respect to the repo.** Do not edit, create, or delete any code or repo file. The only write is the report, and only under `CODE_REVIEW_DIR` (default `~/code-reviews/`).
- Do not run build, install, lint, or test commands unless the user explicitly asks.
- Do not guess the review source; ask each time.
- Do not invent findings that are not supported by the diff or the code.
- Keep the report in English unless the user asks otherwise.
- Do not mention tasks/tools by name unless relevant.

## Implementation Checklist

- [ ] **1. Spec** — `docs/specs/2026-08-14-code-reviewer-design.md`
- [ ] **2. Agent** — `agents/code-reviewer/AGENTS.md` (portable, no frontmatter)
- [ ] **3. Skill** — `skills/code-review/SKILL.md` (two-phase workflow, report template)
- [ ] **4. Script** — `scripts/setup-code-reviewer.sh` (idempotent symlink)
- [ ] **5. Notes** — `notes/code-review.md`
- [ ] **6. Docs** — update root `README.md`, `agents/README.md`, `skills/README.md`
- [ ] **7. Verification** — `bash -n scripts/setup-code-reviewer.sh`, run setup script on a temp target dir, sanity-check markdown

## Verification

- `bash -n` passes on the setup script.
- Setup script creates symlinks under `~/.agents/` (or a `--target` override) idempotently.
- End-to-end: in a throwaway repo, run the agent flow against unstaged changes and a branch diff; confirm the report renders and saves.
