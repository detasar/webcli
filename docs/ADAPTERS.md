# Adding a Website Adapter

Adapters turn one public website into a `webcli` site. The core should stay generic; site-specific behavior belongs in `internal/adapters/<site_id>/`.

## Adapter Checklist

1. Pick a stable `site id`.
2. Define allowed hosts and deny patterns.
3. Add seed URLs for high-value public pages.
4. Implement page classification.
5. Parse title, description, headings, canonical URL, main text, and useful metadata.
6. Add eval queries with expected refs.
7. Register the adapter in `internal/cli/root.go`.
8. Add schema/output smoke coverage if the command surface changes.
9. Add sanitized parser fixtures and policy tests.
10. Run `bash scripts/verify.sh`.

## Interface

```go
type Adapter interface {
    Manifest() Manifest
    Seeds() []Seed
    Classify(rawURL string, html string) PageKind
    Parse(rawURL string, html string) Document
    AllowedHosts() []string
    DenyRules() []Rule
    EvalQueries() []QueryCase
}
```

## Manifest Guidance

Keep the manifest honest and conservative:

- `base_urls`: public entrypoints, not private dashboards.
- `allowed_hosts`: exact public hosts required by the site.
- `robots_policy`: describe fail-closed behavior.
- `rate_limit`: default polite fetch rate.
- `deny_patterns`: login, settings, account, billing, API keys, private dashboards, and other unsafe paths.
- `duplicate_patterns`: tracking query params, fragments, and known duplicate routes.
- `source_attribution`: clear source attribution for exported rows.

## Parser Guidance

Parsers should produce retrieval-friendly documents:

- stable `ref`;
- canonical `url`;
- concise `title`;
- `kind`;
- `site`;
- `content_type`;
- short `snippet`;
- optional full `text`;
- useful `metadata`;
- safe `next_actions`.

Do not parse secrets, session state, user-specific content, or authenticated pages.

## Registering an Adapter

After adding `internal/adapters/acme_docs`, register it in the CLI registry:

```go
registry := site.NewRegistry(
    openai_docs.New(),
    acme_docs.New(),
)
```

Then use it:

```bash
webcli sync --site acme-docs --json
webcli search --site acme-docs "getting started" --json
```

## Common Adapter Problems

- Search returns weak results: improve seed snippets, parser text extraction, and eval queries.
- Live sync fails: check robots availability, allowed hosts, denied paths, redirects, and current public URLs.
- Too many duplicates: add duplicate patterns and normalize refs.
- Agent cannot choose next command: ensure every document has `next_actions`.
- Site HTML changes frequently: keep parser fixtures small, sanitized, and focused on semantic structure.
