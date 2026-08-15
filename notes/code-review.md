# Code review agents

## Intuition

A **code review agent** reads a change and evaluates it against criteria a human reviewer would apply: is it correct, is it clean, is it fast — and *does it break anything already there*.

The last one is the one that gets skipped. Most review prompts look only at the diff: "is this new code good?" But in a legacy codebase with **no tests**, the real question is the opposite direction: *does the rest of the system silently depend on the old behavior being changed?* A change can be correct in isolation and still break three callers that nobody noticed.

## The two-phase idea

The `code-review` skill splits the review so the second question is never skipped:

- **Phase 1 — Diff review:** read the diff, check bugs, best practices, performance. This is the "obvious" review.
- **Phase 2 — Regression pass:** for every changed function/API/behavior, trace callers and usages, cross-check git history, and ask *does untested code depend on the old behavior?* Depth-bounded (~2 hops) so it doesn't spiral.

The output is a severity-ranked report (Critical/High/Medium/Low), each finding with `file:line`, why it matters, and a suggested fix — plus a dedicated **Regression risks** section. The agent is read-only with respect to the repo and saves the report outside it (`~/code-reviews/` by default).

## Concrete example (this repo)

- `agents/code-reviewer/AGENTS.md` — the persona: when to use it, guardrails (never edit code, never run builds/linters/tests).
- `skills/code-review/SKILL.md` — the workflow: confirm source → Phase 1 → Phase 2 → report → save.
- `scripts/setup-code-reviewer.sh` — idempotent symlink into `~/.agents/`.

## Design trade-offs learned

- **Agent + skill, no MCP server:** the review needs no external tools beyond git — storage is just a file. Adding an MCP server here would be complexity without benefit.
- **Fully portable vs subagent split:** a researcher/reviewer subagent split (Approach C) gives clean context isolation, but subagents aren't supported everywhere (Aider, Jules, Antigravity; Kiro Web/Mobile) and each client spawns them differently (`task` in opencode, Agent tool in Claude Code, `/spawn` in Kiro). Two explicit phases in one agent (Approach B) works in every client with zero config.
- **Ask the source each time:** auto-detecting review scope (unstaged vs branch diff) is tempting, but guessing wrong wastes a whole review. One question up front is cheap.

## Going deeper

- Read-only static review vs running the real toolchain: linters/tests catch different bugs, but need client permission and can have side effects. This skill stays read-only by design; running tooling on request is a possible future mode.

## Related

- [agents.md](agents.md) — how an agent loads a skill.
- [skills.md](skills.md) — how a skill encodes workflow knowledge.
