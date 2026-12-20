---
name: react-without-use-effect
description: "Guides React 19 patterns for apps/web (Vite SPA) to avoid redundant useEffect: derive during render, event handlers, keys to reset state, useMemo only when profiling shows need, and client-appropriate data fetching per react.dev. USE WHEN adding or refactoring state, hooks, filters, theme, URL/search params, subscriptions, or fetch-on-mount logic. Do NOT use for Next.js/RSC-only guidance or pure CSS/layout work—load layouts or vercel-react-best-practices instead."
---

# React Without `useEffect`

Official baseline: [You Might Not Need an Effect](https://react.dev/learn/you-might-not-need-an-effect). This repo is a **client SPA** (no Server Components); RSC-specific APIs do not apply, but the mental model does.

Pair with **`react-docs-patterns`** when unsure which react.dev page applies—fetch docs instead of guessing hooks.

## Stack context

- **React 19** in `apps/web`, bundled with **Vite**
- Prefer existing data/UI libraries in the repo before introducing new fetch abstractions

## Decision checklist (run before writing `useEffect`)

Answer in order; stop at the first matching alternative:

1. **Is this computed from props/state?** → Calculate **during render**. No effect.
2. **Did a user or browser event cause it?** → Put logic in an **event handler**.
3. **Should state reset when inputs identity changes?** → Pass a different **`key`** on the child, not an effect that copies props into state.
4. **Two pieces of state must stay in sync?** → **One source of truth**—not two states synced by effects.
5. **Expensive pure derivation?** → Plain render first; **`useMemo`** only if measurement shows a problem.
6. **External system outside React?** → **`useEffect`**, **`useLayoutEffect`**, or **`useSyncExternalStore`** as appropriate.
7. **Fetching data?** → Event-driven fetch, route loaders, or project cache—not default “fetch on mount” effects.

## Theme (light / dark)

- `index.html` bootstraps `sandbox-directory.color-mode` before paint
- **Prefer**: lazy `useState(readStoredMode)` + update `document.documentElement` and `localStorage` in **`setColorMode` / toggle handlers** (see `apps/web/src/context/theme-context.tsx`)
- **Avoid**: paired effects that read storage on mount and write on every state change

## Related react.dev Learn pages

| Topic | Path |
|-------|------|
| Core article | `/learn/you-might-not-need-an-effect` |
| Derived state | `/learn/choosing-the-state-structure` |
| Effect deps | `/learn/removing-effect-dependencies` |
| `useSyncExternalStore` | `/reference/react/useSyncExternalStore` |

Full URL: `https://react.dev` + path.