package schema

// Builder constructs object schemas with a fluent API.
type Builder struct {
	properties map[string]Node
	required   []string
	desc       string
}

// NewObject starts an object schema builder.
func NewObject() *Builder {
	return &Builder{properties: make(map[string]Node)}
}

// Field adds an arbitrary property schema.
func (b *Builder) Field(name string, node Node) *Builder {
	b.properties[name] = node
	return b
}

// String adds a string property.
func (b *Builder) String(name, description string) *Builder {
	return b.Field(name, String(Desc(description)))
}

// StringNonEmpty adds a required non-empty string property (use minLength in item schemas).
func (b *Builder) StringNonEmpty(name, description string) *Builder {
	return b.Field(name, String(Desc(description), MinLength(1)))
}

// Bool adds a boolean property.
func (b *Builder) Bool(name, description string) *Builder {
	return b.Field(name, Bool(Desc(description)))
}

// Items adds an array property.
func (b *Builder) Items(name string, item Node, opts ...Opt) *Builder {
	return b.Field(name, Array(item, opts...))
}

// EnumTags adds a unique string array of catalog enum items.
func (b *Builder) EnumTags(name string, item Node, description string, examples ...any) *Builder {
	opts := []Opt{Desc(description), UniqueItems()}
	if len(examples) > 0 {
		opts = append(opts, Examples(examples...))
	}
	return b.Items(name, item, opts...)
}

// Embed adds a nested object built from another builder.
func (b *Builder) Embed(name string, nested *Builder) *Builder {
	return b.Field(name, nested.Build())
}

// Require marks properties as required on the built object.
func (b *Builder) Require(names ...string) *Builder {
	b.required = append(b.required, names...)
	return b
}

// Description sets the object-level description.
func (b *Builder) Description(description string) *Builder {
	b.desc = description
	return b
}

// Build returns the object schema node.
func (b *Builder) Build() Node {
	opts := []Opt{Desc(b.desc)}
	if len(b.required) > 0 {
		opts = append(opts, Required(b.required...))
	}
	return Object(b.properties, opts...)
}