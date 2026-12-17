#!/bin/sh
# Guard: fail if non-test code changed without any documentation update.
# Usage: sh scripts/check-docs.sh [BASE_REF [HEAD_REF]]
# Opt-out (for genuinely internal changes):
#   - Set SKIP_DOCS_CHECK=1
#   - Include [skip-docs] in a commit message or PR title/body
set -eu

if [ "${SKIP_DOCS_CHECK:-0}" = "1" ]; then
  echo "docs-check: skipped (SKIP_DOCS_CHECK=1)"
  exit 0
fi

DEFAULT_BASE="origin/master"
BASE_REF="${1:-}"
HEAD_REF="${2:-HEAD}"

if [ -z "$BASE_REF" ]; then
  if git rev-parse --verify "$DEFAULT_BASE" >/dev/null 2>&1; then
    BASE_REF="$DEFAULT_BASE"
  elif git rev-parse --verify HEAD~1 >/dev/null 2>&1; then
    BASE_REF="HEAD~1"
  else
    exit 0
  fi
fi

# Check PR title/body opt-out (used by CI and agent hooks)
case "${PR_TITLE:-} ${PR_BODY:-}" in
  *"[skip-docs]"*|*"[SKIP-DOCS]"*)
    echo "docs-check: skipped via [skip-docs] in PR metadata"
    exit 0
    ;;
esac

# Check commit messages in range for explicit opt-out
if git log --format='%B' "${BASE_REF}..${HEAD_REF}" 2>/dev/null | grep -qiE '\[skip-docs\]|^docs:[[:space:]]*none$'; then
  echo "docs-check: skipped via [skip-docs] / 'Docs: none' commit trailer"
  exit 0
fi

CHANGED_FILES=$(git diff --name-only "${BASE_REF}...${HEAD_REF}" 2>/dev/null || git diff --name-only "${BASE_REF}" "${HEAD_REF}")
if [ -z "$CHANGED_FILES" ]; then
  exit 0
fi

CODE_FILES=""
DOC_FILES=""

while IFS= read -r file; do
  [ -z "$file" ] && continue

  # Documentation surfaces
  case "$file" in
    README.md|CLAUDE.md|AGENTS.md|internal/skills/assets/*|docs/*)
      DOC_FILES="${DOC_FILES}${file}
"
      continue
      ;;
  esac

  # Ignore Go test files
  case "$file" in
    *_test.go)
      continue
      ;;
  esac

  # User-facing / runtime code surfaces
  case "$file" in
    main.go|cmd/*.go|cmd/*/*.go|api/*.go|api/*/*.go|internal/*.go|internal/*/*.go|internal/*/*/*.go|Makefile|install.sh)
      CODE_FILES="${CODE_FILES}${file}
"
      ;;
  esac
done <<EOF
$CHANGED_FILES
EOF

if [ -z "$CODE_FILES" ]; then
  exit 0
fi

if [ -n "$DOC_FILES" ]; then
  exit 0
fi

cat >&2 <<EOF
ERROR: Code changes detected without any documentation updates (${BASE_REF}...${HEAD_REF}).

Changed code files:
$(printf '%s' "$CODE_FILES" | sed 's/^/  - /')

Update the relevant documentation surfaces in this branch/PR:
  - README.md
  - CLAUDE.md
  - internal/skills/assets/gtasks-cli/SKILL.md and references/{QUICK-REFERENCE,ADVANCED}.md
  - docs/content/docs/{installation,login,configuration,ai-agent-skills,"task commands","tasklist commands"}/index.md
  - docs/themes/gtasks-docs/layouts/index.html
  - docs/static/llms.txt

If this change is purely internal and requires no doc update:
  - Add [skip-docs] to your commit message or PR body (or the skip-docs-check PR label), or
  - Run with SKIP_DOCS_CHECK=1 git push locally.
EOF
exit 1
