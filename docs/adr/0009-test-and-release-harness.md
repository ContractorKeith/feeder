# 0009 Disposable test, smoke and release harness

Status: accepted (from M0 and M5 comments, recorded 2026-11-28)

## Decision

- `scripts/accept.sh` is the one gate for workers, reviewers and Linux/macOS CI
  and stays Bash 3.2 compatible, as does `scripts/package-smoke.sh`.
- Smoke runs use `env -i` so ambient `FEEDER_*` settings and credentials cannot
  leak in, and pass `--home` even to informational commands so a regression
  cannot touch real data. Tests that build malformed commands also put a
  disposable `--home` first.
- Release tooling uses only the standard library and runs from the repository
  root. Package validation checks every archive, drains gzip to verify its
  trailer checksum as well as the tar stream, and reads embedded Go build
  settings without executing the foreign-platform binaries. Only the native
  asset is executed.
- `scripts/evaluate` drives the real feeder binary. Fixture mode proves the
  plumbing only, not summary quality. It records fixed inputs and the exact
  prompt from the checkout, isolates all ambient `FEEDER_*` settings, and
  forwards only an explicitly supplied key. Each fixture is checked against
  `app.ExcerptChars` and the model input cap, and a too-long fixture names the
  cap it breaks (#23).
- Scheduler example tests parse the real example files and run their wrapper
  commands in disposable state. They validate files and arguments, never cron
  or launchd installation. The wrapper creates no schedule and passes feeder's
  exit status through.
