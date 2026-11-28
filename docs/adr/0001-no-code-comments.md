# 0001 No code comments

Status: accepted, 2026-11-28

## Context

An audit of every comment in the repository (106 comment lines) found they fell
into four kinds: tautologies that repeated the code, stale notes about earlier
milestones, excuses that let a workaround stand without a ticket, and a smaller
set of real decisions. Agents copy the style they find, so excuse comments
spread the workarounds they excused, and decisions buried next to one function
were invisible from everywhere else.

## Decision

- Code carries no comments. Go `//go:` and `//line` directives are not comments.
- A non-obvious decision goes in an ADR under `docs/adr/`.
- A workaround gets a GitHub issue instead of a comment.
- `scripts/commentlint` enforces this over `cmd/`, `internal/`, `scripts/`,
  `docs/examples/` and `.github/` for Go, shell, YAML, crontab and plist files.
- It is a ratchet: `scripts/commentlint/baseline.txt` lists per-file
  allowances for comments not yet removed. A file over its allowance fails; a
  file under it also fails until `go run ./scripts/commentlint -update` lowers
  the baseline. `-update` never raises an allowance.
- The `/delete-comment` skill (`.agents/skills/delete-comment/`) repeats the
  audit: classify, delete, file issues, write ADRs, ratchet.

## Consequences

Names, types and tests carry intent. Reviewers reject new comments mechanically.
Godoc output is empty for exported identifiers; this is an internal CLI, not a
library, so nothing consumes it.
