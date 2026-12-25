package seed

import (
	"fmt"
)

// ValidateProviders checks fixture references against catalog slugs and isolation tags.
func ValidateProviders(providers []Provider, cat CatalogSeeds) error {
	meters := make(map[string]struct{}, len(cat.Meters))
	for _, m := range cat.Meters {
		meters[m.Slug] = struct{}{}
	}
	models := make(map[string]struct{}, len(cat.Models))
	for _, m := range cat.Models {
		models[m.Slug] = struct{}{}
	}
	isolations := make(map[string]struct{}, len(cat.Isolations))
	for _, t := range cat.Isolations {
		isolations[t.ID] = struct{}{}
	}

	for _, p := range providers {
		if err := validateProvider(p, meters, models, isolations); err != nil {
			return err
		}
	}
	return nil
}

func validateProvider(p Provider, meters, models, isolations map[string]struct{}) error {
	slug := p.companySlug()

	if len(p.Company.PricingURLs) == 0 {
		return fmt.Errorf("provider %s: pricing_urls is required", slug)
	}

	tag := p.IsolationTagID
	if tag == "" {
		return fmt.Errorf("provider %s service %s: isolation_tag_id is required", slug, p.Service.Slug)
	}
	if _, ok := isolations[tag]; !ok {
		return fmt.Errorf("provider %s: unknown isolation_tag_id %q", slug, tag)
	}

	for _, modelSlug := range p.PriceSheet.BillingModelSlugs {
		if _, ok := models[modelSlug]; !ok {
			return fmt.Errorf("provider %s: unknown billing_model %q", slug, modelSlug)
		}
	}
	for _, tier := range p.Tiers {
		for _, a := range tier.Allowances {
			if a.BillingMeterSlug == "" {
				continue
			}
			if _, ok := meters[a.BillingMeterSlug]; !ok {
				return fmt.Errorf("provider %s tier %s: unknown meter %q", slug, tier.TierSlug, a.BillingMeterSlug)
			}
		}
	}
	for _, mp := range p.MeterPrices {
		if _, ok := meters[mp.BillingMeterSlug]; !ok {
			return fmt.Errorf("provider %s: unknown meter %q", slug, mp.BillingMeterSlug)
		}
	}
	return nil
}