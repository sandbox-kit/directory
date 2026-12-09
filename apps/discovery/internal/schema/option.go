package schema

// Opt configures a JSON Schema node.
type Opt func(Node)

// Desc sets the description field when non-empty.
func Desc(description string) Opt {
	return func(n Node) {
		if description != "" {
			n["description"] = description
		}
	}
}

// Examples sets the examples field when non-empty.
func Examples[T any](values ...T) Opt {
	return func(n Node) {
		if len(values) == 0 {
			return
		}
		ex := make([]any, len(values))
		for i, v := range values {
			ex[i] = v
		}
		n["examples"] = ex
	}
}

// Required sets required property names on object schemas.
func Required(keys ...string) Opt {
	return func(n Node) {
		if len(keys) > 0 {
			n["required"] = keys
		}
	}
}

// UniqueItems enables uniqueItems on array schemas.
func UniqueItems() Opt {
	return func(n Node) {
		n["uniqueItems"] = true
	}
}

// MinLength sets minLength on string schemas.
func MinLength(min int) Opt {
	return func(n Node) {
		n["minLength"] = min
	}
}

func applyOpts(n Node, opts ...Opt) Node {
	for _, opt := range opts {
		opt(n)
	}
	return n
}