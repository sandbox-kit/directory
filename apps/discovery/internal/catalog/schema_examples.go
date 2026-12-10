package catalog

// Schema examples for Firecrawl JSON Schema (representative enum combinations).
func IsolationTagSchemaExamples() []interface{} {
	return []interface{}{
		"firecracker_kvm_microvm",
		"gvisor_sentry_userspace_kernel",
		"unclassified_isolation",
	}
}

func IsolationTagsArraySchemaExamples() []interface{} {
	return []interface{}{
		[]interface{}{"firecracker_kvm_microvm", "network_policy"},
		[]interface{}{"runc_linux_namespaces_cgroups"},
	}
}

func PricingModelTagsSchemaExamples() []interface{} {
	return []interface{}{
		[]interface{}{"per_second_runtime", "subscription_plus_usage"},
		[]interface{}{"burst_max_request_actual", "included_credits"},
	}
}

func BillingDimensionsSchemaExamples() []interface{} {
	return []interface{}{
		[]interface{}{"vcpu_second", "gib_second"},
		[]interface{}{},
	}
}