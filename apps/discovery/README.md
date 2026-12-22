# discovery

Go HTTP service: **`GET /health`** only. Firecrawl wiring (config, prompt, client, `StartAgent`) lives under `internal/` for jobs and future callers—not exposed as HTTP routes.

## Run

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

| Variable                      | Purpose                                                 |
| ----------------------------- | ------------------------------------------------------- |
| `DISCOVERY_PORT`              | Listen address (e.g. `:8082`)                           |
| `FIRECRAWL_API_KEY`           | Firecrawl API key (optional; enables client at startup) |
| `DISCOVERY_AGENT_MAX_CREDITS` | Credit cap per agent run (default `1000`)               |

## HTTP API

| Method | Path      | Description                                                         |
| ------ | --------- | ------------------------------------------------------------------- |
| `GET`  | `/health` | Liveness; `firecrawl_ready` when the Firecrawl client is configured |

## Layout

| Path                 | Role                     |
| -------------------- | ------------------------ |
| `cmd/discovery`      | HTTP entrypoint          |
| `internal/config`    | Environment              |
| `internal/prompt`    | Sandbox discovery prompt |
| `internal/firecrawl` | Client + `StartAgent`    |
| `internal/server`    | Routes and JSON helpers  |
