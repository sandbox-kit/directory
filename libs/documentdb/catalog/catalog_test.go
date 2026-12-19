package catalog_test

import (
	"testing"

	"libs/documentdb/catalog"
)

func TestCatalogSeedsLoad(t *testing.T) {
	meters, err := catalog.MeterSeeds()
	if err != nil || len(meters) == 0 {
		t.Fatalf("meters: len=%d err=%v", len(meters), err)
	}
	models, err := catalog.ModelSeeds()
	if err != nil || len(models) == 0 {
		t.Fatalf("models: len=%d err=%v", len(models), err)
	}
	ok, err := catalog.KnownMeterSlug("vcpu_second")
	if err != nil || !ok {
		t.Fatalf("vcpu_second: ok=%v err=%v", ok, err)
	}
	ok, err = catalog.KnownModelSlug("subscription_plus_usage")
	if err != nil || !ok {
		t.Fatalf("subscription_plus_usage: ok=%v err=%v", ok, err)
	}
}