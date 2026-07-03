# webcli

`webcli` turns public websites into agent-ready command-line interfaces.

The core idea is **CLI is the new MCP**: every command is a stable tool contract with deterministic JSON/JSONL output, schemas, exit codes, stable refs, and `next_actions`.

This repository is a generic framework. Site support lives in adapters. The first adapter is a low-risk demo for public OpenAI Developers documentation.

Status: open-source technical preview. The CLI contract, tests, schemas, docs, and demo adapter are in place; see [Limitations](#limitations) before positioning it as a mature multi-site product.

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

The default `sync` is metadata-only and works without crawling live pages.

## Installation

From a local clone:

```bash
go build -trimpath -o webcli ./cmd/webcli
```

After the repository is published under the module path, users can install with:

```bash
go install github.com/detasar/webcli/cmd/webcli@latest
```

Before announcing a release, run:

```bash
bash scripts/verify.sh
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
webcli connector --site openai-docs --json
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

### Adding a New Site

Create a package under `internal/adapters/<site_id>/`, implement the adapter interface, then register it in `internal/cli/root.go`.

Minimum adapter checklist:

- choose a stable `site id`;
- define public `base_urls`;
- allow only required public hosts;
- deny login, account, settings, API-key, billing, private dashboard, and unsafe paths;
- add high-value seed URLs;
- parse title, description, headings, canonical URL, main text, and metadata;
- add eval queries with expected refs;
- add sanitized parser and policy tests;
- run `bash scripts/verify.sh`.

Full guide: [docs/ADAPTERS.md](docs/ADAPTERS.md).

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

## How to Use It for Agents

Agents should start by reading the connector manifest:

```bash
webcli connector --site openai-docs --json
```

Recommended agent loop:

```text
connector -> sync -> search -> show/export -> snapshot when ingestion is needed
```

Example:

```bash
webcli connector --site openai-docs --json
webcli sync --site openai-docs --json
webcli search --site openai-docs "structured outputs" --json
webcli show --site openai-docs api/docs/guides/structured-outputs --json
```

Agents should branch on `error.code`, follow `next_actions`, and treat `ref` values as stable handles. They should not scrape private pages, import sessions, bypass denied URLs, or retry policy failures through alternate endpoints.

More detail: [docs/AGENTS.md](docs/AGENTS.md) and [docs/CONNECTOR.md](docs/CONNECTOR.md).

## Agent Connector

`webcli connector` emits a machine-readable manifest for agent runtimes. It includes:

- command argv templates;
- output schema paths;
- sync requirements;
- stdout/stderr rules;
- exit codes;
- cache configuration;
- safety boundaries;
- first `next_actions`.

This is the concrete expression of **CLI is the new MCP** in this project: agents can use the CLI directly as a tool layer without a long-running server.

## Safety

`webcli` is for public websites. It does not implement login automation, credential capture, private endpoint discovery, anti-bot bypass, cookie/session import, or private data scraping.

The framework is designed for responsible public-site access:

- allowed-host policy;
- denylist policy;
- robots-aware live fetch;
- local cache and local search;
- bounded `--max-pages` crawling;
- redaction utilities for diagnostics and tests.

## Troubleshooting

Common fixes:

- `NOT_FOUND`: run `webcli sync --site openai-docs --json`.
- `ROBOTS_UNAVAILABLE`: retry later or use metadata-only sync; live fetching fails closed.
- `URL_DENIED` or `URL_DISALLOWED`: the adapter policy blocked the path; do not bypass it.
- `HTTP_ERROR`: update the adapter seed if the public page moved.
- weak search results: improve seed snippets, parsed text, and eval queries.

Full guide: [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md).

## Limitations

Known gaps:

- only one demo adapter ships today;
- search is deterministic local ranking, not a full BM25/vector hybrid engine;
- runtime schema validation is not yet wired into every command path;
- live crawling is intentionally shallow and bounded;
- release binaries/packages are not published yet;
- there is no MCP server in the first release.

Resolution paths are documented in [docs/LIMITATIONS.md](docs/LIMITATIONS.md).

## Development

```bash
bash scripts/verify.sh
```

If Go is not on `PATH`, pass it explicitly:

```bash
GO_BIN=/path/to/go bash scripts/verify.sh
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
docs/                             adapter, agent, connector, and troubleshooting guides
```

## License

MIT
