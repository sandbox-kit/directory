package catalog

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
)

//go:embed billing_meters.json
var billingMetersJSON []byte

//go:embed billing_models.json
var billingModelsJSON []byte

// MeterSeed is one row used to upsert billing_meters (slug is stable; _id assigned on insert).
type MeterSeed struct {
	Slug        string `json:"slug"`
	LegacyID    string `json:"id,omitempty"`
	Summary     string `json:"summary"`
	DefaultUnit string `json:"default_unit"`
	Label       string `json:"label,omitempty"`
}

func (m *MeterSeed) slugKey() string {
	if m.Slug != "" {
		return m.Slug
	}
	return m.LegacyID
}

// ModelSeed is one row used to upsert billing_models.
type ModelSeed struct {
	Slug     string `json:"slug"`
	LegacyID string `json:"id,omitempty"`
	Summary  string `json:"summary"`
}

func (m *ModelSeed) slugKey() string {
	if m.Slug != "" {
		return m.Slug
	}
	return m.LegacyID
}

type metersFile struct {
	Version int         `json:"version"`
	Meters  []MeterSeed `json:"meters"`
}

type modelsFile struct {
	Version int         `json:"version"`
	Models  []ModelSeed `json:"models"`
}

var (
	loadOnce sync.Once
	loadErr  error

	meterSlugs []string
	modelSlugs []string
	meterBySlug map[string]MeterSeed
	modelBySlug map[string]ModelSeed
	Version     int
)

func load() {
	loadOnce.Do(func() {
		var meters metersFile
		if err := json.Unmarshal(billingMetersJSON, &meters); err != nil {
			loadErr = fmt.Errorf("billing_meters.json: %w", err)
			return
		}
		var models modelsFile
		if err := json.Unmarshal(billingModelsJSON, &models); err != nil {
			loadErr = fmt.Errorf("billing_models.json: %w", err)
			return
		}
		if meters.Version != models.Version {
			loadErr = errors.New("catalog version mismatch between billing_meters and billing_models")
			return
		}
		Version = meters.Version

		meterBySlug = make(map[string]MeterSeed, len(meters.Meters))
		meterSlugs = make([]string, 0, len(meters.Meters))
		for _, m := range meters.Meters {
			key := m.slugKey()
			if key == "" {
				loadErr = errors.New("billing_meters.json: meter missing slug")
				return
			}
			m.Slug = key
			meterSlugs = append(meterSlugs, key)
			meterBySlug[key] = m
		}
		sort.Strings(meterSlugs)

		modelBySlug = make(map[string]ModelSeed, len(models.Models))
		modelSlugs = make([]string, 0, len(models.Models))
		for _, m := range models.Models {
			key := m.slugKey()
			if key == "" {
				loadErr = errors.New("billing_models.json: model missing slug")
				return
			}
			m.Slug = key
			modelSlugs = append(modelSlugs, key)
			modelBySlug[key] = m
		}
		sort.Strings(modelSlugs)
	})
}

func ensureLoaded() error {
	load()
	return loadErr
}

// MeterSeeds returns seed rows for billing_meters upsert (key: slug).
func MeterSeeds() ([]MeterSeed, error) {
	if err := ensureLoaded(); err != nil {
		return nil, err
	}
	out := make([]MeterSeed, 0, len(meterSlugs))
	for _, slug := range meterSlugs {
		out = append(out, meterBySlug[slug])
	}
	return out, nil
}

// ModelSeeds returns seed rows for billing_models upsert (key: slug).
func ModelSeeds() ([]ModelSeed, error) {
	if err := ensureLoaded(); err != nil {
		return nil, err
	}
	out := make([]ModelSeed, 0, len(modelSlugs))
	for _, slug := range modelSlugs {
		out = append(out, modelBySlug[slug])
	}
	return out, nil
}

// BillingMeterSlugs returns sorted slugs from billing_meters.json (seed only).
func BillingMeterSlugs() ([]string, error) {
	if err := ensureLoaded(); err != nil {
		return nil, err
	}
	out := make([]string, len(meterSlugs))
	copy(out, meterSlugs)
	return out, nil
}

// BillingModelSlugs returns sorted slugs from billing_models.json (seed only).
func BillingModelSlugs() ([]string, error) {
	if err := ensureLoaded(); err != nil {
		return nil, err
	}
	out := make([]string, len(modelSlugs))
	copy(out, modelSlugs)
	return out, nil
}

// KnownMeterSlug reports whether slug appears in the seed file.
func KnownMeterSlug(slug string) (bool, error) {
	if err := ensureLoaded(); err != nil {
		return false, err
	}
	_, ok := meterBySlug[slug]
	return ok, nil
}

// KnownModelSlug reports whether slug appears in the seed file.
func KnownModelSlug(slug string) (bool, error) {
	if err := ensureLoaded(); err != nil {
		return false, err
	}
	_, ok := modelBySlug[slug]
	return ok, nil
}