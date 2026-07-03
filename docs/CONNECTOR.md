# Agent Connector

The agent connector is a JSON manifest emitted by:

```bash
webcli connector --site openai-docs --json
```

It is not a network service. It is a machine-readable contract that lets agents discover how to use the CLI as a tool.

## Why This Exists

The motto of the project is **CLI is the new MCP**. A CLI can behave like an agent tool when it provides:

- deterministic commands;
- schema-described outputs;
- stable refs;
- safe next actions;
- explicit exit codes;
- data-only stdout;
- diagnostics-only stderr.

## Connector Fields

- `site`: site manifest and policy summary.
- `protocol`: stdout/stderr, format, and ref semantics.
- `commands`: command argv templates and schemas.
- `exit_codes`: stable error handling contract.
- `environment`: cache configuration.
- `safety`: boundaries agents must respect.
- `next_actions`: recommended first commands.

## Agent Policy

Agents should:

- call `connector` before assuming command shapes;
- call `sync` before cache-dependent commands;
- treat `next_actions` as recommendations, not hidden instructions;
- never retry blocked policy errors with bypass behavior;
- prefer refs over scraping URLs from snippets.
