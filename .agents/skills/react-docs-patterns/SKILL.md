---
name: react-docs-patterns
description: "Workflow for finding correct React patterns on react.dev via WebFetch before inventing hooks or useEffect. Covers Learn vs Reference, when to fetch official docs, and problem-to-URL routing. USE WHEN unsure about useEffect, state structure, forms, URL sync, external stores, or data fetching in apps/web. Do NOT use for TanStack/Nx/Vite config unrelated to React, or when vercel-react-best-practices already answers a performance-only question."
---

# React Docs Patterns

**Default rule:** If the choice is between “add `useEffect`” and a react.dev-recommended pattern, **fetch react.dev first**—do not guess.

Also load **`react-without-use-effect`** when implementing in `apps/web`.

## How to fetch

1. Use **WebFetch** on full URLs: `https://react.dev/<path>`
2. Prefer **Learn** for *why* and *when*; **Reference** for API signatures and cleanup semantics
3. If a path 404s, open `https://react.dev/learn` and use [references/react-dev-links.md](references/react-dev-links.md)

## Workflow

1. State the problem in one sentence
2. Look up the problem type in [references/react-dev-links.md](references/react-dev-links.md)
3. WebFetch the top 1–2 URLs
4. Implement per `react-without-use-effect` checklist

## Quick curated links

| Problem | Start here |
|---------|------------|
| “Should this be `useEffect`?” | `https://react.dev/learn/you-might-not-need-an-effect` |
| Subscribe to external store | `https://react.dev/reference/react/useSyncExternalStore` |
| Reset state when id changes | `https://react.dev/learn/you-might-not-need-an-effect#resetting-all-state-when-a-prop-changes` |
| State structure | `https://react.dev/learn/choosing-the-state-structure` |

More rows: [references/react-dev-links.md](references/react-dev-links.md).