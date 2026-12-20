package catalog

import "testing"

func TestIsolationTagCatalogLoads(t *testing.T) {
	ids, err := IsolationTagIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) < 10 {
		t.Fatalf("expected rich isolation catalog, got %d ids", len(ids))
	}
	ok, err := KnownIsolationTagID("firecracker_kvm_microvm")
	if err != nil || !ok {
		t.Fatalf("firecracker_kvm_microvm: ok=%v err=%v", ok, err)
	}
}