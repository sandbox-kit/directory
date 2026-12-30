# worker

Go **background worker** — interval-based processing loop (placeholder ticks today). Intended for async catalog maintenance, ingestion follow-ups, or queue consumers as Sandbox Directory matures.

## Run

```bash
pnpm nx run worker:serve
```

```bash
pnpm nx run worker:build
pnpm nx run worker:lint
pnpm nx run worker:test
pnpm nx run worker:tidy
```

The default ticker interval is 30 seconds (`internal/worker`). The process exits cleanly on `SIGINT` / `SIGTERM`.

## Docker

Build the image from the repository root:

```bash
docker build -f apps/worker/Dockerfile -t worker:latest .
```

Run it:

```bash
docker run --rm worker:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

## Configuration

Shared MongoDB settings (`MONGODB_*`) will apply when worker jobs touch DocumentDB. See [`.env.example`](../../.env.example).

## Layout

- `cmd/worker` — entrypoint
- `internal/worker` — ticker and `Run` loop

Module path: `apps/worker` in `go.work`.
