#!/usr/bin/env bash
#
# setup-code-reviewer.sh
#
# Symlinks the code-reviewer agent and the code-review skill into ~/.agents/
# so any client (opencode, Kiro, Claude Code, etc.) that reads those
# directories can pick them up.
#
# Idempotent: safe to run multiple times. Existing targets are only replaced
# with --force, otherwise the script reports them and leaves them alone.
#
# Usage:
#   ./scripts/setup-code-reviewer.sh [--target ~/.agents] [--force]
#
# Flags:
#   --target DIR     Install into DIR instead of ~/.agents
#   --force          Replace existing non-symlink targets with new symlinks
#   --print-paths    Only print the source and target paths, then exit

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${CODE_REVIEWER_TARGET:-$HOME/.agents}"
FORCE=0
ONLY_PATHS=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --target)      TARGET="$2"; shift 2 ;;
    --force)       FORCE=1; shift ;;
    --print-paths) ONLY_PATHS=1; shift ;;
    -h|--help)
      sed -n '2,14p' "$0"
      exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 1 ;;
  esac
done

# Source layouts (source dir -> target dir under $TARGET).
AGENT_SRC="$REPO_ROOT/agents/code-reviewer"
AGENT_DST="$TARGET/agents/code-reviewer"
SKILL_SRC="$REPO_ROOT/skills/code-review"
SKILL_DST="$TARGET/skills/code-review"

if [[ "$ONLY_PATHS" -eq 1 ]]; then
  echo "$AGENT_SRC -> $AGENT_DST"
  echo "$SKILL_SRC -> $SKILL_DST"
  exit 0
fi

for src in "$AGENT_SRC" "$SKILL_SRC"; do
  if [[ ! -e "$src" ]]; then
    echo "error: source missing: $src" >&2
    exit 1
  fi
done

link() {
  local src="$1" dst="$2"
  if [[ -e "$dst" || -L "$dst" ]]; then
    if [[ -L "$dst" && "$(readlink "$dst")" == "$src" ]]; then
      echo "ok (already linked): $dst"
      return
    fi
    if [[ "$FORCE" -eq 1 ]]; then
      rm -rf "$dst"
      echo "replaced: $dst"
    else
      echo "skip (target exists, use --force to replace): $dst" >&2
      return
    fi
  fi
  mkdir -p "$(dirname "$dst")"
  ln -s "$src" "$dst"
  echo "linked: $src -> $dst"
}

link "$AGENT_SRC" "$AGENT_DST"
link "$SKILL_SRC" "$SKILL_DST"

echo
echo "Done. Agent and skill are now discoverable under $TARGET."
echo "Example opencode usage: the 'code-reviewer' agent and the 'code-review' skill"
echo "are loaded by clients that read ~/.agents/ (opencode, Amp, Goose, etc.)."
echo "For clients that read other dirs, symlink these into the client's own path."
