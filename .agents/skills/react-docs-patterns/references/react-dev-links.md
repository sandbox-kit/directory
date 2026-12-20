# react.dev links by problem type

Base URL: `https://react.dev`. Paths below are appended to the base.

## Effects and escape hatches

| Problem | Path |
|---------|------|
| Default “do I need an effect?” | `/learn/you-might-not-need-an-effect` |
| Effect dependency mistakes | `/learn/removing-effect-dependencies` |
| Synchronizing with Effects (subscriptions, fetch caveats) | `/learn/synchronizing-with-effects` |
| `useEffect` reference | `/reference/react/useEffect` |
| `useLayoutEffect` reference | `/reference/react/useLayoutEffect` |
| `useInsertionEffect` reference | `/reference/react/useInsertionEffect` |

## State and events

| Problem | Path |
|---------|------|
| State structure / duplication | `/learn/choosing-the-state-structure` |
| Updating objects/arrays in state | `/learn/updating-objects-in-state`, `/learn/updating-arrays-in-state` |
| Event handlers vs effects | `/learn/responding-to-events` |
| Reset state when prop/id changes (use `key`) | `/learn/you-might-not-need-an-effect#resetting-all-state-when-a-prop-changes` |
| Lifting state | `/learn/sharing-state-between-components` |
| Reducer for complex transitions | `/learn/extracting-state-logic-into-a-reducer` |
| Context | `/learn/passing-data-deeply-with-context` |

## External systems and browser

| Problem | Path |
|---------|------|
| Subscribe to external store | `/reference/react/useSyncExternalStore` |
| External store without tearing | `/learn/you-might-not-need-an-effect#subscribing-to-an-external-store` |
| Separating events from effects | `/learn/separating-events-from-effects` |
| Custom `document` / `window` integration | `/learn/synchronizing-with-effects` (subscriptions section) |

## Data fetching (client)

| Problem | Path |
|---------|------|
| Fetching with effects (pitfalls, cleanup) | `/learn/synchronizing-with-effects#fetching-data-with-effects` |
| Race conditions / ignore stale responses | Same section + *Removing Effect Dependencies* |
| Prefetch / user gesture driven loads | Prefer event-driven patterns in *You Might Not Need an Effect* |

For **this repo**, combine react.dev guidance with React Router data APIs and any existing cache layer in `apps/web`.

## Forms and input

| Problem | Path |
|---------|------|
| Controlled components | `/reference/react-dom/components/input#controlling-an-input-with-a-state-variable` |
| Textarea / select controlled | `/reference/react-dom/components/textarea`, `/reference/react-dom/components/select` |
| Form component (DOM) | `/reference/react-dom/components/form` |

## Performance (read after state is correct)

| Problem | Path |
|---------|------|
| `useMemo` | `/reference/react/useMemo` |
| `useCallback` | `/reference/react/useCallback` |
| `memo` | `/reference/react/memo` |
| React Compiler (awareness) | `/learn/react-compiler` |

For bundle/render performance rules in this monorepo, also see **`vercel-react-best-practices`**.

## Directory SPA–oriented combinations

| UI concern | Read first | Then |
|------------|------------|------|
| Sync filters with URL | `/learn/sharing-state-between-components` | React Router `useSearchParams` / loader docs |
| Theme / `prefers-color-scheme` | `/reference/react/useSyncExternalStore` | `/learn/you-might-not-need-an-effect` (external store) |
| Browse search / debounced input | `/learn/responding-to-events` | Avoid debounce→`setState` effect chains; debounce in handler or dedicated hook |
| Provider detail tab state | `/learn/you-might-not-need-an-effect#resetting-all-state-when-a-prop-changes` | `key` on route param change |