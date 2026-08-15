# scripts/

Helpers to install or link repo configs into your system.

## Planned

- `setup.sh` — idempotent installer/linker for MCP configs, skills, and agent definitions (into `~/.config`, `~/.agents`, etc.).

## Scripts

- `setup-pr-summary.sh` — builds the `pr-summary-store` binary, creates the default summary dir, and prints the MCP registration JSON. Idempotent. Run `./scripts/setup-pr-summary.sh --help`.

## Conventions

- Make scripts **idempotent** (safe to run multiple times).
- Never write secrets into installed files; keep values in `.env` or system secrets.
