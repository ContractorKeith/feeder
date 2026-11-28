# 0007 Digest windows, timestamps and timezones

Status: accepted (from M3 comments and grill decisions, recorded 2026-11-28)

## Decision

- A digest window is a half-open interval of instants derived from local
  calendar dates, so DST days are handled by calendar arithmetic.
- Window membership uses first-seen time, not publisher date. An item first
  stored today cannot enter yesterday's window even if its publisher says so.
- A successful fetch, even an empty one, establishes the excluded baseline.
- `SelectDigest` filters before grouping and limiting, so filtered-out entries
  never reach a model call.
- Timestamps are parsed before comparison: RFC3339Nano strings do not sort
  chronologically as text.
- `MachineTimezone` never saves a fixed-offset abbreviation such as `EST`.
- `init` saves the effective timezone (flag, then `FEEDER_TIMEZONE`, then the
  machine zone) and no other overrides. Re-running init with an override leaves
  the saved timezone unchanged.

## Consequences

Scheduler examples (`docs/examples/`) pass an explicit timezone, which also
validates fetch configuration. See docs/scheduling.md.
