---
name: react-without-unnecessary-effects
description: "Guides React 19 patterns for apps/web (Vite + React Router SPA) to avoid redundant useEffect: derive during render, event handlers, keys to reset state, useMemo only when profiling shows need, and client-appropriate data fetching per react.dev. USE WHEN adding or refactoring state, hooks, filters, theme, URL/search params, subscriptions, or fetch-on-mount logic. Do NOT use for Next.js/RSC-only guidance or pure CSS/layout work—load layouts or vercel-react-best-practices instead."
---

# React Without Unnecessary Effects

Official baseline: [You Might Not Need an Effect](https://react.dev/learn/you-might-not-need-an-effect). This repo is a **client SPA** (no Server Components); RSC-specific APIs do not apply, but the mental model does.

Pair with **`search-react-docs`** when unsure which react.dev page applies—fetch docs instead of guessing hooks.

## Stack context

- **React 19** in `apps/web`, bundled with **Vite**
- Routing and URL state via **React Router**
- Prefer existing data/UI libraries in the repo before introducing new fetch abstractions

## Decision checklist (run before writing `useEffect`)

Answer in order; stop at the first matching alternative:

1. **Is this computed from props/state?** → Calculate **during render** (variables, `filter`/`map`, small helpers). No effect.
2. **Did a user or browser event cause it?** → Put logic in an **event handler** (`onClick`, `onChange`, form `onSubmit`).
3. **Should state reset when inputs identity changes?** → Pass a different **`key`** on the child (or remount boundary), not an effect that copies props into state.
4. **Two pieces of state must stay in sync?** → Prefer **one source of truth** (often URL search params, one `useState`, or a reducer)—not two states synced by effects.
5. **Expensive pure derivation?** → Try plain render first; add **`useMemo`** only if measurement shows a problem—not an effect that writes state.
6. **External system outside React?** (DOM widget, `window`, timer, network listener, non-React store) → **`useEffect` or `useLayoutEffect`** (or **`useSyncExternalStore`** for subscribe/getSnapshot stores) is appropriate.
7. **Fetching data?** → For SPA: prefer **router loaders**, **event-driven fetch**, or an established **cache library** pattern already in the project—not a default “fetch on mount” effect unless docs justify it.

If none of the alternatives fit, write a narrow effect with correct deps and cleanup.

## When to use `useEffect`

- **Subscribe / unsubscribe** to browser APIs, media queries, websockets, or third-party imperatives
- **Integrate non-React libraries** that need mount/unmount (charts, maps, legacy widgets)
- **Side effects tied to display** that are not event-driven (e.g. document title when derived from route—still consider router APIs first)
- **Logging / analytics** that must run after paint and are not tied to a single user gesture (keep deps honest)

## When not to use `useEffect`

| Anti-pattern | Do instead |
|--------------|------------|
| `useEffect(() => setFiltered(items.filter(...)), [items, query])` | `const filtered = useMemo(...)` or inline derive in render |
| `useEffect(() => setX(prop), [prop])` | Render from `prop`, or `key={prop}` to reset local UI state |
| `useEffect` updating state B when A changes, plus another effect updating A when B changes | Single state, reducer, or URL as source of truth |
| `useEffect(() => fetch(...), [])` on every screen | Loader, user-triggered fetch, or shared cache—see react.dev *Removing Effect Dependencies* |
| `useEffect` to pass data from parent to child callback ref hacks | Props, composition, or lifted state |

## SPA data fetching (client apps)

Server Components patterns on react.dev do not apply here. Prefer, in order:

1. **User intent** — search/filter/submit triggers fetch in the handler
2. **Route transition** — React Router loader/`clientLoader` (if used in this codebase) or route-level data modules
3. **Shared cache** — project-standard SWR/React Query/etc. if already present
4. **`useEffect` fetch** — only when the effect models a true external subscription (e.g. live poll) and dependencies are explicit

Always handle **abort/stale responses** (AbortController or cache library) when fetching from effects or handlers.

## Directory UI mappings (patterns only)

Illustrative—not prescriptive product APIs.

### Filters + results

- **Source of truth**: URL search params or a single in-memory filter state updated in **handlers**
- **Avoid**: `useEffect` that reads URL → `setState`, paired with `useEffect` that writes `state` → URL (feedback loop)
- **Prefer**: `useSearchParams` (or equivalent) updated inside `onChange` / “Apply” handlers; derive `filteredProviders` in render from `providers` + param object

### Theme (light / dark / system)

- **Avoid**: effect that reads `localStorage` then `setTheme` on every mount **and** a second effect that writes on every theme change without guarding initial sync
- **Prefer**: initialize from `matchMedia` / storage once via lazy `useState` initializer, **`useSyncExternalStore`** for `prefers-color-scheme`, or existing theme context patterns; apply class on `document.documentElement` in one well-scoped effect if imperative DOM is required

### URL sync (shareable browse state)

- **Prefer**: update params in the same handler that updates UI intent
- **Avoid**: mirroring the same value in React state and URL with cross-effects—pick one authority or derive one from the other during render

### Resetting UI when route or provider id changes

- **Prefer**: `key={providerId}` on tab panels or heavy subtrees instead of effects clearing multiple `useState` fields

## Related react.dev Learn pages

| Topic | Path |
|-------|------|
| Core article | `/learn/you-might-not-need-an-effect` |
| Derived state | `/learn/choosing-the-state-structure` |
| Sharing state | `/learn/sharing-state-between-components` |
| Effect deps | `/learn/removing-effect-dependencies` |
| External stores | `/learn/you-might-not-need-an-effect#subscribing-to-an-external-store` |
| `useEffect` reference | `/reference/react/useEffect` |
| `useSyncExternalStore` | `/reference/react/useSyncExternalStore` |

Full URL: `https://react.dev` + path.

## Review checklist (before opening PR)

- [ ] No new effect that only sets state from props/state without external system involvement
- [ ] Event paths use handlers, not “watch state then act” effects
- [ ] URL/filter/theme changes have a single source of truth
- [ ] Fetch logic has stale/abort handling if async
- [ ] Deps array matches what the effect reads; cleanup returned when subscribing

## Troubleshooting

**“I need an effect because the child must run once on mount.”**  
Usually: initializer, `key`, or parent passes a callback ref only for imperatives—re-read the checklist.

**“Parent and child both need the same value.”**  
Lift state or use router/URL—not effects copying props downward.

**Lint wants exhaustive deps but effect re-fires too often.**  
Restructure per *Removing Effect Dependencies*; do not silence without fixing causality.