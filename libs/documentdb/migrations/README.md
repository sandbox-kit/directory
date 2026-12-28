# Migrations

Part of [`libs/documentdb`](../README.md). [golang-migrate](https://github.com/golang-migrate/migrate) JSON files (`{version}_{name}.up.json` / `.down.json`). Applied version is stored in `schema_migrations`.

Load `MONGODB_*` from `.env` (same as apps), then from the repo root:

```bash
pnpm nx run documentdb:migrate-up          # all pending
pnpm nx run documentdb:migrate-up -- 1     # only the next one
pnpm nx run documentdb:migrate-down
pnpm nx run documentdb:migrate-version
pnpm nx run documentdb:migrate-create -- <name>
```

`migrate-create` uses the upstream `migrate create` CLI (sequencing, up/down pair). Edit the generated JSON before `migrate`.

## URL fields

Every URL field in `companies` and `services` uses the pattern `^https?://[^\s]*[^\s/]$`: `http` or `https`, no whitespace, and no trailing slash. Strip the trailing slash before you insert, and use the same pattern for new URL fields.

## Billing catalog (`billing_meters` / `billing_models`)

`slug` is a **`$jsonSchema` enum** aligned with `id` in `../catalog/billing_meters.json` and `../catalog/billing_models.json`. There is **no unique index on `slug`**; pricing references use **`_id`**. When you add a catalog id, update the JSON **and** the enum in `000005` / `000006`, then re-apply migrations (or `collMod` in a follow-up migration if you cannot recreate collections).

**`000001` companies** — required **`pricing_urls`**: a non-empty array of unique `http(s)` URLs for pages that carry pricing (marketing pricing page, docs, or both). Unique indexes on `slug` and `website_url`; URLs are compared as exact strings, so `https://e2b.dev` and `https://www.e2b.dev` count as different.

**`000002` monitors** — one document per Firecrawl monitor. Field names (camelCase) and limits mirror the [create monitor API](https://docs.firecrawl.dev/api-reference/endpoint/monitor-create); fields Firecrawl would default are required here. **`sourceId`** is the monitor id returned by Firecrawl: leave it out on insert (not `null` or empty) and set it once the monitor exists. A sparse unique index covers it. `targets` accepts only `type: "search"` for now; add `scrape` / `crawl` with a `collMod` migration. `includeDomains` and `excludeDomains` cannot both be set. `schedule` takes a numeric five-field `cron`, not Firecrawl's `text` form. `nextRunAt`, `lastRunAt`, `currentCheckId`, `estimatedCreditsPerMonth` and `lastCheckSummary` mirror the [get monitor API](https://docs.firecrawl.dev/api-reference/endpoint/monitor-get): optional, nullable, and written only by the sync service.

**`000003` isolations** — fixed catalog; `slug` is an enum of **`isolation_tags.id`** from `../catalog/isolation_tags.json`. Unique index on `slug`. Seed inserts one row per tag on first `seed up` (see `../seed/catalog.go`).

**`000004` services** — each service requires **`isolation_id`** pointing at `isolations._id`. Many services may share the same isolation; use multiple service documents (not multiple isolation rows) when one vendor ships several stacks.

## Seed (pricing schema verification)

After `migrate-up`, seed billing catalog (and any provider JSON listed in `../seed/fixtures/manifest.json`):

```bash
pnpm nx run documentdb:seed-validate
pnpm nx run documentdb:seed-up           # full catalog + 10 sandbox provider fixtures
```

See `../seed/README.md`.
