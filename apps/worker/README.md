# worker

Go entry point for **background processing**. It prints a hello world message and exits; there are no jobs yet.

## Run

From the repository root:

```bash
pnpm nx run worker:serve
```

Build a binary to `dist/apps/worker`:

```bash
pnpm nx run worker:build
```

Other Nx targets: `generate`, `lint`, `test`, `tidy`.

## Layout

- `cmd/worker`: entry point

Module path: `apps/worker` (see `go.mod` and workspace `go.work`).
