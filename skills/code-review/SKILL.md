---
name: code-review
description: Reviews code changes (branch diff, unstaged, staged, commit range, or a path) for bugs, best practices, performance, and regression risk against existing untested code. Produces a severity-ranked report in chat and saves a copy to a local markdown file. Use when the user asks to review code, a diff, or whether a change breaks existing behavior, or mentions "code review".
compatibility: Requires git and read access to the repository. No build/lint/test tooling required.
metadata:
  version: "1.1"
---

# code-review

Review code changes for bugs, best practices, performance, and **regression risk** — especially in legacy codebases with no tests. Deliver a severity-ranked report in chat and save a copy as a local markdown file outside the repo.

## When to use

- The user wants a review of their changes before committing, pushing, or opening a PR.
- The user asks whether a change could break existing behavior.
- The user asks for a bug / best-practices / performance review of a diff.

## Prerequisites

- The working directory must be a git repo (except when reviewing a standalone file path).
- Report directory: `$CODE_REVIEW_DIR` or `~/code-reviews/` by default. Create it if it does not exist.
- Reports are grouped in a subdirectory named after the repository (see Defaults).

## Defaults

- **Report directory:** `$CODE_REVIEW_DIR` if set, else `~/code-reviews/`, plus a per-repo subdirectory (below).
- **Repo grouping:** reports are saved to `<report-root>/<repo>/`. `<repo>` is the basename of `git rev-parse --show-toplevel`; for a standalone file review (no git repo), use the basename of the current working directory.
- **Report file name:** `<date>-<source>.md`, e.g. `2026-08-14-unstaged.md`, `2026-08-14-branch-vs-main.md`. Confirm or let the user override.
- **Language:** the report is written in **English** unless the user asks otherwise. Keep this file (the skill) in English.
- **Verdict scale:** `approve` / `needs changes`.

## Workflow

### 1. Confirm the review source

Ask the user to pick one source. **Never guess.**

| Source | Meaning | Commands to gather it |
| ------ | ------- | --------------------- |
| Branch diff | Current branch vs a base branch | `git branch --show-current`, `git fetch origin` (if remote), then `git diff origin/<base>...<head> --stat` and `git diff origin/<base>...<head>` |
| Unstaged changes | Working tree vs index | `git diff --stat` and `git diff` |
| Staged changes | Index vs last commit | `git diff --cached --stat` and `git diff --cached` |
| Commit range | A commit or range | `git log <from>..<to> --oneline`, `git diff <from>..<to>` (or `git show <commit>`) |
| Specific path | One or more files | Read the files directly, plus their `git log --oneline -- <path>` history |

Prefer `...` (three dots) over `..` for branch diffs — it means "changes on head since it diverged from base". If the working tree is dirty or the branch is behind its remote, do not pull: just note it and ask the user whether to update.

If the diff is very large, use `--stat` first, then read the full diff for the most relevant files rather than everything at once.

### 2. Phase 1 — Diff review

Review the diff itself for:

- **Bugs:** logic errors, wrong comparisons, off-by-one, edge cases (empty input, null/undefined), unhandled error paths, resource leaks (unclosed handles/connections), concurrency issues, silent behavior changes.
- **Best practices:** naming, structure, DRY, error handling patterns, dead code, readability, consistency with surrounding code.
- **Performance:** N+1 queries, work repeated in loops/hot paths, avoidable allocations, blocking calls where async is expected.

Read the surrounding context of any suspicious hunk (the full function, not just the changed lines) before judging.

### 3. Phase 2 — Regression pass (never skip)

For every changed function, API signature, constant, config value, or behavior:

1. **Trace callers/usages:** search the codebase for every place that uses the changed symbol or relies on the changed behavior. Depth-bounded to ~2 hops (direct callers, then their callers) to stay sane.
2. **Check history:** for the touched files, run `git log -p -- <file>` or `git log --oneline -- <file>` to understand why the old behavior existed.
3. **Ask the legacy question:** *does any untested code depend on the old behavior?* Look for silent failure modes — a change that compiles but alters results the old code assumed.
4. **Flag as "Regression risk"** anything where existing callers could break without a test catching it.

Be honest about certainty: mark risks as *possible* vs *confirmed*. Never overclaim on untested code.

### 4. Write the report

Severity scale:

- **Critical:** will break existing behavior, cause data loss, or is a security issue.
- **High:** likely bug or clear best-practice violation.
- **Medium:** potential issue or meaningful improvement.
- **Low:** nit, style, suggestion.

Each finding: `file:line`, what's wrong, why it matters, suggested fix. Group by severity, then include a "Regression risks" section (Phase 2 results) and a short verdict.

Template:

```markdown
# Code Review — <date>

- **Source:** <branch diff vs <base> / unstaged / staged / <range> / <path>>
- **Verdict:** <approve / needs changes>

## Critical
## High
## Medium
## Low
## Regression risks
## Notes
```

Write for the developer who will fix the issues: actionable, specific, no vague praise or filler. Include a one-line summary at the top if it helps ("Solid change; two issues to fix before merge").

### 5. Save the report

- Determine the repo name: `basename "$(git rev-parse --show-toplevel)"`; if not in a git repo (standalone file review), use the basename of the current working directory.
- Ensure the report directory exists: `<report-root>/<repo>/`, where `<report-root>` is `$CODE_REVIEW_DIR` or `~/code-reviews/`.
- Write the markdown to `<report-root>/<repo>/<date>-<source>.md`.
- Confirm the file path to the user.

## Quality bar

- Every finding has `file:line` (or equivalent location) and a concrete reason.
- Critical/High findings are about the *change*, not the surrounding legacy mess — unless the change makes the mess worse.
- The regression pass is explicit and visible in the report; if no risks were found, say so.
- No invented findings: everything traces to the diff or code you read.
- The report answers: is it safe to merge, and what must change first?

## Troubleshooting

- **Empty diff output:** confirm the source is right (base branch name, staged vs unstaged). Run `git status` to check what's actually changed.
- **Branch diff is huge:** review with `--stat` first, then focus the deep read on high-risk files (touched logic, shared modules, config).
- **Can't find a caller:** search for usages with the client's search tool (e.g. text search, glob) in addition to git — dynamic calls may not appear in git alone.
- **Report write fails:** the `<repo>` subdirectory may not exist; create `<report-root>/<repo>/`, then retry.
