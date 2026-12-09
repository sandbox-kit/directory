package schema

// String builds a JSON Schema string type.
func String(opts ...Opt) Node {
	return applyOpts(Node{"type": "string"}, opts...)
}

// Bool builds a JSON Schema boolean type.
func Bool(opts ...Opt) Node {
	return applyOpts(Node{"type": "boolean"}, opts...)
}

// EnumStrings builds a string enum schema.
func EnumStrings(values []string, opts ...Opt) Node {
	n := Node{
		"type": "string",
		"enum": append([]string(nil), values...),
	}
	return applyOpts(n, opts...)
}

// Enum builds a string enum from a typed slice (e.g. []MyTagID).
func Enum[T ~string](values []T, opts ...Opt) Node {
	ids := make([]string, len(values))
	for i, v := range values {
		ids[i] = string(v)
	}
	return EnumStrings(ids, opts...)
}

// Array builds a JSON Schema array type.
func Array(items Node, opts ...Opt) Node {
	n := Node{
		"type":  "array",
		"items": items,
	}
	return applyOpts(n, opts...)
}

// Object builds a JSON Schema object type.
func Object(properties map[string]Node, opts ...Opt) Node {
	n := Node{
		"type":       "object",
		"properties": properties,
	}
	return applyOpts(n, opts...)
}