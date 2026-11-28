# feeder

A local Go CLI that collects RSS/Atom feeds into SQLite and generates personal source-linked digests. V1 is complete when every v1 row in docs/features/digest/SPEC.md passes on Linux/macOS and release evidence is recorded.

## Status
M0–M5 and the MLX compatibility follow-up are merged. v0.1.0 release gates passed: parent full-diff review, acceptance, Linux/macOS CI, four-platform packaging, native package smokes and real MLX summary evaluation/manual review. See docs/release.md and docs/evaluation/2026-11-03-mlx.md for evidence.

## Commands
- `bash scripts/accept.sh` — canonical worker/reviewer/CI gate.
- `go build ./cmd/feeder`, `go test -race ./...`, `go vet ./...` — local development checks.

## Pointers
- docs/PLAN.md — milestone dependency ledger.
- docs/features/digest/SPEC.md — authoritative product and CLI contract.
- docs/adr/ — architecture decision records (decisions that used to live in comments).
- CONTEXT.md — glossary; docs/features/digest/grill.md — approved interview decisions.
- Central worklog: ../worklog/projects/feeder.md.

## Conventions & Gotchas
- Pure Go, no CGO. Only storage owns SQL; app owns orchestration; CLI owns argument parsing and output.
- Tests use disposable state through --home or t.TempDir, injected clocks and fixture HTTP servers. Never touch real subscriptions or install schedules.
- Database schema is version 3; JSON envelope remains schema_version 1. Validate schema/ledger integrity; never reset inconsistent data.
- First-seen time is immutable; baseline starts at the first successful fetch, even after failed subscription fetches.
- Always fetch before digest. Validate invocation before network or state changes.
- Secrets never appear in flags, logs, or JSON. Model output and feed HTML are untrusted text.
- No code comments: decisions go in docs/adr, workarounds get an issue. `go run ./scripts/commentlint` (in accept.sh) ratchets against scripts/commentlint/baseline.txt; `/delete-comment` skill repeats the audit.
- Commit as ContractorKeith only, conventional type prefix, no AI attribution.

## Tracking
One milestone = one issue = one branch = one draft PR = one T3 worktree thread. M0 lands alone. Workers are gpt-6.1-sol, medium; no nested delegation. Astra orchestrates and reviews full branch diffs, verifies bounded deterministic reliability regressions in disposable state/local fixture servers, and reruns the shared acceptance gate with Linux/macOS CI. Open-ended attack/exploit exploration and new attack threads are not part of this process. Workers do not merge, tag, publish, or write the central worklog. Report PR URL, head SHA, checks/review state.

## Out of Scope
TUI, full-article scraping, semantic story merging, authenticated feeds, cloud sync, publishing, scheduler daemon, Windows, native Anthropic adapter.
