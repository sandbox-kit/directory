package migrator

import "testing"

func TestStateString(t *testing.T) {
	t.Parallel()

	if got := (State{Applied: false}).String(); got != "version: none" {
		t.Fatalf("got %q", got)
	}
	if got := (State{Applied: true, Revision: 1, Dirty: true}).String(); got != "version: 1 dirty: true" {
		t.Fatalf("got %q", got)
	}
}
