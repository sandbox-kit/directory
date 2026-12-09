package schema

import "apps/discovery/internal/catalog"

func companySchema(tags TagSet) Node {
	return NewObject().
		String("name", "Company or product brand name").
		String("description", "What the company offers relevant to sandboxes and/or CI").
		String("logo_url", "URL to company or product logo image").
		String("website_url", "").
		String("documentation_url", "Official docs or developer documentation URL").
		Bool("provides_ai_agent_sandbox", "").
		Bool("provides_ci_runners", "").
		EnumTags(
			"isolation_tags",
			tags.Isolation,
			"Sorted unique union of all sandboxes[].isolation_tags",
			catalog.IsolationTagsArraySchemaExamples()...,
		).
		Items(
			"sandboxes",
			sandboxSchema(tags),
			Desc("Sandbox products for agents or untrusted code; empty when provides_ai_agent_sandbox is false"),
		).
		Bool("is_active", "Product appears maintained and available to new customers").
		String("activity_notes", "Evidence for active vs inactive (e.g. recent changelog, live pricing)").
		Bool("is_bootstrapped", "True when primarily self-funded without institutional venture capital").
		String("funding_notes", "Funding stage, investors, or bootstrap indicators from public sources").
		Field("pricing", pricingSchema(tags)).
		Require(
			"name",
			"provides_ai_agent_sandbox",
			"provides_ci_runners",
			"isolation_tags",
			"pricing",
			"is_active",
			"is_bootstrapped",
		).
		Build()
}