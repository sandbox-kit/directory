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

## Docker

Build the image from the repository root:

```bash
docker build -f apps/webhook/Dockerfile -t webhook:latest .
```

Run it:

```bash
docker run --rm -p 8081:8081 webhook:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

## Configuration

| Variable       | Purpose                            |
| -------------- | ---------------------------------- |
| `WEBHOOK_PORT` | Echo listen address (e.g. `:8081`) |

See [`.env.example`](../../.env.example).

## Routes

| Method | Path                 | Description                   |
| ------ | -------------------- | ----------------------------- |
| `GET`  | `/v1/webhook/health` | Liveness (`service: webhook`) |

Example:

```bash
curl -s http://localhost:8081/v1/webhook/health
```

## Layout

- `cmd/webhook` — entrypoint
- `internal/config` — listen address from env
- `internal/server` — Echo factory
