# 0003 Descriptor-pinned state and output paths

Status: accepted (from issue #9 and M1–M4 comments, recorded 2026-11-28)

## Context

State files and digest output live in user-chosen directories. A path check
followed by a separate open can be raced, and SQLite creates sidecar files the
app does not open itself.

## Decision

- `state.Open` pins the home directory by descriptor. Existing targets are
  checked before any permission change or creation of other state files. Home
  itself cannot be a symlink; symlinks in its parent path are resolved as part
  of selecting home.
- `state.OpenFile` never follows the final name and inspects the opened inode
  rather than trusting an earlier path check. `O_NONBLOCK` stops a FIFO from
  hanging the open. No truncation or chmod happens until those checks pass.
- The check also covers SQLite-owned sidecars (`-wal`, `-shm`, `-journal`)
  before the driver opens the database. These private paths must not alias
  files outside the selected home. An empty database file still counts: SQLite
  would otherwise initialise a file outside home.
- `config.Save` atomically replaces only the settings file, keeping mode 0600,
  through an unpredictable, exclusive, descriptor-relative temp file that an
  attacker-prepared symlink or hardlink cannot redirect.
- `output` resolves names only relative to the pinned directory descriptors.
  `Validate` checks a destination without creating files; `Write` selects and
  checks its own pinned directory before any output operation, and publishes
  with a link so it never replaces a destination created after validation.
- Release tooling refuses any existing output directory, including a source or
  state directory or a symlink.

## Consequences

`state_test.go` swaps a file after initial validation so a path check alone
cannot pass: the real open must inspect its own descriptor.
The output race tests call `selectDestination`, change the filesystem, then
`publish`, so production code carries no test hook (#20).
