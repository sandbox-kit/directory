# webhook

Small Go HTTP service (Echo) for **inbound webhooks** — health checks today, with room for provider callback endpoints.

## Run

```bash
pnpm nx run webhook:serve
```

```bash
pnpm nx run webhook:build
pnpm nx run webhook:lint
pnpm nx run webhook:test
pnpm nx run webhook:tidy
```

## Configuration

| Variable       | Purpose                            |
| -------------- | ---------------------------------- |
| `WEBHOOK_PORT` | Echo listen address (e.g. `:8081`) |

See [`.env.example`](../../.env.example).

## Routes

| Method | Path      | Description                   |
| ------ | --------- | ----------------------------- |
| `GET`  | `/health` | Liveness (`service: webhook`) |

Example:

```bash
curl -s http://localhost:8081/health
```

## Layout

- `cmd/webhook` — entrypoint
- `internal/config` — listen address from env
- `internal/server` — Echo factory
