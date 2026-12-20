# DocumentDB seed

Part of [`libs/documentdb`](../README.md). Greenfield load on an **empty database**: **`seed up`** runs **validate** → **migrate up** → billing **catalog** + **13** service graphs from **10** provider JSON files (`beam`, `modal`, and `northflank` use `services[]` for two runtimes each).

## Commands

| Step            | Command                                |
| --------------- | -------------------------------------- |
| Check fixtures  | `pnpm nx run documentdb:seed-validate` |
| Migrate only    | `pnpm nx run documentdb:migrate-up`    |
| Greenfield seed | `pnpm nx run documentdb:seed-up`       |
| Clear seed data | `pnpm nx run documentdb:seed-down`     |

Dry run (no writes): `go run ./cmd/seed up --dry-run`

## Provider fixtures

One file per company in `fixtures/providers/` (see `fixtures/manifest.json`): `company` plus `services[]` (each entry is one service + pricing graph + `isolation_tag_id`).

## Package layout

- `seed.go` — `Up` (migrate + seed), `Down`, `Validate`
- `catalog.go` — load and insert catalog rows
- `fixtures.go` — embed manifest + provider JSON
- `provider.go` — insert provider graph
- `validate.go` — fixture ↔ catalog checks
- `oid.go` — stable ObjectIds from logical keys
