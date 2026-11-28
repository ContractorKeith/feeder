# 0008 CLI output and exit-status handling

Status: accepted (from issue #10 and M1 comments, recorded 2026-11-28)

## Decision

- Parse and argument errors are marked as usage errors; errors from command
  bodies stay runtime errors, so exit codes follow docs/features/digest/SPEC.md.
- Output failure outranks degraded status.
- Cobra's help callback cannot return errors, so the root command wraps the
  help writer and keeps its write error. Both `--help` and `help` then report a
  fatal output failure.
- When Cobra stops at a bad token before reaching `--json`, JSON intent is still
  recovered so the error is reported as a JSON envelope (#10). A `--json` that is
  the value of a known flag, or a positional after `--`, is not intent. Intent comes
  from one pflag parse over every flag in the command tree, with unknown flags
  tolerated, so value-taking flags and `--` follow pflag's own rules (#22).
- A partial fetch or digest failure prints its results, marks the run degraded
  through `commandIO.degrade`, and returns no error. `Execute` maps a degraded
  run with no error to exit 3, so an output failure still exits 1 (#18).
