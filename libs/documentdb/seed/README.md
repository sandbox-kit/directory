# DocumentDB seed

Greenfield load after **`migrate-up`**: assert seeded collections are empty, insert the full billing **catalog**, then **10** sandbox provider graphs from embedded JSON.

## Flow

| Step | Command |
|------|---------|
| Check fixtures | `pnpm nx run documentdb:seed-validate` |
| Migrations | `pnpm nx run documentdb:migrate-up` |
| Seed | `pnpm nx run documentdb:seed-up` |
| Reset seed data | `pnpm nx run documentdb:seed-down` |

Dry run (no DB writes): `go run ./cmd/seed up --dry-run`

## What `up` writes

1. **Catalog** — all `isolations`, `billing_meters`, and `billing_models` from `../catalog`
2. **Providers** — per `fixtures/providers/*.json` (see `fixtures/manifest.json`): company, service (`isolation_id`), price sheet, tiers, meter prices

Each provider fixture must set `isolation_tag_id` (matches `isolations.slug`).

## Package layout

- `seed.go` — `Up`, `Down`, `Validate`
- `catalog.go` — load and insert catalog rows
- `fixtures.go` — embed manifest + provider JSON
- `provider.go` — insert provider graph
- `validate.go` — fixture ↔ catalog checks
- `oid.go` — stable ObjectIds from logical keys