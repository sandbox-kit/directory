package schema

func sandboxSchema(tags TagSet) Node {
	return NewObject().
		String("name", "Sandbox or execution environment product name").
		String("purpose", "Typical use (e.g. AI agents, code interpreter, browser automation)").
		EnumTags(
			"isolation_tags",
			tags.Isolation,
			"Canonical ids only, e.g. firecracker_kvm_microvm, qemu_kvm_microvm",
		).
		String("isolation_summary", "How this vendor product maps to the chosen catalog tags").
		String("documentation_url", "").
		Require("name", "isolation_tags").
		Build()
}