---
name: typescript-react-types
description: "TypeScript generics, utility types, and strict readonly patterns for `apps/web` (React 19 + Vite). USE WHEN defining or refactoring props, context values, hooks return types, theme/types modules, or shared unions. Covers Readonly, Partial, Pick, Omit, Record, discriminated unions, generic components, satisfies, and const type parameters. Pair with `typescript-advanced-types` for conditional/mapped-type deep dives; pair with `react-without-unnecessary-effects`—never add effects only to satisfy types."
---

# TypeScript + React types (`apps/web`)

Focused checklist for agents working under `apps/web/src`. Imports: **`@/*` only**. Prefer **`interface`/`type` in `modules/**/types`** and re-export from barrel `index.ts`.

## When to load

- Adding or changing **component props**, **context**, **hooks** return types
- Theme / shell / shared **unions** and constants
- Optional API surfaces (overrides, partial config)

Skip for pure markup/CSS unless props types change.

## Agent checklist

### 1. Immutability at boundaries

- [ ] **Props** and **context value** types: use `Readonly<{ … }>` or `readonly` on each field consumers must not mutate.
- [ ] Do **not** wrap callback props in `Readonly` if the signature is already stable; mark the **object** readonly, not function parameters.
- [ ] Export props types next to components (`LogoMarkProps`, `ThemeProviderProps`) and re-export from module barrels.

### 2. Literal unions and discriminated unions

- [ ] Define finite unions from **`as const` tuples** when possible:

```typescript
export const COLOR_MODES = ['light', 'dark'] as const;
export type ColorMode = (typeof COLOR_MODES)[number];
```

- [ ] Add a **type guard** (`isColorMode`) for runtime string checks instead of repeated `===` chains.
- [ ] For variant APIs, use a **discriminated union** (`{ kind: 'a'; … } | { kind: 'b'; … }`) and narrow on `kind`.

### 3. Utility types — use sparingly

| Utility | Use in `apps/web` when |
|---------|-------------------------|
| `Readonly<T>` | Props, context values, frozen config snapshots |
| `Partial<T>` | Optional override bags (e.g. theme partials), not core required props |
| `Required<T>` | After `Partial` for defaults merge targets |
| `Pick<T, K>` | Public subset of a larger internal type |
| `Omit<T, K>` | Props without `children` / without event handlers for wrappers |
| `Record<K, V>` | Maps keyed by union (`Record<ColorMode, string>`) |

Avoid stacking utilities without a named alias—extract `type ThemeOverride = Partial<Pick<…>>` when reused.

### 4. `satisfies` and const type parameters

- [ ] Use **`as const satisfies ReadonlyArray<ColorMode>`** (or tuple) so literals stay narrow and still check against an existing union.
- [ ] Prefer **`satisfies`** over `as` when validating object literals against a type while preserving inference.
- [ ] **Const type parameters** (`<const T extends …>`) when a generic must infer literal keys—rare in this app; use for route keys or storage keys if added.

### 5. Generic components (React 19)

```typescript
type SelectProps<T extends string> = Readonly<{
  value: T;
  options: readonly T[];
  onChange: (value: T) => void;
}>;

function Select<T extends string>(props: SelectProps<T>) { … }
```

- [ ] Constrain `T` to `string` or a union, not unbounded `T` for DOM ids.
- [ ] Prefer **one** type parameter per component unless multiple are clearly needed.

### 6. Context and hooks

- [ ] `ThemeContextValue` (and similar): **readonly fields** + stable callbacks from `useCallback`.
- [ ] `useTheme(): ThemeContextValue` — return type explicit; context created as `createContext<ThemeContextValue | null>(null)`.
- [ ] Memoized provider `value` should satisfy `ThemeContextValue` (explicit annotation or `satisfies`).

### 7. Strict props patterns

- [ ] `children?: ReactNode` only when optional; layout shells use required `children`.
- [ ] Default props in destructuring, not `defaultProps` (function components).
- [ ] No `any`; use `unknown` + guards at JSON/storage boundaries.

### 8. Verification

```bash
pnpm nx run web:typecheck
pnpm nx run web:build
```

## Anti-patterns

- `Readonly` on every nested object when only top-level props need immutability
- `Partial<Props>` as the main exported props type
- New `useEffect` to narrow types or sync derived state (see `react-without-unnecessary-effects`)
- Duplicating unions in constants and types without `typeof` / `satisfies` link

## Related skills

- [`typescript-advanced-types`](typescript-advanced-types/SKILL.md) — conditional types, mapped types, template literals (also in `skills-lock.json`)
- [`react-without-unnecessary-effects`](react-without-unnecessary-effects/SKILL.md)