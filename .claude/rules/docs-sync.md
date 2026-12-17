# Documentation Sync Rule

Every code change that affects CLI commands, flags, defaults, auth/config behavior, install methods, requirements, or architecture MUST update all relevant documentation surfaces in the same PR before committing or pushing.

## Documentation Surfaces

Check every surface that applies to your change:

- `README.md` — install, prerequisites, configuration, usage, command reference
- `CLAUDE.md` — architecture, command tree, build/release process, conventions
- `internal/skills/assets/gtasks-cli/SKILL.md` — agent skill instructions, install, commands
- `internal/skills/assets/gtasks-cli/references/QUICK-REFERENCE.md` — quick command & flag reference
- `internal/skills/assets/gtasks-cli/references/ADVANCED.md` — scripting & automation patterns
- `docs/content/docs/installation/index.md` — installation docs
- `docs/content/docs/login/index.md` — authentication docs
- `docs/content/docs/configuration/index.md` — config file & env vars
- `docs/content/docs/task commands/index.md` — task commands docs
- `docs/content/docs/tasklist commands/index.md` — tasklist commands docs
- `docs/content/docs/ai-agent-skills/index.md` — AI agent skills docs
- `docs/themes/gtasks-docs/layouts/index.html` — landing page copy, FAQ, install tabs
- `docs/static/llms.txt` — LLM-readable docs

## Enforcement & Opt-Out

This repo enforces doc updates via `scripts/check-docs.sh` in:
- `.githooks/pre-push` (enabled with `make setup-hooks`)
- `.github/workflows/docs-check.yml` (PR merge check)
- `.claude/settings.json` (`PreToolUse` guard on push / PR commands)

If a code change is strictly internal (e.g., pure refactor, test-only change, or Go patch bump with zero documented impact), explain why in the commit/PR and include `[skip-docs]` in the commit message or PR body (or add the `skip-docs-check` PR label).
