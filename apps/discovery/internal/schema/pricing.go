package schema

import "apps/discovery/internal/catalog"

func pricingPlanSchema() Node {
	return NewObject().
		String("plan_name", "").
		String("price", "").
		String("billing_period", "").
		String("notes", "").
		Build()
}

func usageRateSchema() Node {
	return NewObject().
		String("resource", "").
		String("unit", "").
		String("rate", "").
		String("notes", "").
		Build()
}

func pricingSchema(tags TagSet) Node {
	return NewObject().
		String("summary", "Plain-language explanation of how pricing works for this provider").
		EnumTags(
			"model_tags",
			tags.Pricing,
			"Pricing mechanics for this vendor (schema enum ids)",
			catalog.PricingModelTagsSchemaExamples()...,
		).
		EnumTags(
			"billing_dimensions",
			tags.Billing,
			"Metered units when usage-based billing applies",
			catalog.BillingDimensionsSchemaExamples()...,
		).
		String("idle_or_paused_behavior", "Whether compute bills when paused, stopped, or idle-warm").
		String("pricing_documentation_url", "").
		Items("plans", pricingPlanSchema(), Desc("Named subscription or tier plans when the vendor offers them")).
		Items("usage_rates", usageRateSchema(), Desc("Published unit rates when available")).
		Require("summary", "model_tags").
		Description("How this provider charges for sandboxes (and related CI if bundled); structure varies by vendor").
		Build()
}