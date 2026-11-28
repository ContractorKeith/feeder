# 0005 Schema migrations never repair or reset data

Status: accepted (from M0–M4 comments, recorded 2026-11-28)

## Decision

- `storage.Open` migrates inside a transaction and refuses a database whose
  version is newer than the binary's or whose schema is corrupt.
- Integrity checks cover both the `schema_migrations` ledger and the DDL the
  app owns. A damaged schema is reported, never repaired.
- Corruption recovery is an explicit user action. SQLite source data (first-seen
  times, history) cannot be rebuilt from feeds, so it is never disposable.
- `storage.OpenRead` checks the committed schema without taking the writer lock
  or migrating. Read-only commands never migrate.
- `Register` keeps feed identity and history and merges tags on repeated
  adds and imports.

## Consequences

Migration tests rebuild the exact prior schema, with its subscriptions and
items, before migrating forward. A schema 1 database predates subscriptions, so
`OpenRead` reports `ErrNoSubscriptions` (which matches `os.ErrNotExist`) and
read commands treat it like an absent database (#19).
