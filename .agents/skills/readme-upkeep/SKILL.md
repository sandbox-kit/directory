---
name: readme-upkeep
description: "Keeps repository README files aligned with the current codebase after structural or behavioral changes. USE WHEN adding/removing Nx apps or libs, changing path aliases, env vars, module layout, agent skills, or any edit that makes documented commands, paths, or tables wrong; before opening a PR that touches project shape; when the user asks to update or sync READMEs. Pipeline: sources of truth → patch prose (technical-writing / writing skills for tone; markdown + GFM for structure, tables, links, fences) → docs-guard guard-pass. NOT for launch rewrites (readme-optimization) or greenfield READMEs (create-readme)."
---

# README upkeep

READMEs in this repo are **routers and runbooks**, not marketing pages. Every command, path, project name, and alias must match what is on disk today.

## When to run

Run a README pass (same session as the code change when possible) when you:

- Add, rename, or remove **apps**, **libs**, or Nx **targets**
- Change **import aliases**, **folder layout**, or **public module barrels**
- Add or remove **environment variables** documented in `.env.example`
- Install or remove **agent skills** listed in the root README skills table
- Change **prerequisites** (Node/pnpm/Go/Docker versions in manifests)
- Touch code that invalidates documented behavior (API routes, health checks, seed/migrate commands)

Also run before completing a PR whose diff includes any of the above, even if the user did not ask for docs.

## Surfaces to update

| File | Keep in sync with |
|------|-------------------|
| [`README.md`](../../../README.md) | Workspace projects, quick start, env, **repo-local skills** table, links to per-app READMEs |
| [`apps/*/README.md`](../../../apps/) | That app's `project.json` targets, layout, aliases, tooling files |
| [`libs/*/README.md`](../../../libs/) | Library role, Nx targets, nested docs links (migrations, seed) |

Do not edit unrelated skill READMEs under `.agents/skills/` unless the user asked.

Nested docs (e.g. `libs/documentdb/migrations/README.md`) follow the same rules when migrations, seeds, or fixtures change.

## Workflow

Copy and track:

```
README upkeep:
- [ ] 1. Inventory claims (commands, paths, projects, env, skills)
- [ ] 2. Read sources of truth (below) — factual sync first
- [ ] 3. Large edit? Read companion writing + markdown skills (table) before patching
- [ ] 4. Patch READMEs — minimal diff; tone from writing skills; GFM from markdown table
- [ ] 5. Grep docs for stale symbols from the change
- [ ] 6. docs-guard guard-pass on touched markdown; fix findings before ship
```

### Pipeline (order matters)

1. **Factual sync** — Steps 1–2 and the checklist below. Document what exists on disk today, not what you remember.
2. **Tone and clarity** — While patching (step 4), follow the writing skills in the table. Accuracy does not excuse filler or marketing voice.
3. **Markdown shape** — Use valid GitHub Flavored Markdown: one `h1`, no skipped heading levels, parallel list items, tables with a header row, descriptive link text, and language-tagged fenced code. [`technical-writing`](../technical-writing/SKILL.md) covers headings, lists, and links in prose; read [`markdown`](../markdown/SKILL.md) when fences, tables, or diagrams must match renderer or repo skill behavior (see companion table).
4. **Accuracy guard** — After edits, load [`docs-guard`](../docs-guard/SKILL.md) and run **guard-pass** on every touched `README.md` (and any nested doc you changed). Apply its self-check; do not ship unverified symbols or samples.

**Large README edit** means any of: rewriting more than ~three sections, adding a new major section, rewriting the root skills table, changing most quick-start commands, or adding multiple new tables/diagrams/code-fence blocks. For those, **open and read** the relevant companion `SKILL.md` files in this session before you write — including [`markdown`](../markdown/SKILL.md) when GFM structure or advanced fences matter — do not only mention skill names in chat.

**Greenfield or launch** — If there is no README yet, read [`create-readme`](../create-readme/SKILL.md) first, then keep future changes on this upkeep pipeline. If the user wants a public launch or first-impression rewrite (not drift repair), use [`readme-optimization`](../readme-optimization/SKILL.md) instead of stretching this skill.

### 1. Sources of truth (read before writing)

- **Monorepo:** `package.json` (`packageManager`), `pnpm-workspace.yaml`, `nx.json`, each `apps/*/project.json` and `libs/*/project.json`
- **Go:** `go.work`, module paths under `apps/` and `libs/`
- **Web app:** `apps/web/tsconfig.app.json` (`paths`), `apps/web/vite.config.mts`, `apps/web/components.json` (shadcn aliases), actual `apps/web/src/` tree
- **Env:** `.env.example`
- **Skills:** `.agents/skills/*/SKILL.md` frontmatter `name`; root README **repo-local** table; `skills-lock.json` for CLI-installed skills only
- **Agents:** `AGENTS.md` (Nx command prefix rules must match root README)

Verify with `pnpm nx show projects` when project names are in doubt. Prefer `pnpm nx run <project>:<target>` in examples (see `AGENTS.md`).

### 2. How to write (prose and Markdown)

**Prose** — Read [`technical-writing`](../technical-writing/SKILL.md) for the default README voice in this repo (Diátaxis modes, Google developer style, Global English). Layer in:

- [`writing-clearly-and-concisely`](../writing-clearly-and-concisely/SKILL.md) — active voice, omit needless words, concrete language (read `elements-of-style.md` when editing long prose).
- [`writing-guidelines`](../writing-guidelines/SKILL.md) — when the user asks for handbook-style review: fetch the Vercel guidelines URL from that skill and audit changed files.

**Markdown (GFM)** — READMEs are GitHub-rendered markdown. Before large structural edits, skim [`create-readme`](../create-readme/SKILL.md) step 5 (GFM and GitHub admonitions where they help warnings/callouts). Default formatting rules:

- **Headings** — Sentence case; one `#` title per file; do not skip levels (`##` → `###`). Section headings should state the point (same as technical-writing).
- **Links** — Relative paths from the containing file; link text names the destination, not "click here". After edits, confirm anchors and paths (docs-guard navigation rule).
- **Tables** — Header row required; keep columns aligned with sources of truth (workspace table, skills table). Do not paste wide tables at root when a per-app README is the right home.
- **Code fences** — Always tag the language; samples must run from repo root. For copy-paste blocks that document assistant-ui chat rendering (Mermaid, KaTeX, Streamdown, highlighters), read [`markdown`](../markdown/SKILL.md) so examples match what the app actually supports.
- **Lint** — This upkeep path does not require markdownlint in CI; guard-pass plus the checklist below is the merge gate. For launch-scale rewrites, [`readme-optimization`](../readme-optimization/SKILL.md) references markdownlint-style checks in its tooling notes.

Local conventions (still apply if a writing skill is silent):

- **Tone:** Clear, present tense, second person for procedures ("From the repository root, run…"). No superlatives, no leaderboard/install-count folklore, no "simply/easily".
- **Scope:** Fix what drifted; do not restructure the whole README unless the user asked or sections are actively wrong.
- **Monorepo root:** Stays a **router** — table of projects with links; deep detail lives in per-project READMEs.
- **Skills table (root):** List skills **authored or forked in this repo** (under `.agents/skills/`, not synced only via lockfile). One row per skill; link to `SKILL.md`. Note overlapping skills in prose (see below) instead of duplicating rows.
- **Code samples:** Copy-pasteable from repo root; imports and paths must resolve.

### 3. Companion skills (when to use each)

| Skill | Read `SKILL.md` when… |
|-------|------------------------|
| [`docs-guard`](../docs-guard/SKILL.md) | **Always** after README edits in this workflow — guard-pass on touched markdown; verify symbols, samples, links |
| [`technical-writing`](../technical-writing/SKILL.md) | Default for any non-trivial prose patch; pick Diátaxis mode (how-to vs reference) before adding sections; heading and list conventions |
| [`markdown`](../markdown/SKILL.md) | Documenting the repo **`markdown`** skill or assistant-ui Markdown/Streamdown; multi-table or diagram-heavy README edits; fenced code that mirrors chat renderer behavior (highlighting, Mermaid, math) |
| [`writing-clearly-and-concisely`](../writing-clearly-and-concisely/SKILL.md) | Editing multiple paragraphs, pruning filler, or tightening procedures |
| [`writing-guidelines`](../writing-guidelines/SKILL.md) | User wants Vercel Writing Guidelines compliance on specific files |
| [`readme-optimization`](../readme-optimization/SKILL.md) | Launch, "review my README", or first-impression rewrite — **not** routine drift fixes |
| [`create-readme`](../create-readme/SKILL.md) | No README yet or full greenfield author; then hand off ongoing sync to this skill |

### 4. React skills to document (this repo)

Prefer these pairings when documenting or linking skills in README tables:

| Topic | Primary skill | Alternate (do not cite both as required) |
|-------|---------------|------------------------------------------|
| Avoid unnecessary `useEffect` in `apps/web` | `react-without-unnecessary-effects` | `react-without-use-effect` |
| Look up react.dev patterns | `search-react-docs` | `react-docs-patterns` |
| TypeScript types in React | `typescript-react-types` | `typescript-advanced-types` for advanced-only |

## Checklist (blocking before ship)

- [ ] Every `pnpm nx run …` example uses a **real** project and target from `project.json`
- [ ] Workspace table names match `nx show projects` / `project.json` `name`
- [ ] Web path aliases match `tsconfig.app.json` — currently **`@/*` → `src/*` only** (no legacy `@/components/*` unless paths exist)
- [ ] shadcn paths match `components.json` (`@/shared/ui`, `@/shared/lib`)
- [ ] Module tree in `apps/web/README.md` matches `apps/web/src/` (modules, shared, styles)
- [ ] Env vars mentioned exist in `.env.example`
- [ ] Skills linked from root README exist on disk
- [ ] No documented features, routes, or libs that were removed
- [ ] Internal relative links resolve from the file that contains them

## Anti-patterns

- **Hallucinated aliases** — e.g. `@/components/ui` when `components.json` points at `@/shared/ui`
- **Wrong project labels** — `documentdb` vs `DocumentDB`, or apps missing from the workspace table
- **Skills leaderboard copy** — install counts or "top skills" marketing in READMEs
- **Stale quick start** — migrate/seed commands that no longer exist on Nx targets
- **Duplicated monorepo encyclopedia** — long alias tables at root when `apps/web/README.md` is the right home
- **Phantom dependencies** — documenting React Router, RSC, or tools not in `apps/web/package.json`
- **Paraphrasing entire upstream docs** — link to Nx, Vite, or react.dev instead

## Also use

- [`nx-workspace`](../nx-workspace/SKILL.md) — discover projects and targets when inventorying Nx claims