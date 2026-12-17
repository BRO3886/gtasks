#!/bin/sh
# Claude Code PreToolUse hook for Bash: blocks git push / gh pr create / gh pr merge
# when code changed without a matching documentation update.
set -eu

PAYLOAD=$(cat)
CMD=$(printf '%s' "$PAYLOAD" | python3 -c '
import json, sys
try:
    data = json.load(sys.stdin)
    print(data.get("tool_input", {}).get("command", ""))
except Exception:
    pass
' 2>/dev/null || true)

[ -z "$CMD" ] && exit 0

case "$CMD" in
  *"git push"*|*"gh pr create"*|*"gh pr merge"*)
    ;;
  *)
    exit 0
    ;;
esac

# Respect explicit opt-out passed in the command itself
case "$CMD" in
  *"SKIP_DOCS_CHECK=1"*|*"[skip-docs]"*|*"[SKIP-DOCS]"*)
    exit 0
    ;;
esac

# Allow pure tag pushes (git push origin vX.Y.Z)
if printf '%s' "$CMD" | grep -qE 'git push[[:space:]]+[^[:space:]]+[[:space:]]+v[0-9]+\.[0-9]+'; then
  exit 0
fi

REPO_ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
if ! sh "${REPO_ROOT}/scripts/check-docs.sh"; then
  exit 2
fi
