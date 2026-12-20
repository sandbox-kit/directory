# web

Minimal React 19 front end (Vite, Nx-inferred targets).

## Run

From the repository root:

```bash
pnpm nx run web:dev
```

Common targets:

```bash
pnpm nx run web:build
pnpm nx run web:dev
pnpm nx run web:typecheck
pnpm nx run web:lint
```

Install app workspace dependencies if needed:

```bash
pnpm nx run web:install
```

## Source layout

Product code lives under **modules** (feature/entity folders), not a flat `src/components/`.

```
src/
  app/              # Thin root composition and bootstrap wiring
  main.tsx          # Vite entry
  modules/
    <feature>/      # e.g. theme, shell
      components/
      context/
      hooks/
      lib/          # Pure helpers and constants
      types/
      index.ts      # Public module API (optional barrel)
  shared/
    lib/            # Cross-cutting utilities (e.g. cn for shadcn)
    ui/             # shadcn/ui primitives (CLI targets this via components.json)
  styles/           # Global CSS and theme tokens
```

- Add new features as new folders under `modules/`, scoped by concern inside each module.
- Keep React state/effects minimal: derive during render and handle side effects in event handlers where possible (see repo skills on effects).

## Import path aliases and barrels

Single alias in `tsconfig.app.json` and `vite.config.mts`: **`@/*`** → `src/*`.

Examples: `@/app`, `@/modules/theme`, `@/modules/theme/hooks`, `@/modules/shell`, `@/shared/lib`, `@/styles.css`.

Each feature folder has an `index.ts` barrel for its public API; subfolders (`components/`, `hooks/`, `lib/`, `context/`, `types/`) export through their own `index.ts` when they hold multiple files.

- **Across modules:** `@/modules/theme`, `@/modules/shell` (barrel exports).
- **Inside a module:** `@/modules/<feature>/...` or same-folder relatives; avoid importing the module root barrel from files that barrel re-exports (cycles).
- **`ThemeContext`** is internal — import `@/modules/theme/context/theme-context`, not the public barrel.

shadcn/ui CLI paths in `components.json` use `@/shared/ui` and `@/shared/lib`.

## Tooling

- `vite.config.mts` — Vite + Nx project graph
- `components.json` — shadcn/ui configuration (add components with the CLI)