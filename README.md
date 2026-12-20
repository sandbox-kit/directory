# Directory

**Compare and catalog developer sandboxes and compute platforms** — pricing models, isolation tiers, and provider metadata stored in MongoDB-compatible DocumentDB, with services for ingestion, APIs, and a web UI.

> **Status:** Early development. Schema, seeds, and service shells are in place; product surfaces are still evolving.

## What this is

Directory is an [Nx](https://nx.dev) monorepo aimed at [sandbox.directory](https://sandbox.directory)-style coverage: companies, services, billing catalogs, and price sheets in a single queryable store. It is **not** a hosted comparison site yet — run it locally, seed sandbox provider fixtures, and extend the apps from here.

**Use something else when** you only need a static list or docs without a structured database — this repo optimizes for **typed catalog data**, migrations, and long-running workers.

## Prerequisites

| Tool                             | Version                                            |
| -------------------------------- | -------------------------------------------------- |
| [pnpm](https://pnpm.io)          | `10.20.0` (see `packageManager` in `package.json`) |
| [Go](https://go.dev)             | `1.27` (see `go.work`)                             |
| [Docker](https://www.docker.com) | For local MongoDB (`docker compose`)               |

## Quick start

From the repository root:

```bash
cp .env.example .env
pnpm install
docker compose up -d
pnpm nx run documentdb:migrate-up
pnpm nx run documentdb:seed-validate
pnpm nx run documentdb:seed-up
```

Start the HTTP API (Echo on `API_PORT`, default `:8080`):

```bash
pnpm nx run api:serve
```

Check health and database connectivity:

```bash
curl -s http://localhost:8080/health
curl -s http://localhost:8080/ping
```

Run the React web app (Vite dev server):

```bash
pnpm nx run web:dev
```

## Workspace layout

| Project                                   | Type         | Description                                               |
| ----------------------------------------- | ------------ | --------------------------------------------------------- |
| [`web`](apps/web/README.md)               | React (Vite) | Front-end for browsing catalog data                       |
| [`api`](apps/api/README.md)               | Go           | Public HTTP API over DocumentDB                           |
| [`discovery`](apps/discovery/README.md)   | Go           | Provider discovery jobs and Firecrawl-assisted extraction |
| [`worker`](apps/worker/README.md)         | Go           | Background processing (interval worker)                   |
| [`webhook`](apps/webhook/README.md)       | Go           | Inbound webhook HTTP service                              |
| [`documentdb`](libs/documentdb/README.md) | Go library   | MongoDB client, JSON migrations, catalog seed             |

Database details: [migrations](libs/documentdb/migrations/README.md) · [seed](libs/documentdb/seed/README.md) · [provider fixtures](libs/documentdb/seed/fixtures/providers/README.md)

## Common Nx tasks

Use `pnpm nx` so the workspace package manager resolves the CLI (see `AGENTS.md`).

```bash
pnpm nx show projects              # list projects
pnpm nx graph                      # dependency graph
pnpm nx run <project>:<target>     # e.g. api:build, web:test
pnpm nx run-many -t build          # build all configured targets
```

Go apps share modules via `go.work` (`api`, `discovery`, `webhook`, `worker`, `libs/documentdb`).

## Environment

Copy [`.env.example`](.env.example) to `.env`. Apps and `documentdb` tools read `MONGODB_*` from the environment (and optionally `.env` in the repo root). `FIRECRAWL_API_KEY` is required only for Firecrawl-based discovery flows.

## Agent skills

Cursor agent skills for this repo live under [`.agents/skills/`](.agents/skills/). They document Nx workflows, UI patterns, and contribution conventions — not runtime dependencies of the apps.
