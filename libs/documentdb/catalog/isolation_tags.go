package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

//go:embed isolation_tags.json
var isolationTagsJSON []byte

// IsolationTagSeed is one row from isolation_tags.json (id is isolations.slug in Mongo).
type IsolationTagSeed struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Summary          string   `json:"summary"`
	BoundaryTypes    []string `json:"boundary_types"`
	Layers           []string `json:"layers"`
	GuestKernel      bool     `json:"guest_kernel"`
	HardwareEnforced bool     `json:"hardware_enforced"`
}

type isolationTagsFile struct {
	Version int                `json:"version"`
	Tags    []IsolationTagSeed `json:"tags"`
}

var (
	isoLoadOnce  sync.Once
	isoLoadErr   error
	isoVersion   int
	isoIDs       []string
	isoByID      map[string]IsolationTagSeed
)

func loadIsolationTags() {
	isoLoadOnce.Do(func() {
		var f isolationTagsFile
		if err := json.Unmarshal(isolationTagsJSON, &f); err != nil {
			isoLoadErr = fmt.Errorf("isolation_tags.json: %w", err)
			return
		}
		isoVersion = f.Version
		isoByID = make(map[string]IsolationTagSeed, len(f.Tags))
		isoIDs = make([]string, 0, len(f.Tags))
		for _, t := range f.Tags {
			if t.ID == "" {
				isoLoadErr = fmt.Errorf("isolation_tags.json: tag missing id")
				return
			}
			isoByID[t.ID] = t
			isoIDs = append(isoIDs, t.ID)
		}
		sort.Strings(isoIDs)
	})
}

func ensureIsolationTagsLoaded() error {
	loadIsolationTags()
	return isoLoadErr
}

// IsolationTagIDs returns sorted tag ids (valid isolations.slug values).
func IsolationTagIDs() ([]string, error) {
	if err := ensureIsolationTagsLoaded(); err != nil {
		return nil, err
	}
	out := make([]string, len(isoIDs))
	copy(out, isoIDs)
	return out, nil
}

// KnownIsolationTagID reports whether id appears in isolation_tags.json.
func KnownIsolationTagID(id string) (bool, error) {
	if err := ensureIsolationTagsLoaded(); err != nil {
		return false, err
	}
	_, ok := isoByID[id]
	return ok, nil
}

// IsolationTagByID returns one catalog tag by id.
func IsolationTagByID(id string) (IsolationTagSeed, bool, error) {
	if err := ensureIsolationTagsLoaded(); err != nil {
		return IsolationTagSeed{}, false, err
	}
	t, ok := isoByID[id]
	return t, ok, nil
}

// IsolationTagSeeds returns all tags in stable id order.
func IsolationTagSeeds() ([]IsolationTagSeed, error) {
	if err := ensureIsolationTagsLoaded(); err != nil {
		return nil, err
	}
	out := make([]IsolationTagSeed, 0, len(isoIDs))
	for _, id := range isoIDs {
		out = append(out, isoByID[id])
	}
	return out, nil
}