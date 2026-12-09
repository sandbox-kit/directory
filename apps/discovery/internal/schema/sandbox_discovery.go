package schema

import "sync"

var (
	sandboxDiscoveryOnce sync.Once
	sandboxDiscoveryDoc  Node
)

// SandboxDiscovery returns the cached Firecrawl JSON Schema for sandbox market discovery.
func SandboxDiscovery() map[string]any {
	sandboxDiscoveryOnce.Do(func() {
		tags, err := LoadTagSet()
		if err != nil {
			panic(err)
		}
		sandboxDiscoveryDoc = NewObject().
			Items("companies", companySchema(tags)).
			Require("companies").
			Build()
	})
	return sandboxDiscoveryDoc
}