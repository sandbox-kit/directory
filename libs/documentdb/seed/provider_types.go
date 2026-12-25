package seed

// CompanyFixture is the companies collection payload in provider JSON.
type CompanyFixture struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
	WebsiteURL  string `json:"website_url"`
	DocsURL     string `json:"docs_url"`
	PricingURLs []string `json:"pricing_urls"`
	Status      string `json:"status"`
	Funding     struct {
		IsBootstrapped bool   `json:"is_bootstrapped"`
		FundingNotes   string `json:"funding_notes,omitempty"`
		Round          string `json:"round"`
	} `json:"funding"`
}

// ServiceFixture is the services collection payload in provider JSON.
type ServiceFixture struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
	DocsURL     string   `json:"docs_url"`
}

// Provider is one company → service → pricing graph (one row per service after LoadProviders).
type Provider struct {
	CompanySlug string `json:"company_slug"`
	Company     CompanyFixture `json:"company"`
	Service     ServiceFixture `json:"service"`
	PriceSheet  PriceSheetFixture `json:"price_sheet"`
	Tiers       []TierFixture     `json:"tiers"`
	MeterPrices []MeterPriceFixture `json:"meter_prices"`
	// IsolationTagID is isolation_tags.json id (isolations.slug). Required when using provider fixtures.
	IsolationTagID string `json:"isolation_tag_id"`
}

// providerFile is the on-disk shape: one company and one or more service graphs.
type providerFile struct {
	CompanySlug string           `json:"company_slug"`
	Company     CompanyFixture   `json:"company"`
	Services    []servicePricing `json:"services"`
}

// servicePricing is one entry in provider JSON services[].
type servicePricing struct {
	Service        ServiceFixture      `json:"service"`
	PriceSheet     PriceSheetFixture   `json:"price_sheet"`
	Tiers          []TierFixture       `json:"tiers"`
	MeterPrices    []MeterPriceFixture `json:"meter_prices"`
	IsolationTagID string              `json:"isolation_tag_id"`
}

// PriceSheetFixture is the active service_price_sheets payload (slug refs before insert).
type PriceSheetFixture struct {
	Currency          string   `json:"currency"`
	Summary           string   `json:"summary"`
	BillingModelSlugs []string `json:"billing_model_slugs"`
	ChargeBasis       string   `json:"charge_basis"`
	BillingCycle      string   `json:"billing_cycle,omitempty"`
	Lifecycle         struct {
		SessionStyle       string `json:"session_style"`
		ComputeWhileIdle   string `json:"compute_while_idle"`
		ComputeWhilePaused string `json:"compute_while_paused"`
		Notes              string `json:"notes,omitempty"`
	} `json:"lifecycle"`
	Credits *struct {
		AmountDisplay string `json:"amount_display"`
		Resets        string `json:"resets"`
		WhenEmpty     string `json:"when_empty"`
	} `json:"credits,omitempty"`
	Addons []struct {
		Name         string `json:"name"`
		PriceDisplay string `json:"price_display"`
		Period       string `json:"period"`
		Currency     string `json:"currency,omitempty"`
		Notes        string `json:"notes,omitempty"`
	} `json:"addons,omitempty"`
}

// TierFixture is one price_tiers row.
type TierFixture struct {
	TierSlug       string `json:"tier_slug"`
	Name           string `json:"name"`
	SortOrder      int    `json:"sort_order"`
	FeeDisplay     string `json:"fee_display"`
	FeePeriod      string `json:"fee_period"`
	IsContactSales bool   `json:"is_contact_sales"`
	Currency       string `json:"currency,omitempty"`
	Notes          string `json:"notes,omitempty"`
	Allowances     []struct {
		BillingMeterSlug string `json:"billing_meter_slug,omitempty"`
		Kind             string `json:"kind"`
		QuantityDisplay  string `json:"quantity_display"`
		Resets           string `json:"resets,omitempty"`
		IsHardLimit      bool   `json:"is_hard_limit,omitempty"`
		Notes            string `json:"notes,omitempty"`
	} `json:"allowances"`
}

// MeterPriceFixture is one meter_prices row.
type MeterPriceFixture struct {
	BillingMeterSlug string `json:"billing_meter_slug"`
	PriceTierSlug    string `json:"price_tier_slug,omitempty"`
	Variant          string `json:"variant,omitempty"`
	PriceDisplay     string `json:"price_display"`
	Unit             string `json:"unit"`
	Currency         string `json:"currency,omitempty"`
	AmountMinor      int64  `json:"amount_minor,omitempty"`
	Notes            string `json:"notes,omitempty"`
}

func (p Provider) companySlug() string {
	if p.CompanySlug != "" {
		return p.CompanySlug
	}
	return p.Company.Slug
}