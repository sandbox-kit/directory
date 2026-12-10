package schema

import "apps/discovery/internal/catalog"

func pricingPlanSchema() Node {
	return NewObject().
		StringNonEmpty("plan_name", "Official plan or tier name from the pricing page").
		StringNonEmpty("price", "Published price as shown (e.g. $0, $29/month, Custom/contact sales)").
		StringNonEmpty("billing_period", "e.g. month, year, one-time, or custom").
		String("notes", "Optional extra detail; omit this property when there is nothing to add").
		Require("plan_name", "price", "billing_period").
		Build()
}

func usageRateSchema() Node {
	return NewObject().
		StringNonEmpty("resource", "Metered resource (e.g. vcpu, memory_gib, browser_session, build_minute)").
		StringNonEmpty("unit", "Billing unit (e.g. per_second, per_hour, per_1000_minutes)").
		StringNonEmpty("rate", "Human-readable rate from official pricing (include currency)").
		String("notes", "Optional qualifiers; omit this property when there is nothing to add").
		Require("resource", "unit", "rate").
		Build()
}

func pricingSchema(tags TagSet) Node {
	return NewObject().
		StringNonEmpty("summary", "Plain-language explanation of how pricing works for this provider").
		EnumTags(
			"model_tags",
			tags.Pricing,
			"Pricing mechanics for this vendor (schema enum ids)",
			catalog.PricingModelTagsSchemaExamples()...,
		).
		EnumTags(
			"billing_dimensions",
			tags.Billing,
			"Metered units when usage-based billing applies; use [] when none apply",
			catalog.BillingDimensionsSchemaExamples()...,
		).
		StringNonEmpty("idle_or_paused_behavior", "Whether compute bills when paused, stopped, or idle-warm; state unknown only if docs are silent").
		StringNonEmpty("pricing_documentation_url", "Official pricing or billing documentation URL").
		Items(
			"plans",
			pricingPlanSchema(),
			Desc("Named subscription tiers from the pricing page; use [] when the vendor has no public tier list"),
		).
		Items(
			"usage_rates",
			usageRateSchema(),
			Desc("One row per published metered rate; use [] when no unit rates are published"),
		).
		Require(
			"summary",
			"model_tags",
			"billing_dimensions",
			"idle_or_paused_behavior",
			"pricing_documentation_url",
			"plans",
			"usage_rates",
		).
		Description("How this provider charges for sandboxes (and related CI if bundled). Arrays may be empty; every array element must be fully populated (no empty strings).").
		Build()
}