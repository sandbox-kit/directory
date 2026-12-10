package catalog

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

//go:embed isolation_tags.json
var isolationTagsJSON []byte

//go:embed pricing_model_tags.json
var pricingModelTagsJSON []byte

//go:embed billing_dimensions.json
var billingDimensionsJSON []byte

type IsolationTag struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Summary          string   `json:"summary"`
	BoundaryTypes    []string `json:"boundary_types"`
	Layers           []string `json:"layers"`
	GuestKernel      bool     `json:"guest_kernel"`
	HardwareEnforced bool     `json:"hardware_enforced"`
}

type isolationTagsFile struct {
	Version int            `json:"version"`
	Tags    []IsolationTag `json:"tags"`
}

type pricingTag struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

type pricingModelTagsFile struct {
	Version int          `json:"version"`
	Tags    []pricingTag `json:"tags"`
}

type billingDimension struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

type billingDimensionsFile struct {
	Version    int                `json:"version"`
	Dimensions []billingDimension `json:"dimensions"`
}

var (
	loadOnce sync.Once
	loadErr  error

	isolationTags       []IsolationTag
	isolationIDs        []string
	pricingModelTags    []pricingTag
	pricingModelIDs     []string
	billingDimensions   []billingDimension
	billingDimensionIDs []string
)

func load() {
	loadOnce.Do(func() {
		var iso isolationTagsFile
		if err := json.Unmarshal(isolationTagsJSON, &iso); err != nil {
			loadErr = errors.Join(errors.New("isolation_tags.json"), err)
			return
		}
		isolationTags = append([]IsolationTag(nil), iso.Tags...)
		isolationIDs = make([]string, 0, len(isolationTags))
		for _, t := range isolationTags {
			isolationIDs = append(isolationIDs, t.ID)
		}
		sort.Strings(isolationIDs)

		var pricing pricingModelTagsFile
		if err := json.Unmarshal(pricingModelTagsJSON, &pricing); err != nil {
			loadErr = errors.Join(errors.New("pricing_model_tags.json"), err)
			return
		}
		pricingModelTags = append([]pricingTag(nil), pricing.Tags...)
		pricingModelIDs = make([]string, 0, len(pricingModelTags))
		for _, t := range pricingModelTags {
			pricingModelIDs = append(pricingModelIDs, t.ID)
		}
		sort.Strings(pricingModelIDs)

		var billing billingDimensionsFile
		if err := json.Unmarshal(billingDimensionsJSON, &billing); err != nil {
			loadErr = errors.Join(errors.New("billing_dimensions.json"), err)
			return
		}
		billingDimensions = append([]billingDimension(nil), billing.Dimensions...)
		billingDimensionIDs = make([]string, 0, len(billingDimensions))
		for _, d := range billingDimensions {
			billingDimensionIDs = append(billingDimensionIDs, d.ID)
		}
		sort.Strings(billingDimensionIDs)
	})
}

// IsolationTagIDs returns canonical isolation tag identifiers for JSON Schema enums.
func IsolationTagIDs() ([]string, error) {
	load()
	if loadErr != nil {
		return nil, loadErr
	}
	out := make([]string, len(isolationIDs))
	copy(out, isolationIDs)
	return out, nil
}

// PricingModelTagIDs returns canonical pricing model tag identifiers.
func PricingModelTagIDs() ([]string, error) {
	load()
	if loadErr != nil {
		return nil, loadErr
	}
	out := make([]string, len(pricingModelIDs))
	copy(out, pricingModelIDs)
	return out, nil
}

// BillingDimensionIDs returns canonical billing dimension identifiers.
func BillingDimensionIDs() ([]string, error) {
	load()
	if loadErr != nil {
		return nil, loadErr
	}
	out := make([]string, len(billingDimensionIDs))
	copy(out, billingDimensionIDs)
	return out, nil
}

func enumItemDescription(intro string, lines func() []string) (string, error) {
	load()
	if loadErr != nil {
		return "", loadErr
	}
	var b strings.Builder
	b.WriteString(intro)
	b.WriteString("\n")
	for _, line := range lines() {
		b.WriteString(line)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// IsolationTagItemSchemaDescription documents each enum value for JSON Schema.
func IsolationTagItemSchemaDescription() (string, error) {
	return enumItemDescription(
		"Canonical isolation mechanism id. Pick every id that applies; use unclassified_isolation only when no other id fits.",
		func() []string {
			byID := make(map[string]IsolationTag, len(isolationTags))
			for _, t := range isolationTags {
				byID[t.ID] = t
			}
			lines := make([]string, 0, len(isolationIDs))
			for _, id := range isolationIDs {
				t := byID[id]
				lines = append(lines, fmt.Sprintf("- %s: %s", id, t.Summary))
			}
			return lines
		},
	)
}

// PricingModelTagItemSchemaDescription documents each pricing model enum value.
func PricingModelTagItemSchemaDescription() (string, error) {
	return enumItemDescription(
		"Canonical pricing mechanic id. Combine multiple when the vendor uses more than one pattern.",
		func() []string {
			byID := make(map[string]pricingTag, len(pricingModelTags))
			for _, t := range pricingModelTags {
				byID[t.ID] = t
			}
			lines := make([]string, 0, len(pricingModelIDs))
			for _, id := range pricingModelIDs {
				t := byID[id]
				lines = append(lines, fmt.Sprintf("- %s: %s", id, t.Summary))
			}
			return lines
		},
	)
}

// BillingDimensionItemSchemaDescription documents each billing dimension enum value.
func BillingDimensionItemSchemaDescription() (string, error) {
	return enumItemDescription(
		"Canonical metered unit id. Use [] when pricing is purely flat subscription with no usage meters.",
		func() []string {
			byID := make(map[string]billingDimension, len(billingDimensions))
			for _, d := range billingDimensions {
				byID[d.ID] = d
			}
			lines := make([]string, 0, len(billingDimensionIDs))
			for _, id := range billingDimensionIDs {
				d := byID[id]
				lines = append(lines, fmt.Sprintf("- %s: %s", id, d.Summary))
			}
			return lines
		},
	)
}