<!-- nx configuration start-->
<!-- Leave the start & end comments to automatically receive updates. -->

# General Guidelines for working with Nx

- For navigating/exploring the workspace, invoke the `nx-workspace` skill first - it has patterns for querying projects, targets, and dependencies
- When running tasks (for example build, lint, test, e2e, etc.), always prefer running the task through `nx` (i.e. `nx run`, `nx run-many`, `nx affected`) instead of using the underlying tooling directly
- Prefix nx commands with the workspace's package manager (e.g., `pnpm nx build`, `npm exec nx test`) - avoids using globally installed CLI
- You have access to the Nx MCP server and its tools, use them to help the user
- For Nx plugin best practices, check `node_modules/@nx/<plugin>/PLUGIN.md`. Not all plugins have this file - proceed without it if unavailable.
- NEVER guess CLI flags - always check nx_docs or `--help` first when unsure

## Scaffolding & Generators

- For scaffolding tasks (creating apps, libs, project structure, setup), ALWAYS invoke the `nx-generate` skill FIRST before exploring or calling MCP tools

## When to use nx_docs

- USE for: advanced config options, unfamiliar flags, migration guides, plugin configuration, edge cases
- DON'T USE for: basic generator syntax (`nx g @nx/react:app`), standard commands, things you already know
- The `nx-generate` skill handles generator discovery internally - don't call nx_docs just to look up generator syntax


<!-- nx configuration end-->

## Agent skills

Project skills live in `.agents/skills/<name>/SKILL.md`. Before starting a task, find the matching group below and read the `SKILL.md` of the one to three skills that fit best. Many skills overlap, so do not read a whole group. Where a group says "start with", read that skill first.

### Nx workspace and CI

- Explore projects and targets: start with `nx-workspace`
- Run tasks: `nx-run-tasks`
- Scaffold apps and libs: `nx-generate`
- Add plugins, import repos, link packages: `nx-plugins`, `nx-import`, `link-workspace-packages`
- CI status, failures, cache misses, Nx Cloud data: `monitor-ci`, `nx-cloud-ci-failure-review`, `nx-cloud-cache-investigator`, `nx-cloud-api`

### Terraform and AWS

- Write or review Terraform: start with `terraform-skill` and `terraform-style-guide`
- Tests, policies, modules, importing existing resources: `terraform-test`, `terraform-policy`, `refactor-module`, `terraform-search-import`
- AWS: `aws-iam` (roles and policies), `aws-security` (choosing security services), `aws-well-architected-review` (architecture reviews), `amazon-documentdb` (only while DocumentDB is still in use)
- Load balancers, Fargate and ECR in Terraform: `tf-best-practices`. Follow `references/security-posture-rules.md` when writing, then run `scripts/validate-terraform-policy.py <terraform-dir>`. Ignore its migration workflow.
- ECS, Fargate and ECR behavior and troubleshooting: `aws-containers`
- Amplify hosting for `apps/web`: `aws-amplify`. It uses the AWS CLI, so take the hosting guidance but define resources in Terraform.

### Serverless and MongoDB Atlas

These skills often show AWS CLI, SAM or CloudFormation. Take the guidance but define resources in Terraform.

- Lambda functions and event sources: start with `aws-serverless`. Lambda timeouts: `debugging-lambda-timeouts`
- API Gateway design, auth, limits and errors: start with `api-gateway`
- Lambda proxy integration and stages: `connecting-lambda-to-api-gateway`, `creating-api-gateway-stage`
- SNS topics, fan-out and dead-letter queues: `aws-messaging-and-streaming`. SNS filter policies: `aws-serverless` (`references/event-sources.md`)
- MongoDB Atlas setup and general MongoDB questions: start with `mongodb`
- MongoDB client and connection pool settings, including in Lambda: `mongodb-connection`
- Data models and slow queries: `mongodb-schema-design`, `mongodb-query-optimizer`

### Docker images

- Any Dockerfile or base image: start with `google-distroless`. Google Distroless is the only allowed runtime image, and this rule overrides every other skill.
- Go build flags and static binaries: `go-containers`
- Dockerfile structure, build caching, `.dockerignore` and digest pinning: `docker-pro`. Ignore its Chainguard and Docker Hardened base images.

### `apps/web` conventions

These are written for this repo, so prefer them over the general UI skills.

- Page and shell structure: `layouts`
- Type scale, headings and catalog copy: `typography`
- Font loading and tokens: `fonts`
- Choose or add a UI component: `install-agent`
- Props, context and shared types: `typescript-react-types`

### React and TypeScript

- Avoid unneeded effects: start with `react-without-unnecessary-effects` (`react-without-use-effect` is a similar alternate)
- Check react.dev before guessing: start with `search-react-docs` (`react-docs-patterns` is a similar alternate)
- Performance: `vercel-react-best-practices`
- Component APIs and composition: `vercel-composition-patterns`, `building-components`, `web-component-design`
- View transitions: `vercel-react-view-transitions`
- Complex types: `typescript-advanced-types`

### shadcn, Base UI and Tailwind

- shadcn components: start with `shadcn`; general patterns in `shadcn-ui`, `shadcn-components`
- Unstyled primitives: `base-ui`
- Specific components: `shadcn-combobox-search`, `shadcn-command-palette`, `shadcn-data-table`, `shadcn-date-picker`, `shadcn-dialog-modal`, `shadcn-form-validation`, `shadcn-sheet-drawer`, `shadcn-sidebar-navigation`, `shadcn-toast-sonner`
- Themes and tokens: `shadcn-dark-mode`, `shadcn-design-tokens`, `tailwind-v4-theme`
- Tailwind and design systems: `tailwind-css`, `tailwind-design-system`, `tailwind-shadcn-design-system`

### UI design and UX

- Build or redesign UI: start with `frontend-design`; also `design-taste-frontend`, `frontend-ui-engineering`, `impeccable`, `ui-ux-pro-max`
- Work that spans several design concerns: `dembrandt`
- Polish and avoid generic AI-looking UI: `no-ai-design-slop`, `anti-ui-slop`, `ui-taste`
- Review UI and usability: `web-design-guidelines`, `ux-antipatterns`, `nielsen-usability-heuristics`
- Accessibility: `accessibility`, `better-accessibility`
- Responsive layouts: `responsive-design`, `responsive-paradigms`
- Color palettes: `algorithmic-color-palette`
- Anthropic's own brand styling, not this project's: `brand-guidelines`

### Code quality

- Review changed code before it ships: `clean-code-guard`
- Keep changes within the request: `anti-over-engineering`
- Scan for anti-patterns with ast-grep: `code-antipatterns`

### Docs and writing

- Keep READMEs in sync with the repo: start with `readme-upkeep`
- Create or improve a README: `create-readme`, `readme-optimization`
- Fact-check docs: `docs-guard`
- Technical docs, specs and proposals: `technical-writing`, `doc-coauthoring`
- Edit and review prose: `writing-clearly-and-concisely`, `writing-guidelines`, `no-ai-slop`
- Document the folder structure: `folder-structure-blueprint-generator`
- Render markdown in assistant-ui chat messages: `markdown`

### Agents and skills

- Find or install skills: `find-skills`
- Write or fix a skill: `skill-best-practices`
- Use Claude Code effectively: `cc-best-practices`
