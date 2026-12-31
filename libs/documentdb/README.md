# documentdb

Shared **MongoDB / Amazon DocumentDB** client, JSON schema migrations, billing catalog definitions, and greenfield seed tooling for **Sandbox Directory**.

Available to the Go apps through `go.work`. No app imports it yet; the migrate and seed commands do.

## Responsibilities

- **Connection** — `NewClient` loads `MONGODB_*` from the environment (see repo [`.env.example`](../../.env.example)).
- **Migrations** — [golang-migrate](https://github.com/golang-migrate/migrate) JSON files for collections, validators, and indexes.
- **Catalog** — `catalog/*.json` for billing meters/models and isolation tags.
- **Seed** — Load catalog plus sandbox provider fixtures into an empty database.

## Commands (from repo root)

| Target                                            | Purpose                                          |
| ------------------------------------------------- | ------------------------------------------------ |
| `pnpm nx run documentdb:migrate-up`               | Apply all pending migrations                     |
| `pnpm nx run documentdb:migrate-up -- <N>`        | Apply only the next N pending migrations         |
| `pnpm nx run documentdb:migrate-down`             | Roll back one step                               |
| `pnpm nx run documentdb:migrate-version`          | Print current version                            |
| `pnpm nx run documentdb:migrate-create -- <name>` | Create a new JSON migration pair                 |
| `pnpm nx run documentdb:seed-validate`            | Validate fixtures against catalog                |
| `pnpm nx run documentdb:seed-up`                  | Migrate (if needed) + seed catalog and providers |
| `pnpm nx run documentdb:seed-down`                | Remove seeded data                               |

Go hygiene (from `@nx-go/nx-go`): `generate`, `lint`, `test`, `tidy`.

Dry-run seed without writes:

```bash
cd libs/documentdb && go run ./cmd/seed up --dry-run
```

## Local database

Docker Compose at the repo root builds the image in this package (`Dockerfile`) and exposes MongoDB on port `27017`. Bootstrap users come from `MONGO_*` variables in `.env`; applications use `MONGODB_*`.

## Further reading

- [Migrations](migrations/README.md) — billing catalog enums, isolations, services, pricing collections
- [Seed](seed/README.md) — greenfield flow and package layout
- [Provider fixtures](seed/fixtures/providers/README.md) — per-vendor JSON graphs for seed and schema checks
