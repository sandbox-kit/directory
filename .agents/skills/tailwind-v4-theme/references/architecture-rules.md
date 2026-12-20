# Extended Architecture Rules (`tailwind-v4-theme`)

Workspace-specific imports (`versionMatchedImports`), path aliases (`schemaBindings`), and severity-ranked rules (`frameworkRules`) for `tailwind-v4-theme` are generated dynamically from the active project root:

```bash
node .agents/skills/tailwind-v4-theme/scripts/audit-tokens.mjs --json
```

| Rule ID | Priority | Scope |
|---|---|---|
| `core-boundary-validation` | `CRITICAL` | Validate external inputs at module boundaries using `versionMatchedImports` |
| `core-bounded-async` | `CRITICAL` | Enforce explicit `AbortSignal.timeout` budgets and parallel reads |
| `ts-compiler-strictness` | `HIGH` | Maintain `strict` and `noUncheckedIndexedAccess` invariants from `detectedStack` |
