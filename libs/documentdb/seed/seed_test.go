package seed_test

import (
	"testing"

	"libs/documentdb/seed"
)

func TestValidateProviderFixtures(t *testing.T) {
	cat, err := seed.LoadCatalogSeeds()
	if err != nil {
		t.Fatal(err)
	}
	providers, err := seed.LoadProviders()
	if err != nil {
		t.Fatal(err)
	}
	if err := seed.ValidateProviders(providers, cat); err != nil {
		t.Fatal(err)
	}
	if len(providers) != 13 {
		t.Fatalf("expected 13 service graphs from 10 provider fixture files, got %d", len(providers))
	}
}

func TestValidateCLI(t *testing.T) {
	if err := seed.Validate(); err != nil {
		t.Fatal(err)
	}
}