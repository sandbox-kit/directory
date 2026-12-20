---
name: layouts
description: "Page and shell layout patterns for `apps/web`: SiteShell, header, browse hero, filter panel, results grid, provider detail, max-width containers, and sticky chrome. USE WHEN structuring new routes, adjusting spacing, grids, or responsive breakpoints in the directory UI. Not for Nx project layout or API service structure."
---

# Layouts — `apps/web`

## Shell

- **`SiteShell`** (`components/layout/site-shell.tsx`): `min-h-dvh`, skip link, `SiteHeader`, `main#main-content`, footer. No persistent bottom bars unless product adds new global actions.
- **`SiteHeader`**: sticky `z-40`, `max-w-7xl` inner, logo + primary nav + `ThemeSwitcher`.

## Width tokens

| Token | Usage |
|-------|--------|
| `max-w-7xl` | Header, footer |
| `max-w-6xl` | Browse hero, results grid |
| `max-w-5xl` | Provider detail |
| `max-w-4xl` | Filter card on browse |
| `max-w-3xl` | Centered hero copy, not-found |

Horizontal padding: `px-4 sm:px-6 lg:px-8` on page sections.

## Browse page pattern (`pages/home-page.tsx`)

1. **Atmosphere**: full-width gradient + optional `surface-grid` (absolute, `pointer-events-none`).
2. **Hero**: centered `max-w-3xl`, then filter section in `rounded-2xl border bg-card/80` at `max-w-4xl`.
3. **Results**: `ul` grid `gap-4 sm:grid-cols-2`; empty state dashed border card.

## Provider detail

- Back link flush left (`-ml-2`).
- Header: logo + title block, badges row, action buttons.
- Content: `Tabs` with `TabsList` scroll on small screens; cards inside tab panels.

## Responsive rules

- Prefer single column → two-column cards at `sm:`.
- Filter popovers/sheets: keep touch targets ≥ 44px; use `ScrollArea` inside popovers for long lists.
- Do not nest multiple `sticky` elements without testing header overlap.

## Instructions

1. Match an existing page’s padding and `max-w-*` before inventing new widths.
2. Put decorative backgrounds **outside** the content `max-w` wrapper (sibling absolutes).
3. After layout edits, run `pnpm exec tsc -p apps/web/tsconfig.app.json --noEmit`.

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Content under sticky header | Add top padding on main if introducing in-page anchors |
| Grid uneven card heights | Parent `Card` uses `flex h-full flex-col`; footer `mt-auto` pattern on cards |