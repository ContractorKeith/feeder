# Changelog

## Unreleased

- Summary prompt version is now derived from the prompt text; cached summaries from 0.1.0 are regenerated once.

## 0.1.0 — 2026-11-03

- RSS/Atom subscriptions, tags, OPML import/export and retained history in SQLite.
- Daily/weekly source-linked Markdown and JSON briefs, first-seen calendar windows, baseline handling and exact URL deduplication.
- Opt-in cached Ollama or OpenAI-compatible summaries, including keyless MLX servers; bounded requests and labeled excerpt fallbacks.
- Bounded writer locking, cancellation, protected atomic output and external cron/launchd examples.
- Linux/macOS amd64/arm64 packages, checksums and Homebrew formula generation.
- Deterministic CI plus real MLX fixed-input evaluation and public-feed/model smoke. Feed content only; no full-article scraping or model-accuracy guarantee.
