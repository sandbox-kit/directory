# api

Go HTTP service (Echo) that exposes the Sandbox Directory API and connects to DocumentDB through `libs/documentdb`.

## Run

From the repository root, with `.env` configured and MongoDB running:

```bash
pnpm nx run api:serve
```

Build a binary to `dist/apps/api`:

```bash
pnpm nx run api:build
```

Other Nx targets: `generate`, `lint`, `test`, `tidy`.

```bash
pnpm nx run api:lint
pnpm nx run api:test
pnpm nx run api:tidy
```

## Docker

Build the image from the repository root:

```bash
docker build -f apps/api/Dockerfile -t api:latest .
```

Run it:

```bash
docker run --rm -p 8080:8080 api:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

## Configuration

| Variable    | Purpose                                              |
| ----------- | ---------------------------------------------------- |
| `API_PORT`  | Echo listen address (e.g. `:8080`)                   |
| `MONGODB_*` | Database connection (shared with `documentdb` tools) |

See [`.env.example`](../../.env.example).

## Routes

| Method | Path             | Description               |
| ------ | ---------------- | ------------------------- |
| `GET`  | `/v1/api/health` | Liveness (`service: api`) |

Example:

```bash
curl -s http://localhost:8080/v1/api/health
```

## Layout

- `cmd/api` — entrypoint
- `internal/config` — environment loading
- `internal/server` — Echo setup and routes

Module path: `apps/api` (see `go.mod` and workspace `go.work`).
