# skills/

Versioned **agent skills** (own or downloaded).

## What goes here

- One subfolder per skill (e.g., `skills/my-skill/SKILL.md`).
- Note the source (URL), the install command, and how to use the skill.

## Conventions

- Keep downloaded skills intact; document where they came from.
- For your own skills, follow the `SKILL.md` format expected by your agent setup.

## Skills

| Skill | What it does |
| ----- | ------------ |
| `pr-summary` | Workflow to write/update PR summaries in Spanish using git diff + the `pr-summary-store` MCP server. |
| `code-review` | Workflow to review code changes: confirm source, diff review (bugs/best-practices/perf), regression pass against existing untested code, severity-ranked report, save to `~/code-reviews/<repo>/`. |
| `responsive-component` | Builds React components that adapt to their own available space (container queries / ResizeObserver) with a default `isCompact="auto"` behavior and explicit overrides. |
