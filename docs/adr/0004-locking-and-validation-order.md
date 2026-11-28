# 0004 One writer lock, validate before and after locking

Status: accepted (from M1–M3 comments, recorded 2026-11-28)

## Decision

- `storage.Lock` creates private state and holds an OS advisory lock until
  release. It is the single cross-process writer lock and is not reentrant.
- Invocation is validated before the lock can create a home or any state file
  (`withStore`, `config.Write`, digest feed IDs). After the lock is held,
  anything that could have changed is checked again: `config.Write` reloads
  settings under the lock so concurrent updates cannot overwrite each other,
  and digest feed IDs are rechecked before a writable store is opened or
  migrated.
- `GenerateDigest` takes one command lock and calls fetch directly instead of
  going through `Collection.Fetch`, which would try to take the lock again.
- `CommitFetch` holds no transaction during network fetches; a feed's items
  and its HTTP validators (ETag, Last-Modified) commit together afterwards.
  Each active feed commits independently, so one feed's HTTP failure does not
  block the others.

## Consequences

`reliability_test.go` runs real concurrent writer processes, each with a
deadline, bounded pipe cleanup and no ambient settings, synchronising on HTTP
arrival after lock acquisition.
