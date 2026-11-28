# 0006 Feed text, model output and secrets are untrusted

Status: accepted (from issues #8, #12, PR #17 and M2–M4 comments, recorded 2026-11-28)

## Decision

Feeds:

- Fetch clones injected HTTP clients so bounds can be enforced without changing
  shared transports. Requests carry no credentials or cookies, including
  headers an injected client would add.
- gofeed stops at the feed's closing element, so the whole bounded body is
  checked as well: a valid prefix cannot hide malformed trailing data or a
  second document. Strict XML tokenisation rejects mismatched nesting instead
  of inserting synthetic closing tags; charset decoding and UTF-8 BOMs still
  work.
- Subscription identity normalises URLs without stripping meaningful queries.

Markdown rendering:

- All Markdown syntax in feed text is escaped, including raw HTML and autolinks.
- Link destinations entity-escape delimiters and ampersands so rendering decodes
  back to the original URL, including query strings that contain entities.
- Stored links are HTTP(S); rendering anything else fails closed.

Models and secrets:

- `summarizer.Prepare` reads credentials before any digest state changes.
  Errors never echo secret values, and `config.Set` never includes untrusted
  input in its errors.
- Redirects are rejected so credentials never leave the configured origin.
- The OpenAI provider never inherits Ollama's default endpoint.
- OpenAI-compatible local servers such as MLX may run without a key (PR #17).
- `PromptVersion` is part of the summary cache key. It is a hash of the system
  prompt and the user-message quoting, so editing either invalidates cached
  summaries with no manual bump (#21).
