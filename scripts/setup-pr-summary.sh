#!/usr/bin/env bash
#
# setup-pr-summary.sh
#
# Builds the pr-summary-store MCP server (Go), creates the default summary
# directory, and prints the registration config to paste into your client.
#
# Idempotent: safe to run multiple times.
#
# Usage:
#   ./scripts/setup-pr-summary.sh [--store-dir ~/pr-summaries]
#
# Flags:
#   --store-dir DIR   Where PR summaries are stored (default: ~/pr-summaries)
#   --bin-dir DIR     Where to place the compiled binary (default: ~/.local/bin)
#   --json            Print only the opencode registration JSON (for scripting)

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVER_DIR="$REPO_ROOT/mcp/pr-summary-store"

STORE_DIR="${PR_SUMMARY_DIR:-$HOME/pr-summaries}"
BIN_DIR="$HOME/.local/bin"
ONLY_JSON=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --store-dir) STORE_DIR="$2"; shift 2 ;;
    --bin-dir)   BIN_DIR="$2"; shift 2 ;;
    --json)      ONLY_JSON=1; shift ;;
    -h|--help)
      sed -n '2,14p' "$0"
      exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 1 ;;
  esac
done

# 1. Build the binary.
if ! command -v go >/dev/null 2>&1; then
  echo "error: go is required to build the server" >&2
  exit 1
fi
mkdir -p "$BIN_DIR"
BIN="$BIN_DIR/pr-summary-store"
(cd "$SERVER_DIR" && go build -o "$BIN" .)
echo "built: $BIN"

# 2. Create the store directory (no secrets involved).
mkdir -p "$STORE_DIR"
echo "store:  $STORE_DIR"

# 3. Print registration JSON for opencode.
CONFIG=$(cat <<JSON
{
  "mcp": {
    "pr-summary-store": {
      "type": "stdio",
      "command": "$BIN",
      "env": {
        "PR_SUMMARY_DIR": "$STORE_DIR"
      }
    }
  }
}
JSON
)

if [[ "$ONLY_JSON" -eq 1 ]]; then
  echo "$CONFIG"
  exit 0
fi

echo
echo "== Register in opencode =="
echo "Add this block to your opencode config (e.g. ~/.config/opencode/opencode.json):"
echo
echo "$CONFIG"
echo
echo "== Kiro / Claude Code =="
echo "They follow the same stdio convention; register the command and env var:"
echo "  command: $BIN"
echo "  env: PR_SUMMARY_DIR=$STORE_DIR"
