# api

Go entry point for the Sandbox Directory API. It prints a hello world message and exits; there are no HTTP routes yet.

## Run

From the repository root:

```bash
pnpm nx run api:serve
```

Build a binary to `dist/apps/api`:

```bash
pnpm nx run api:build
```

Other Nx targets: `generate`, `lint`, `test`, `tidy`.

## Layout

- `cmd/api`: entry point

Module path: `apps/api` (see `go.mod` and workspace `go.work`).
