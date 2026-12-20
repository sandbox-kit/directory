# web

React 19 front end (Vite, Nx-inferred targets) for **Sandbox Directory**. React Router handles navigation.

The app will surface the comparison experience: browsing sandboxes, opening provider and service detail (isolation, charging model, subscription vs usage, plans), and multi-select comparisons fed by the `api` service.

## Run

From the repository root:

```bash
pnpm nx run web:dev
```

Nx targets (verified via `pnpm nx show project web`):

```bash
pnpm nx run web:build
pnpm nx run web:serve          # vite serve
pnpm nx run web:dev
pnpm nx run web:preview
pnpm nx run web:test
pnpm nx run web:test-ci
pnpm nx run web:lint
pnpm nx run web:typecheck
```

Install workspace dependencies for this app if needed:

```bash
pnpm nx run web:install
```

## Package

NPM name: `@directory/web` (`apps/web/package.json`). Dependencies are hoisted via the root `pnpm` workspace.

## Source layout

- `src/main.tsx` — bootstrap
- `src/app/app.tsx` — root component and routes
- `vite.config.mts` — Vite + Nx project graph

The UI is still a starter shell; catalog endpoints on `api` will drive the browse and compare views as they land.
