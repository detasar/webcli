# webcli

`webcli` turns public websites into agent-ready command-line interfaces.

The core idea is **CLI is the new MCP**: every command is a stable tool contract with deterministic JSON/JSONL output, schemas, exit codes, stable refs, and `next_actions`.

This repository is a generic framework. Site support lives in adapters. The first adapter is a low-risk demo for public OpenAI Developers documentation.

## Use Cases

- Build local, retrieval-ready indexes from public documentation sites.
- Give LLM agents deterministic website tools without running a server.
- Replace brittle ad hoc scraping scripts with explicit site manifests, URL policy, schemas, and refs.
- Export JSONL datasets for RAG ingestion, eval suites, documentation QA, and local search workflows.
- Prototype website-specific CLIs before deciding whether an MCP server or hosted API is necessary.

## Design Principles

- `stdout` is data only.
- `stderr` is diagnostics and errors only.
- Live fetching is explicit, bounded, robots-aware, and fail-closed.
- Search is local over the cache, not a remote site-search endpoint.
- Every navigable item includes `ref`, `url`, `title`, `kind`, `site`, `content_type`, `snippet`, `metadata`, and `next_actions`.
- Errors use stable codes and nonzero exit statuses.
- Adapters define site-specific rules; the core stays generic.

## Quickstart

```bash
go build -trimpath -o webcli ./cmd/webcli
tmp="$(mktemp -d)"

./webcli --cache-dir "$tmp" sync --site openai-docs --json
./webcli --cache-dir "$tmp" search --site openai-docs "responses api" --json
./webcli --cache-dir "$tmp" snapshot --site openai-docs --jsonl > docs.jsonl
```

## Commands

```bash
webcli sync --site openai-docs --json
webcli search --site openai-docs "responses api" --json
webcli show --site openai-docs api/docs/guides/migrate-to-responses --json
webcli snapshot --site openai-docs --jsonl
webcli export --site openai-docs --ref api/docs/guides/migrate-to-responses --jsonl
webcli browse --site openai-docs --json
webcli tree --site openai-docs --json
webcli eval --site openai-docs --queries testdata/eval/openai-docs.jsonl --json
webcli doctor --json
webcli schema list --json
```

## Architecture

```mermaid
flowchart LR
  A["Site Adapter"] --> B["Manifest, seeds, deny rules"]
  B --> C["Policy"]
  C --> D["Robots and allowed hosts"]
  D --> E["Fetcher"]
  E --> F["Parser"]
  F --> G["Document index"]
  G --> H["Search, show, browse, tree"]
  G --> I["Snapshot and export JSONL"]
  H --> J["Agent next_actions"]
  I --> J
```

```mermaid
sequenceDiagram
  participant Agent
  participant CLI as webcli
  participant Cache
  participant Site as Public Website

  Agent->>CLI: sync --site openai-docs --json
  CLI->>Cache: write seed metadata
  alt --fetch-pages or --discover-sitemaps
    CLI->>Site: fetch robots.txt
    Site-->>CLI: robots and sitemap refs
    CLI->>Site: fetch bounded allowed pages
    Site-->>CLI: public HTML
    CLI->>Cache: write parsed documents
  end
  CLI-->>Agent: JSON sync report with next_actions
  Agent->>CLI: search "responses api" --json
  CLI->>Cache: read local index
  CLI-->>Agent: ranked refs with show/export actions
```

## Adapter Contract

Adapters implement:

```go
Manifest() SiteManifest
Seeds() []Seed
Classify(url, html) PageKind
Parse(url, html) Document
AllowedHosts() []string
DenyRules() []Rule
EvalQueries() []QueryCase
```

A site manifest declares identity, base URLs, allowed hosts, robots strategy, rate limits, content selectors, deny patterns, duplicate patterns, legal notice, and source attribution.

## Live Fetching

Metadata-only sync is the default:

```bash
webcli sync --site openai-docs --json
```

Live public page fetching requires explicit flags:

```bash
webcli sync --site openai-docs --discover-sitemaps --fetch-pages --max-pages 5 --rate-limit 1rps --json
```

If robots policy is unavailable, live fetching fails closed. Private, dashboard, login, settings, and API-key paths are denied by adapter policy.

## Output Contract

JSONL snapshot rows are ingestion-ready retrieval documents:

```json
{"ref":"api/docs/guides/migrate-to-responses","url":"https://developers.openai.com/api/docs/guides/migrate-to-responses","title":"Migrate to Responses API","kind":"guide","site":"openai-docs","content_type":"text/html","snippet":"Guide material for adopting the Responses API.","metadata":{"adapter":"openai-docs"},"source":"seed","next_actions":["webcli show --site openai-docs api/docs/guides/migrate-to-responses --json","webcli export --site openai-docs --ref api/docs/guides/migrate-to-responses --jsonl","webcli snapshot --site openai-docs --jsonl"],"weight":45}
```

Schemas live under `schemas/` and are discoverable through:

```bash
webcli schema list --json
```

## Safety

`webcli` is for public websites. It does not implement login automation, credential capture, private endpoint discovery, anti-bot bypass, cookie/session import, or private data scraping.

The framework is designed for responsible public-site access:

- allowed-host policy;
- denylist policy;
- robots-aware live fetch;
- local cache and local search;
- bounded `--max-pages` crawling;
- redaction utilities for diagnostics and tests.

## Development

```bash
GO_BIN=/home/emre/.local/go/bin/go bash scripts/verify.sh
```

The verification script runs:

- module verification;
- formatting checks;
- `go test ./...`;
- `go vet ./...`;
- schema JSON validation;
- CLI output smoke tests;
- docs examples smoke tests;
- secret and redaction smokes.

## Repository Layout

```text
cmd/webcli/                       CLI entrypoint
internal/cli/                     Cobra command surface and error model
internal/core/cache/              JSONL index and manifest cache
internal/core/discovery/          sitemap discovery helpers
internal/core/export/             snapshot/export builders
internal/core/fetch/              polite bounded HTTP fetcher
internal/core/index/              local search
internal/core/policy/             URL, robots, denylist policy
internal/core/safety/             redaction helpers
internal/core/schema/             schema registry
internal/core/site/               adapter interfaces and shared models
internal/adapters/openai_docs/    demo adapter
schemas/                          output schemas
scripts/                          verification and smoke gates
testdata/eval/                    search eval suites
```

## License

MIT
