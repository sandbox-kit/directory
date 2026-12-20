---
name: typography
description: "Typography for the Sandbox Directory web app (`apps/web`): type scale, heading/body pairing, line length, rhythm, and catalog-style copy. USE WHEN improving headlines, hero text, provider cards, detail pages, filter labels, or global type in `apps/web`. Also when the user mentions typography, text hierarchy, legibility, or editorial/catalog tone. Load with the `fonts` skill for font loading changes. Do NOT use for backend or non-UI tasks."
---

# Typography — `apps/web`

Editorial catalog typography: **Instrument Serif** for display headings (`font-heading`), **DM Sans Variable** for UI and body (`font-sans`). Tokens and base rules live in `apps/web/src/styles.css`; themes do not change font families.

## Instructions

### Step 1: Read the current system

1. Open `apps/web/src/styles.css` — `@theme inline` font tokens, `@layer base` heading/body rules, and utilities (`.text-eyebrow`, `.text-lead`, `.text-prose`).
2. Skim the target page or component for existing `font-heading`, `text-balance`, `text-pretty`, and muted copy classes.

### Step 2: Apply hierarchy

| Role | Pattern |
|------|---------|
| Page hero (h1) | `font-heading text-4xl sm:text-5xl tracking-tight text-balance` (or `text-display` utility when a single hero) |
| Section title (h2) | `font-heading text-2xl sm:text-3xl tracking-tight` |
| Card title | `font-medium` or `text-lg` on sans; reserve serif for page-level titles |
| Eyebrow / kicker | `text-eyebrow text-primary` |
| Lead paragraph | `text-lead text-muted-foreground text-pretty max-w-2xl` |
| Dense UI / meta | `text-sm` with default body line-height; labels use `text-eyebrow` only when they are section labels, not form labels |
| Detail body | Wrap long copy in `text-prose` for comfortable measure |

Keep one display face per screen: hero + major section titles use serif; navigation, buttons, tables, and badges stay sans.

### Step 3: Measure and rhythm

- Hero and marketing blocks: `max-w-3xl` center or `max-w-2xl` for lead only; avoid full-width paragraphs above `prose` width.
- Vertical rhythm: `mt-3` / `mt-4` between title → lead → actions; `gap-3` inside cards.
- Use `tabular-nums` for ranks, prices, and counts (see provider cards).

### Step 4: Accessibility

- Do not go below `text-xs` for meaningful content.
- Prefer `text-muted-foreground` over lowering opacity on body text.
- Headings keep logical order (one h1 per route).

### Step 5: Verify

From repo root:

```bash
pnpm exec tsc -p apps/web/tsconfig.app.json --noEmit
```

Visually check light/dark and at least two `data-theme` values on `<html>`.

## Examples

**Hero block (browse):**

```tsx
<p className="text-eyebrow text-primary">42 catalogued providers</p>
<h1 className="mt-3 font-heading text-4xl tracking-tight text-balance sm:text-5xl">
  Discover sandboxes and runner platforms
</h1>
<p className="text-lead mx-auto mt-4 max-w-2xl text-pretty text-muted-foreground">
  Filter by isolation, billing, and use case — static preview data.
</p>
```

**Card section label:**

```tsx
<p className="text-eyebrow text-muted-foreground">Billing</p>
```

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Headings look like body font | Add `font-heading` on h1–h3; check `html` has `font-sans` only on root, not on headings |
| Hero feels cramped | Increase `tracking-tight` only on large serif; use `text-pretty` on subcopy |
| Theme breaks contrast | Adjust `muted-foreground` in `themes.css`, not font family |