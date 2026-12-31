# webhook

Go entry point for **inbound webhooks**. It prints a hello world message and exits; there are no HTTP routes yet.

## Run

From the repository root:

```bash
pnpm nx run webhook:serve
```

Build a binary to `dist/apps/webhook`:

```bash
pnpm nx run webhook:build
```

Other Nx targets: `generate`, `lint`, `test`, `tidy`.

## Layout

- `cmd/webhook`: entry point

Module path: `apps/webhook` (see `go.mod` and workspace `go.work`).
