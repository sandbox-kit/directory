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
| [`discovery`](apps/discovery/README.md)   | Go           | Health HTTP + Firecrawl client/prompt (no public routes yet)       |
| [`worker`](apps/worker/README.md)         | Go           | Background processing (catalog maintenance, ingestion follow-ups)  |
| [`webhook`](apps/webhook/README.md)       | Go           | Inbound webhook HTTP service                                       |
| [`documentdb`](libs/documentdb/README.md) | Go library   | MongoDB client, JSON migrations, billing catalog, and seed tooling |

Infrastructure: [Terraform for AWS](infra/README.md)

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

Copy [`.env.example`](.env.example) to `.env`. Apps and `documentdb` tools read `MONGODB_*` from the environment (and optionally `.env` in the repo root). Set `FIRECRAWL_API_KEY` when you use the discovery Firecrawl client.

## Agent skills

Cursor agent skills for this repo live under [`.agents/skills/`](.agents/skills/). They describe Nx workflows, UI patterns, and contribution conventions — not runtime dependencies of the apps.

**Repo-local skills** (authored in this workspace, not synced via `skills-lock.json`):

| Skill                                                                                            | When to load                                                                                                                                                 |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [`typography`](.agents/skills/typography/SKILL.md)                                               | Headlines, hierarchy, and catalog copy in `apps/web`                                                                                                         |
| [`fonts`](.agents/skills/fonts/SKILL.md)                                                         | Fontsource imports and DM Sans / Instrument Serif tokens                                                                                                     |
| [`layouts`](.agents/skills/layouts/SKILL.md)                                                     | Shell, browse grid, detail page layout patterns                                                                                                              |
| [`install-agent`](.agents/skills/install-agent/SKILL.md)                                         | Picking or adding shadcn / Base UI components for `apps/web`                                                                                                 |
| [`nx-workspace`](.agents/skills/nx-workspace/SKILL.md)                                           | Exploring Nx projects, targets, and dependencies                                                                                                             |
| [`link-workspace-packages`](.agents/skills/link-workspace-packages/SKILL.md)                     | Wiring monorepo package dependencies                                                                                                                         |
| [`react-without-unnecessary-effects`](.agents/skills/react-without-unnecessary-effects/SKILL.md) | Derive state and handlers instead of redundant `useEffect` in `apps/web`                                                                                     |
| [`typescript-react-types`](.agents/skills/typescript-react-types/SKILL.md)                       | Generics, utility types, readonly props/context patterns in `apps/web`                                                                                       |
| [`search-react-docs`](.agents/skills/search-react-docs/SKILL.md)                                 | WebFetch react.dev for hooks/state patterns before guessing                                                                                                  |
| [`readme-upkeep`](.agents/skills/readme-upkeep/SKILL.md)                                         | Sync READMEs with Nx layout, env, web aliases, and skills; pair with **docs-guard**, **technical-writing**, and **markdown** for verification, tone, and GFM |
| [`docs-guard`](.agents/skills/docs-guard/SKILL.md)                                               | Fact-check docs and code samples against the repo before shipping                                                                                            |
| [`google-distroless`](.agents/skills/google-distroless/SKILL.md)                                 | Any Dockerfile or base image; Google Distroless is the only allowed runtime image                                                                            |

**React effects / docs (overlap):** prefer [`react-without-unnecessary-effects`](.agents/skills/react-without-unnecessary-effects/SKILL.md) with [`search-react-docs`](.agents/skills/search-react-docs/SKILL.md). [`react-without-use-effect`](.agents/skills/react-without-use-effect/SKILL.md) and [`react-docs-patterns`](.agents/skills/react-docs-patterns/SKILL.md) are shorter alternates — do not treat all four as required reading.

External skills installed with the `skills` CLI are recorded in [`skills-lock.json`](skills-lock.json). A Cursor rule [`.cursor/rules/readme-upkeep.mdc`](.cursor/rules/readme-upkeep.mdc) reminds agents to run **`readme-upkeep`** when changes can stale READMEs.
