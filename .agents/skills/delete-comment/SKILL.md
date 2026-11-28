---
name: delete-comment
description: Audit and remove code comments in feeder. Classifies every comment as tautology, stale, excuse or decision record; deletes tautologies and stale notes, files a GitHub issue per excuse, moves decisions into docs/adr, and ratchets the commentlint baseline down. Use for "/delete-comment", "clean up comments", when commentlint fails on new comments, or when the baseline still allows comments.
---

# delete-comment

Code comments are banned in feeder (docs/adr/0001-no-code-comments.md).
`scripts/commentlint` enforces it as a ratchet over `cmd/`, `internal/`,
`scripts/`, `docs/examples/` and `.github/`.

## 1. Inventory

```bash
git switch -c refactor/delete-comments-$(date +%Y%m%d)
go run ./scripts/commentlint -list > /tmp/comments.txt
```

Optional scope argument: a path prefix; filter the list with `grep '^<prefix>'`.

## 2. Classify every comment

Read about 10 lines of code around each one, and `git log -S` when you can't
tell whether a comment is stale. Pick exactly one category:

| Category | Test | Action |
|---|---|---|
| Tautology | Restates the name, signature or next line, or a doc/ADR already says it | Delete |
| Stale | Names an old milestone, removed code or behaviour the code no longer has | Delete |
| Excuse | Justifies a workaround: test seams in production code, hand-rolled duplicates of a library, manual "remember to bump" steps, side-channel errors, magic numbers coupled to constants elsewhere | Delete and file an issue |
| Decision record | Explains a non-obvious why: a constraint, ordering, security property or trade-off a reader can't infer | Move into an ADR, then delete |

If a comment is stale and also an excuse, treat it as an excuse. If a decision
also excuses a hack, write the decision into the ADR and file the issue as well.

Write the full table (file:line, category, one-line reason, destination) into
the PR body.

## 3. Act

- **Issue per excuse**: write the body to a temp file, then
  `gh issue create -R ContractorKeith/feeder -l enhancement -t "<type>: <fix>" -F body.md`.
  Quote the removed comment, describe the workaround and give a concrete fix
  plus the tests that must keep passing.
- **ADRs**: add to the matching file in `docs/adr/` (index in
  `docs/adr/README.md`) or create `NNNN-short-title.md` with Status, Context,
  Decision, Consequences. Group by theme; don't make one ADR per comment. Link
  the excuse issues where the ADR mentions the workaround.
- **Delete** the comments. Whole-line comments: delete the line. Trailing
  comments: cut from the comment marker. Then `gofmt -w cmd internal scripts`
  and look for doubled blank lines left behind.

## 4. Ratchet and verify

```bash
go run ./scripts/commentlint -update
bash scripts/accept.sh
```

`-update` only lowers allowances. A comment you deliberately leave for a later
pass stays in `scripts/commentlint/baseline.txt` at its current count; say why
in the PR. Never raise a baseline to make the gate pass: remove the comment.

## 5. Report

PR with the classification table, the ADRs touched, the issues filed, and the
lines removed (`git diff --shortstat`). Commit as `refactor: remove code
comments (<scope>)`.
