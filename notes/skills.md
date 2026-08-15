# Skills

## Intuition

A **skill** is a packaged set of instructions (usually one or more markdown files) that teaches an agent **how to do a task well**. It's the difference between "do this" and *this is exactly how to do this, step by step, with the right defaults and gotchas*.

Skills are reusable: the same `SKILL.md` can be loaded by different agents and different clients, because it only contains instructions + conventions — no code.

## Concrete example (this repo)

`skills/pr-summary/SKILL.md` encodes the workflow for writing PR summaries. It captures things the agent would otherwise get wrong:

- **Git gotcha:** use `git diff <base>...<head>` (three dots = "since diverge") instead of `..`.
- **Defaults:** file name `<head-branch>.md`, Spanish output, exact markdown template.
- **Domain knowledge:** how to classify *main changes* vs *collateral changes* (base components, refactors, library setup, bug fixes).
- **Tool protocol:** the exact order to call the MCP tools (`save_pr_summary`, then `update_pr_summary` per section with `replace`/`append`).
- **Modes:** a *guided* mode (one question per section) and an *auto* mode (full draft).

The skill depends on the MCP server for storage and on the client's native bash for git — so it works on any client that has both.

## Going deeper

- Skill format: Agent Skills — https://github.com/modelcontextprotocol/skills
- Anthropic's Agent Skills docs: https://docs.anthropic.com/en/docs/agents-and-tools/agent-skills
- See `~/.agents/skills/brainstorming/SKILL.md` for a more elaborate skill example (it even has scripts and a visual companion).

## Related

- [mcp.md](mcp.md) — skills coordinate the MCP tools.
- [agents.md](agents.md) — an agent loads the skill and decides when to apply it.
