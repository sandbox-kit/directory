---
name: install-agent
description: "Choose and add shadcn/Base UI components for tasks in `apps/web` (style: base-nova, Tailwind v4, `@/components/ui`). USE WHEN implementing UI that needs a new primitive (dialog, combobox, command menu, sonner, sidebar), picking between Sheet vs Drawer, or running `shadcn add`. Load `base-ui` for render-prop composition details and `shadcn-components` for token/schema audit. Do NOT guess CLI flags — use `pnpm dlx shadcn@latest add --help`."
---

# Install agent — shadcn / Base UI (`apps/web`)

Registry config: `apps/web/components.json` (`style: base-nova`, `tsx: true`, CSS entry `src/styles.css`, alias `@/components/ui`).

**Already installed** under `src/components/ui/`: `badge`, `button`, `card`, `checkbox`, `drawer`, `field`, `filter-chip`, `input`, `label`, `popover`, `scroll-area`, `select`, `separator`, `sheet`, `table`, `tabs`, `toggle`, `toggle-group`.

## Decision guide

| User need | Use | If missing |
|-----------|-----|------------|
| Modal confirm / form | `Dialog` | `pnpm dlx shadcn@latest add dialog` (from `apps/web`) |
| Side panel filters (mobile) | `Sheet` or existing `Drawer` | prefer reuse `drawer.tsx` / `sheet.tsx` |
| Dropdown with search | `Combobox` / Command | add `combobox` or `command` + see `shadcn-combobox-search` skill |
| Toast feedback | Sonner | `shadcn-toast-sonner` skill |
| Data grid / sort | `Table` (installed) or Data Table pattern | `shadcn-data-table` skill |
| Command palette | Command + Dialog | `shadcn-command-palette` skill |
| Date filter | Date Picker | `shadcn-date-picker` skill |
| App nav chrome | Sidebar | `shadcn-sidebar-navigation` skill |
| Simple on/off | `Toggle` / `Checkbox` | installed |
| Filter chips (browse) | `filter-chip` + `Popover` | project custom — do not replace with generic Badge |
| Theme / mode | `ThemeSwitcher` + `theme-context` | no shadcn add |

Base UI rule: shadcn components in this app wrap `@base-ui/react`; use the `render` prop on `Button` and similar — see `base-ui` skill and existing `button.tsx`.

## Instructions

### Step 1: Reuse before install

Search `apps/web/src/components/ui/` and feature folders. Extend props on wrappers instead of duplicating primitives.

### Step 2: Add a component (when needed)

```bash
cd apps/web
pnpm dlx shadcn@latest add <name> --dry-run
pnpm dlx shadcn@latest add <name>
```

Use `--diff` to preview changes. Never paste raw registry files from GitHub.

### Step 3: Wire imports

- Import from `@/components/ui/<name>`.
- Global styles belong in `src/styles.css`, not ad hoc CSS files.

### Step 4: Verify

```bash
pnpm exec tsc -p apps/web/tsconfig.app.json --noEmit
pnpm exec vite build
```

## Related skills

- `shadcn-ui`, `shadcn-design-tokens`, `shadcn-form-validation`
- `base-ui` for low-level primitives
- `typography`, `layouts` for page integration

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Wrong style variant | Confirm `components.json` `style` is `base-nova` |
| Path alias errors | Match `components.json` aliases; tsconfig paths in `apps/web` |
| Duplicate component | `add` may skip; use `--overwrite` only when intentional |