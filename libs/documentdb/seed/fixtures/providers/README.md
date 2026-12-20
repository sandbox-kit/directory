# Sandbox provider fixtures

Part of [`libs/documentdb`](../../README.md) seed data. Ten companies from [sandbox.directory](https://sandbox.directory) for DocumentDB schema verification.

One `*.json` file per company: shared `company` block and a **`services`** array. Each element has `service`, `price_sheet`, `tiers`, `meter_prices`, and `isolation_tag_id`.

Register filenames in `../manifest.json` → `provider_files`.
