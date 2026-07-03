# Troubleshooting

## `local index not found`

Run:

```bash
webcli sync --site openai-docs --json
```

Then retry `search`, `show`, `snapshot`, or `export`.

## `ROBOTS_UNAVAILABLE`

Live fetching is fail-closed. The remote `robots.txt` could not be fetched. Retry later, use metadata-only sync, or check the adapter's `base_urls`.

```bash
webcli sync --site openai-docs --json
```

## `URL_DENIED` or `URL_DISALLOWED`

The adapter policy blocked the URL. This is expected for private, login, dashboard, API-key, settings, or non-allowed-host paths. Do not work around this with cookies, private endpoints, or anti-bot bypass.

## `HTTP_ERROR`

The public page returned a non-2xx response. Check whether the seed URL still exists and update the adapter if the website moved the page.

## Weak Search Results

Run evals:

```bash
webcli eval --site openai-docs --queries testdata/eval/openai-docs.jsonl --json
```

Improve seed snippets, parsed text, or eval cases. Search is local and deterministic, so weak results usually mean the local document text is too thin.

## Agent Integration Issues

Start with:

```bash
webcli connector --site openai-docs --json
```

Use the connector manifest to discover command args, output schemas, sync requirements, and exit codes.

## Cache Issues

Use an explicit cache directory for repeatable runs:

```bash
webcli --cache-dir /tmp/webcli-cache sync --site openai-docs --json
webcli --cache-dir /tmp/webcli-cache search --site openai-docs "responses api" --json
```

You can also set `WEBCLI_CACHE_DIR`.
