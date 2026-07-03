# Limitations and Resolution Paths

`webcli` is ready as an open-source technical preview. These are the known gaps before calling it a mature multi-site framework.

## Current Limitations

- Only one demo adapter ships today.
- Search is a simple deterministic local ranker, not a full BM25/vector hybrid engine.
- JSON schemas are present and checked for valid JSON, but full runtime schema validation is not yet wired into the CLI.
- Live crawling is intentionally shallow and bounded.
- There are no packaged releases yet.
- There is no MCP server; the project deliberately starts with the CLI-as-tool contract.

## Resolution Paths

- Add more adapters and eval suites to prove the abstraction across site shapes.
- Replace or extend the local ranker with BM25 while preserving stable output schemas.
- Add runtime schema validation in smoke tests and optionally in debug builds.
- Add release automation with tagged binaries, checksums, SBOM, and provenance.
- Add optional MCP wrapping later without weakening the CLI contract.
- Add adapter scaffolding tooling once at least two or three adapters reveal repeated patterns.

## Non-Goals

- Login automation.
- Credential capture.
- Cookie/session import.
- Private endpoint discovery.
- Anti-bot bypass.
- Scraping non-public or user-specific data.
