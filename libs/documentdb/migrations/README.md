# Migrations

[golang-migrate](https://github.com/golang-migrate/migrate) JSON files (`{version}_{name}.up.json` / `.down.json`). Applied version is stored in `schema_migrations`.

Load `MONGODB_*` from `.env` (same as apps), then from the repo root:

```bash
pnpm nx run documentdb:migrate-up
pnpm nx run documentdb:migrate-down
pnpm nx run documentdb:migrate-version
pnpm nx run documentdb:migrate-create -- <name>
```

`migrate-create` uses the upstream `migrate create` CLI (sequencing, up/down pair). Edit the generated JSON before `migrate`.
