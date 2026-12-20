---
name: search-react-docs
description: "Workflow for finding correct React patterns on react.dev via WebFetch before inventing hooks or useEffect. Covers Learn vs Reference, when to fetch official docs, and problem-to-URL routing. USE WHEN unsure about useEffect, state structure, forms, URL sync, external stores, or data fetching in apps/web. Do NOT use for TanStack/Nx/Vite config unrelated to React, or when vercel-react-best-practices already answers a performance-only question."
---

# Search React Docs

**Default rule:** If the implementation choice is between “add `useEffect`” and “use a react.dev-recommended pattern,” **fetch react.dev first**—do not guess.

Also load **`react-without-unnecessary-effects`** when implementing the pattern in `apps/web`.

## How to fetch

1. Use **WebFetch** (or equivalent fetch tool) on full URLs: `https://react.dev/<path>`
2. Prefer **Learn** articles for *why* and *when*; use **Reference** for API signatures, rules of hooks, and cleanup semantics
3. Follow in-page links—React docs cross-link heavily
4. If a path 404s, open `https://react.dev/learn` or `https://react.dev/reference/react` and navigate by topic name from the tables below

## Site structure

| Section | Use for |
|---------|---------|
| **Learn** (`/learn/...`) | Mental models, state design, escape hatches, step-by-step fixes |
| **Reference — React** (`/reference/react/...`) | Hook APIs, components, directives (where relevant) |
| **Reference — React DOM** (`/reference/react-dom/...`) | DOM-only APIs (`createRoot`, hydration, form actions in DOM) |

This repo is a **Vite + React Router SPA**—treat Server Component / Server Action pages as background unless explicitly adopting those features.

## Workflow when implementing a feature

1. State the problem in one sentence (e.g. “keep filters in sync with URL”)
2. Look up the problem type in [references/react-dev-links.md](references/react-dev-links.md)
3. WebFetch the top 1–2 URLs
4. Choose the pattern that avoids unnecessary effects (see checklist in `react-without-unnecessary-effects`)
5. Implement using project conventions (`apps/web`, existing routers, UI libs)

## Quick curated links (by problem)

Detailed table with more rows: [references/react-dev-links.md](references/react-dev-links.md).

| Problem | Start here |
|---------|------------|
| “Should this be `useEffect`?” | `https://react.dev/learn/you-might-not-need-an-effect` |
| Sync with URL / shareable state | `https://react.dev/learn/sharing-state-between-components` + React Router docs for loaders/search params |
| Subscribe to external store (`window`, media query) | `https://react.dev/reference/react/useSyncExternalStore` |
| Fetch on mount / stale races | `https://react.dev/learn/synchronizing-with-effects#fetching-data-with-effects` then prefer router/cache patterns for SPA |
| Form state / controlled inputs | `https://react.dev/reference/react-dom/components/input#controlling-an-input-with-a-state-variable` |
| Reset state when id/route changes | `https://react.dev/learn/you-might-not-need-an-effect#resetting-all-state-when-a-prop-changes` |
| Effect runs too often | `https://react.dev/learn/removing-effect-dependencies` |
| State structure / redundancy | `https://react.dev/learn/choosing-the-state-structure` |
| Context perf | `https://react.dev/learn/passing-data-deeply-with-context` |
| `useEffect` API / cleanup | `https://react.dev/reference/react/useEffect` |

## When to stop reading and code

- You can name the **source of truth** (URL, one state variable, external store)
- You know **where the update runs** (event handler vs subscription effect)
- You are not mirroring the same value in two places synced by effects

## Troubleshooting

**Fetched page describes Server Components.**  
Skip to the client-equivalent Learn section or the same hook’s Reference page.

**Multiple hooks seem valid.**  
Fetch *Choosing the State Structure* and *You Might Not Need an Effect*; pick the solution with fewer synchronized states.

**Docs suggest `useEffect` for fetch.**  
Acceptable for subscriptions; in this SPA still compare router loaders and cache libraries already in the repo.