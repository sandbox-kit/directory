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
	if len(providers) != 10 {
		t.Fatalf("expected 10 sandbox provider fixtures, got %d", len(providers))
	}
}

func TestValidateCLI(t *testing.T) {
	if err := seed.Validate(); err != nil {
		t.Fatal(err)
	}
}