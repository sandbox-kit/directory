# discovery

Go service for **provider discovery**: scheduled background work plus HTTP handlers (Firecrawl agent integration) for extracting structured sandbox metadata.

## Run

Background discovery loop (24h ticker in `cmd/discovery` today):

```bash
pnpm nx run discovery:serve
```

```bash
pnpm nx run discovery:build
pnpm nx run discovery:lint
pnpm nx run discovery:test
pnpm nx run discovery:tidy
```

## Configuration

| Variable            | Purpose                                                                                |
| ------------------- | -------------------------------------------------------------------------------------- |
| `FIRECRAWL_API_KEY` | Firecrawl API key for agent-driven extraction                                          |
| Other env           | Loaded via `internal/config` (see app source and [`.env.example`](../../.env.example)) |

If `FIRECRAWL_API_KEY` is unset, the process still starts but logs a warning.

## HTTP API (package)

`internal/server` defines routes intended for a discovery HTTP process:

| Method | Path              | Description                                                   |
| ------ | ----------------- | ------------------------------------------------------------- |
| `GET`  | `/health`         | Liveness; includes `firecrawl_ready`                          |
| `GET`  | `/firecrawl/play` | Start a Firecrawl agent job with the sandbox discovery schema |

Wire-up to a long-running HTTP `main` may still be in progress — the ticker in `cmd/discovery` is what `nx serve` runs today.

## Schema and catalog

- `internal/schema` — JSON schemas for discovery payloads (pricing, companies, sandbox nodes).
- `internal/catalog` — Enum/catalog JSON aligned with `libs/documentdb` (e.g. isolation tags).

Captured outputs may land under `output/` during development.

## Layout

- `cmd/discovery` — current entrypoint (interval-based runner)
- `internal/discovery` — ticker loop
- `internal/server` — Firecrawl and health handlers
