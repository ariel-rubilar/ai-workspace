# Agents

## Intuition

An **agent** is a persona + a goal-driven loop: it perceives (reads files, runs commands), reasons (using an LLM), and acts (calls tools) until the goal is met. Agent *definitions* are the written part: a system prompt that sets the role, the capabilities, the tools it may use, and the guardrails.

The clean mental model of the three layers:

```
Agent   → "what to do and why"      (persona, goal, judgment)
Skill   → "how to do it well"       (workflow, conventions, gotchas)
MCP     → "how to touch the world"  (tools/resources/prompts over a protocol)
```

## Concrete example (this repo)

`agents/pr-summary-writer/AGENTS.md` defines an agent specialized in PR summaries. It:

- Sets the persona and the goal ("write clear, well-structured PR summaries in Spanish").
- **Points to the MCP tools** it uses (the `pr-summary-store` tools) by name, relying on the server's tool metadata for descriptions and schemas instead of duplicating them.
- **Mandates loading the skill** first ("Always load the `pr-summary` skill before generating").
- Adds **guardrails** the skill doesn't repeat: never invent changes not in the diff, don't write in English unless asked, keep the objective to 1–2 sentences.

Why it exists as a separate file: the same skill can be reused by a *different* agent (e.g. a reviewer), and the same agent definition can be ported to another client. Each layer stays reusable.

## Going deeper

- Anthropic's "Building effective agents": https://www.anthropic.com/research/building-effective-agents
- Agent skills + MCP docs (linked from the above).
- Compare: an agent is stateful and goal-driven; a skill is a stateless recipe; an MCP server is infrastructure.

## Related

- [skills.md](skills.md) — the workflow the agent delegates to.
- [mcp.md](mcp.md) — the tools the agent calls.
