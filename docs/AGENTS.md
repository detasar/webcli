# Using webcli with Agents

`webcli` exposes websites as deterministic command-line tools. The agent contract is intentionally simple: call a command, read JSON or JSONL from `stdout`, inspect stable refs, then follow `next_actions`.

## Agent Loop

```text
1. Run webcli connector --site <site> --json.
2. Run webcli sync --site <site> --json when the local index is missing or stale.
3. Run webcli search --site <site> "<query>" --json.
4. Use result refs with webcli show or webcli export.
5. Use snapshot --jsonl when a retrieval system needs a full ingestion dataset.
```

## Connector Manifest

```bash
webcli connector --site openai-docs --json
```

The connector manifest describes:

- available commands;
- expected output schemas;
- whether a command requires `sync`;
- cache configuration;
- exit codes;
- safety boundaries;
- recommended next actions.

Agents should prefer the connector manifest over hard-coded command knowledge.

## Output Rules

- `stdout` is data only.
- `stderr` is diagnostics and JSON error envelopes only.
- JSON output is one object.
- JSONL output is one retrieval document per line.
- `ref` values are stable identifiers for `show` and `export`.
- `next_actions` are safe follow-up commands the agent can choose from.

## Error Handling

Agents should branch on `error.code`, not the human-readable message.

Common codes:

- `NOT_FOUND`: run `sync`, check the requested site id, or search for a nearby ref.
- `URL_DENIED` or `URL_DISALLOWED`: do not retry with bypass behavior; the site policy blocked it.
- `ROBOTS_UNAVAILABLE`: live fetching failed closed; retry later or use metadata-only sync.
- `HTTP_ERROR`: the remote public page returned a non-2xx response.
- `RUNTIME_ERROR`: unexpected local error; report command, args, exit code, and stderr.

## Minimal Agent Command Set

```bash
webcli connector --site openai-docs --json
webcli sync --site openai-docs --json
webcli search --site openai-docs "responses api" --json
webcli show --site openai-docs api/docs/guides/migrate-to-responses --json
webcli snapshot --site openai-docs --jsonl
```

## Safety Contract

Agents must not use `webcli` to attempt login automation, credential capture, cookie import, session replay, private endpoint discovery, anti-bot bypass, or access to non-public data.
