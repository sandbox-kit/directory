package server

const sandboxDiscoveryPrompt = `Find companies that directly operate sandbox environments for AI agents, hosted CI runners, or both.

WHO BELONGS IN companies[] (first-party operators only):
- The organization builds, hosts, and sells (or offers) its own execution product—sandboxes, remote code execution, browser sandboxes, or CI runners—with official docs and pricing on their own domain.
- sandboxes[] must name real products that entity runs, not third parties listed on their site.

NEVER INCLUDE (hard exclude—even if they mention sandboxes, MCP, or CI):
- Marketplaces, directories, registries, catalogs, or app stores that list other vendors (e.g. Smithery and similar MCP/server marketplaces, “awesome-*” repos, Product Hunt–style listings).
- Comparison sites, roundups, “best sandboxes” articles, affiliate lists, or benchmark pages that aggregate links without operating workloads.
- Pure indexes, documentation hubs, or communities that only link to external providers.
- Any entry whose primary business is discovery/listing of tools rather than running customer workloads on infrastructure they control.

If unsure whether an entity is operator vs directory, omit it.

RECENCY (all fields must reflect current reality):
- Use only up-to-date information from official sites (current docs, pricing, product pages, changelogs, status pages). Do not rely on old blog posts, stale roundups, cached summaries, or third-party articles when newer official sources exist.
- Prefer the vendor's live pages over archives; when sources conflict, trust the most recent official material and say so briefly in activity_notes or isolation_summary if needed.
- Do not present deprecated products, retired plans, or shut-down offerings as active. If a product was discontinued, mark is_active false and explain in activity_notes.
- Pricing, plans, and usage_rates must match what the pricing page shows now—not historical or announced-but-unreleased tiers unless clearly labeled as upcoming in activity_notes.

For each included company, gather from official sources when possible:
- Company name, short description, logo URL, website URL, and documentation URL
- Which offerings they provide: AI agent sandboxes, CI runners, or both
- For each sandbox product: name, purpose, isolation_summary, and isolation_tags (see tagging rules below).
- Isolation tagging rules:
  - Assign one tag per distinct isolation mechanism the product supports. A provider with multiple sandboxes or tiers may expose several tags across products.
  - Tags must be unique within each sandbox and within the provider-level isolation_tags list (deduplicate when merging across sandboxes).
  - Use ONLY canonical tag ids from the JSON schema enum on isolation_tags (each enum value has a one-line description in the schema). Prefer specific technology over generic labels when docs allow it—for example firecracker_kvm_microvm vs qemu_kvm_microvm vs cloud_hypervisor_kvm_microvm, not a made-up microvm label. Apply the same disambiguation elsewhere (gvisor_sentry_userspace_kernel vs gvisor_platform_kvm, kata_containers_oci vs runc_linux_namespaces_cgroups, chromium_site_per_process vs generic browser labels, aws_nitro_enclave vs other confidential compute tags).
  - When docs only give a generic claim, use unclassified_isolation and explain the gap in isolation_summary; do not invent new tag ids.
  - At provider level, set isolation_tags to the sorted unique union of every tag from that company's sandbox products (empty when provides_ai_agent_sandbox is false).
- Use security, architecture, or trust docs. Capture isolation layers they describe (compute, kernel/hypervisor, namespace/cgroup, runtime, browser/process, network, storage, hardware attestation, proprietary stacks). Do not treat any example technology list as exhaustive.
- Sandbox pricing (provider-level pricing object): document how this vendor charges from official pricing/billing pages only. Providers differ widely—examples seen in the market include: per-second compute while a sandbox runs (vCPU/core and RAM/GiB metered separately); billing on reserved capacity vs actual usage vs max(reserved, actual) per second; flat subscription plus usage; included credits (one-time or monthly); paid concurrency or seat limits; GPU, OS (Windows/macOS), persistent disk/volume/snapshot storage, egress, or API-call line items; minimum resource floors per sandbox; charges continuing for idle/container keep-warm time vs compute stopping when paused/killed; enterprise commits. Use pricing.model_tags with ONLY ids from the schema enum (combine multiple when needed). pricing.billing_dimensions uses ONLY schema enum ids; use [] when no usage meters apply. pricing.plans and pricing.usage_rates must always be present and may be []. Never use empty strings anywhere in pricing. Do not add a plan row unless plan_name, price, and billing_period are all known from the pricing page (for Enterprise/custom, price may be "Contact sales" or "Custom"). Do not add a usage_rates row unless resource, unit, and rate are each explicit; split combined prose into separate rows when possible. If rates are not published, use usage_rates: []. Put narrative only in pricing.summary, not in half-filled rows. pricing_documentation_url and idle_or_paused_behavior are required non-empty strings (say docs silent for idle behavior only when applicable).
- Whether the product is currently active (signups, docs, or changelog updated recently; not shut down or deprecated)
- Funding status: determine if the company is bootstrapped or venture/investor-funded; summarize known rounds or investors when public

Only include first-party operators that appear active today. Exclude discontinued vendors unless explicitly noting inactive status.

Search broadly across the market for operators, but never pad results with directories or marketplaces. Include pricing details even when only summarized on a pricing page.`