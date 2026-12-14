# AGENTS.md — parsing-sessions

## Mission & Scope
- Single responsibility: stream, search, and slice Claude Code and Antigravity session logs and ZIP archives via `parse-session`.
- Core deliverables: `parse-session` Go CLI (`src/`), `SKILL.md`, `examples/`, bilingual docs, and `actflow` diagrams.
- Source of truth: modify `scan`/`dump`/`grep` parsers in `src/` and CLI behavior docs in `SKILL.md`; keep `evals/eval-record.json` current.

## Non-Goals (Out of Scope)
- Do not perform automated skill evolution, eval scoring, or nightly PR merging (use `dreaming-skills`).
- Do not hardcode machine-local session storage directories or add heavyweight analytics dashboards to core Go primitives.
- Move report/weekly-digest and downstream pipeline recipes to `examples/` instead of bloating `SKILL.md`.

## Engineering & Hygiene Red Lines
- Run `go vet ./...` and `go test -race -count=1 ./...` in `src/` before pushing.
- Run `skill-lint check . --profile oss-skill --git-log --strict` (zero Emoji, zero PII, zero `Co-Authored-By`).
- Never push binaries or machine-local paths; keep `SKILL.md` concise and `PATH`-based.
