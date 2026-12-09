package schema

import "apps/discovery/internal/catalog"

// EnumFromCatalog builds a string enum item schema from catalog metadata.
func EnumFromCatalog(enum catalog.StringEnum, examples ...any) Node {
	opts := []Opt{Desc(enum.Description)}
	if len(examples) > 0 {
		opts = append(opts, Examples(examples...))
	}
	return EnumStrings(enum.Values, opts...)
}

// TagSet holds reusable catalog-backed enum item schemas.
type TagSet struct {
	Isolation Node
	Pricing   Node
	Billing   Node
}

// LoadTagSet loads isolation, pricing, and billing enum item schemas from the catalog.
func LoadTagSet() (TagSet, error) {
	isolation, err := catalog.IsolationStringEnum()
	if err != nil {
		return TagSet{}, err
	}
	pricing, err := catalog.PricingModelStringEnum()
	if err != nil {
		return TagSet{}, err
	}
	billing, err := catalog.BillingDimensionStringEnum()
	if err != nil {
		return TagSet{}, err
	}
	return TagSet{
		Isolation: EnumFromCatalog(isolation, catalog.IsolationTagSchemaExamples()...),
		Pricing:   EnumFromCatalog(pricing),
		Billing:   EnumFromCatalog(billing),
	}, nil
}