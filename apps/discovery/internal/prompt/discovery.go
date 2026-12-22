package prompt

func SandboxDiscovery() string {
	return `Find companies that directly operate sandbox environments for AI agents, hosted CI runners, or both.

WHO BELONGS (first-party operators only):
- The organization builds, hosts, and sells (or offers) its own execution product—sandboxes, remote code execution, browser sandboxes, or CI runners—with official docs and pricing on their own domain.
- List real products that entity runs, not third parties mentioned on their site.

NEVER INCLUDE (hard exclude—even if they mention sandboxes, MCP, or CI):
- Marketplaces, directories, registries, or app stores that list other vendors (e.g. Smithery and similar MCP/server marketplaces, “awesome-*” repos, Product Hunt–style listings).
- Comparison sites, roundups, “best sandboxes” articles, affiliate lists, or benchmark pages that aggregate links without operating workloads.
- Pure indexes, documentation hubs, or communities that only link to external providers.
- Any entity whose primary business is discovery/listing of tools rather than running customer workloads on infrastructure they control.

If unsure whether an entity is operator vs directory, omit it.

RECENCY:
- Use only up-to-date information from official sites (current docs, pricing, product pages, changelogs, status pages).
- Prefer the vendor's live pages over archives; when sources conflict, trust the most recent official material.
- Do not present deprecated products, retired plans, or shut-down offerings as active.

For each included company, gather from official sources when possible:
- Company name, short description, logo URL, website URL, and documentation URL
- Whether they provide AI agent sandboxes, CI runners, or both
- For each sandbox product: name, purpose, and how isolation is implemented (summarize from security/architecture/trust docs)
- Pricing: how they charge (subscription, usage, credits, concurrency, storage, egress, etc.) with numbers or ranges from the pricing page when published
- Whether the product is currently active
- Funding status when public (bootstrapped vs venture-backed; known rounds or investors)

Only include first-party operators that appear active today. Search broadly across the market for operators, but never pad results with directories or marketplaces.`
}