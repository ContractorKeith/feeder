# Architecture decision records

Decisions that the code alone cannot explain live here, not in code comments.
Code comments are banned and enforced by `go run ./scripts/commentlint` (part of
`scripts/accept.sh`); see [0001](0001-no-code-comments.md).

| ADR | Decision |
|---|---|
| [0001](0001-no-code-comments.md) | No code comments; decisions go in ADRs |
| [0002](0002-package-boundaries.md) | Package ownership boundaries |
| [0003](0003-state-path-safety.md) | Descriptor-pinned state and output paths |
| [0004](0004-locking-and-validation-order.md) | One writer lock, validate before and after locking |
| [0005](0005-schema-integrity.md) | Schema migrations never repair or reset data |
| [0006](0006-untrusted-content-and-secrets.md) | Feed text, model output and secrets are untrusted |
| [0007](0007-digest-windows-and-time.md) | Digest windows, timestamps and timezones |
| [0008](0008-cli-output-contract.md) | CLI output and exit-status handling |
| [0009](0009-test-and-release-harness.md) | Disposable test, smoke and release harness |

Add a new ADR as `NNNN-short-title.md` with Status, Context, Decision and
Consequences. Supersede rather than edit an accepted decision.
