---
name: fonts
description: "Font loading and families for `apps/web` (DM Sans Variable, Instrument Serif via Fontsource, Tailwind v4 `@theme` tokens). USE WHEN adding/changing fonts, font weights, display/body pairing, or `@fontsource` imports. Pair with `typography` for hierarchy. Do NOT use for icon fonts (Lucide) or PDF/print-only stacks."
---

# Fonts — `apps/web`

## Current stack

| Role | Family | Source |
|------|--------|--------|
| UI + body | DM Sans Variable | `@fontsource-variable/dm-sans` in `src/styles.css` |
| Display / headings | Instrument Serif 400 | `@fontsource/instrument-serif/400.css` |

Tailwind tokens (`src/styles.css` `@theme inline`):

- `--font-sans` → `'DM Sans Variable', system-ui, sans-serif`
- `--font-display` / `--font-heading` → `'Instrument Serif', Georgia, serif`

`html` uses `font-sans`; headings pick up `font-heading` in `@layer base` and in components.

## Instructions

### Step 1: Prefer extending, not replacing

Keep the catalog pairing unless the product brief changes. New weights: add the smallest Fontsource import path, then reference in CSS — do not load full families.

### Step 2: Add a weight or style

1. Add import **after** existing font imports in `apps/web/src/styles.css`:

```css
@import '@fontsource/instrument-serif/400-italic.css';
```

2. If needed, extend `@theme inline` with a new token (e.g. `--font-mono` for code snippets only).
3. Use in components via Tailwind (`font-heading italic`) or a scoped utility in `@layer utilities`.

### Step 3: Performance

- Self-hosted Fontsource only; no Google Fonts `<link>` in `index.html`.
- Avoid duplicate imports across files — single entry via `styles.css`.
- Variable sans first; add static serif weights only when used in UI.

### Step 4: Verify build

```bash
cd apps/web && pnpm exec vite build
```

Check network tab: font files chunked as expected; no 404 on woff2.

## Troubleshooting

| Issue | Fix |
|-------|-----|
| FOUT / wrong fallback | Confirm import order before `@import './styles/themes.css'` |
| `font-heading` not serif | Ensure `--font-heading` maps to `--font-display` in `@theme` |
| Bold serif needed | Import explicit weight; Instrument Serif may not faux-bold well |