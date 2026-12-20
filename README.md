# Sandbox Directory

**Find, compare, and understand developer sandboxes** — who offers them, how they isolate workloads, and what each plan costs.

This repository is the open-source home of [Sandbox Directory](https://sandbox.directory). It replaces the earlier site: the same mission, backed by a typed catalog, APIs, and a web app you can run yourself.

> **Status:** Early development. The data model, migrations, seed data, and service shells are in place. Browse-and-compare flows in the web UI are still coming online.

## What it does

Sandbox Directory helps you evaluate sandbox and remote-compute providers without hopping between pricing pages and docs.

- **Discover** sandboxes by use case (coding agents, browsers, GPUs, dev environments, and more).
- **Compare pricing** across vendors with normalized meters, billing models, and tiered plans.
- **Read the details** that matter when you integrate: isolation approach, how you're charged (subscription vs usage), and which plans exist for each service.
- **Compare side by side** — pick any number of providers and see how they line up on the same attributes.
- **See coverage** — for a given sandbox category, which companies ship a product, and how their offerings differ.

Under the hood, companies, services, isolation tags, billing catalogs, and price sheets live in one MongoDB-compatible database (DocumentDB in production; local MongoDB via Docker). Ingestion and discovery jobs keep that catalog fresh over time.

**Reach for something else** if you only need a static markdown list. This project is for structured, queryable data — migrations, validation, workers — that powers real comparison UX.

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

The repo is an [Nx](https://nx.dev) monorepo. Go apps share modules through `go.work`.

| Project                                   | Type         | Role                                                               |
| ----------------------------------------- | ------------ | ------------------------------------------------------------------ |
| [`web`](apps/web/README.md)               | React (Vite) | Comparison UI for catalog data                                     |
| [`api`](apps/api/README.md)               | Go           | Public HTTP API over DocumentDB                                    |
| [`discovery`](apps/discovery/README.md)   | Go           | Provider discovery and Firecrawl-assisted extraction               |
| [`worker`](apps/worker/README.md)         | Go           | Background processing (catalog maintenance, ingestion follow-ups)  |
| [`webhook`](apps/webhook/README.md)       | Go           | Inbound webhook HTTP service                                       |
| [`documentdb`](libs/documentdb/README.md) | Go library   | MongoDB client, JSON migrations, billing catalog, and seed tooling |

Database docs: [migrations](libs/documentdb/migrations/README.md) · [seed](libs/documentdb/seed/README.md) · [provider fixtures](libs/documentdb/seed/fixtures/providers/README.md)

## Common Nx tasks

Use `pnpm nx` so the workspace package manager resolves the CLI (see `AGENTS.md`).

```bash
pnpm nx show projects              # list projects
pnpm nx graph                      # dependency graph
pnpm nx run <project>:<target>     # e.g. api:build, web:test
pnpm nx run-many -t build          # build all configured targets
```

## Environment

Copy [`.env.example`](.env.example) to `.env`. Apps and `documentdb` tools read `MONGODB_*` from the environment (and optionally `.env` in the repo root). Set `FIRECRAWL_API_KEY` only when you run Firecrawl-based discovery flows.

## Agent skills

Cursor agent skills for this repo live under [`.agents/skills/`](.agents/skills/). They describe Nx workflows, UI patterns, and contribution conventions — not runtime dependencies of the apps.
