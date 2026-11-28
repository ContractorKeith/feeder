# 0002 Package boundaries

Status: accepted (from M0–M5 package comments, recorded 2026-11-28)

## Decision

| Package | Owns | Never does |
|---|---|---|
| `cli` | Argument parsing, stdout/stderr, JSON envelopes, exit status | SQL, orchestration |
| `app` | Orchestration of state operations; `Dependencies` injects clocks, HTTP transport, stdin and environment | CLI output, SQL |
| `storage` | SQLite schema, migrations and all SQL; `Items` exposes stored records to digest selection without leaking SQL | Taking the writer lock: callers hold it |
| `config` | Non-secret settings and their validation | Holding secrets |
| `state` | Linux/macOS policy for app-owned state paths | |
| `output` | Validating destinations and atomically publishing complete files | |
| `summarizer` | The bounded, non-streaming subset of Ollama/OpenAI-compatible providers | Streaming, tools |

`app.Collection` owns subscription operations and their state and lock
lifecycle. `cli.Execute` builds a fresh Cobra command for every invocation,
including tests, so no flag state leaks between runs.

## Consequences

Tests drive `app` through injected dependencies and `cli` through `Execute`
without touching real state, clocks or networks.
