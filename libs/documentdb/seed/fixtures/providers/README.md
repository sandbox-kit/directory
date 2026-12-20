# Sandbox provider fixtures

Part of [`libs/documentdb`](../../README.md) seed data. Ten sandbox vendors with full service and pricing graphs, carried forward from the previous Sandbox Directory site and used to exercise the DocumentDB schema.

One `*.json` file per company: shared `company` block and a **`services`** array. Each element has `service`, `price_sheet`, `tiers`, `meter_prices`, and `isolation_tag_id`.

Register filenames in `../manifest.json` → `provider_files`.
