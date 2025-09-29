package schema

type SchemaType string

const (
	SchemaTypeArray   SchemaType = "array"
	SchemaTypeBool    SchemaType = "boolean"
	SchemaTypeNull    SchemaType = "null"
	SchemaTypeInteger SchemaType = "integer"
	SchemaTypeNumber  SchemaType = "number"
	SchemaTypeObject  SchemaType = "object"
	SchemaTypeString  SchemaType = "string"
)

type Schema struct {
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	ArraySchema
	BooleanSchema
	NullSchema
	IntegerSchema
	NumberSchema
	ObjectSchema
	StringSchema
	EnumSchema
}

type ArraySchema struct {
	Items       *Schema `json:"items,omitempty"`
	MinItems    *int    `json:"minItems,omitempty"`
	MaxItems    *int    `json:"maxItems,omitempty"`
	UniqueItems bool    `json:"uniqueItems,omitempty"`
}

type BooleanSchema struct{}

type NullSchema struct{}

type IntegerSchema struct{}

type EnumSchema struct {
	Enum []any `json:"enum,omitempty"`
}

type NumberSchema struct {
	MultipleOf       *float64 `json:"multipleOf,omitempty"`
	Minimum          *float64 `json:"minimum,omitempty"`
	Maximum          *float64 `json:"maximum,omitempty"`
	ExclusiveMinimum bool     `json:"exclusiveMinimum,omitempty"`
	ExclusiveMaximum bool     `json:"exclusiveMaximum,omitempty"`
}

type ObjectSchema struct {
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	AdditionalProperties *bool              `json:"additionalProperties,omitempty"`
}

type StringSchema struct {
	MinLength *int    `json:"minLength,omitempty"`
	MaxLength *int    `json:"maxLength,omitempty"`
	Pattern   *string `json:"pattern,omitempty"`
}

// Builder functions for creating schemas

// NewStringSchema creates a new string schema
func NewStringSchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeString),
		Description: description,
	}
}

// WithMinLength sets the minimum length for a string schema
func (s *Schema) WithMinLength(min int) *Schema {
	s.MinLength = &min
	return s
}

// WithMaxLength sets the maximum length for a string schema
func (s *Schema) WithMaxLength(max int) *Schema {
	s.MaxLength = &max
	return s
}

// WithPattern sets a regex pattern for a string schema
func (s *Schema) WithPattern(pattern string) *Schema {
	s.Pattern = &pattern
	return s
}

// NewNumberSchema creates a new number schema
func NewNumberSchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeNumber),
		Description: description,
	}
}

// WithMinimum sets the minimum value for a number schema
func (s *Schema) WithMinimum(min float64) *Schema {
	s.Minimum = &min
	return s
}

// WithMaximum sets the maximum value for a number schema
func (s *Schema) WithMaximum(max float64) *Schema {
	s.Maximum = &max
	return s
}

// WithMultipleOf sets the multipleOf constraint for a number schema
func (s *Schema) WithMultipleOf(multiple float64) *Schema {
	s.MultipleOf = &multiple
	return s
}

// NewIntegerSchema creates a new integer schema
func NewIntegerSchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeInteger),
		Description: description,
	}
}

// NewBooleanSchema creates a new boolean schema
func NewBooleanSchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeBool),
		Description: description,
	}
}

// NewNullSchema creates a new null schema
func NewNullSchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeNull),
		Description: description,
	}
}

// NewArraySchema creates a new array schema
func NewArraySchema(description string) *Schema {
	return &Schema{
		Type:        string(SchemaTypeArray),
		Description: description,
	}
}

// WithItems sets the items schema for an array
func (s *Schema) WithItems(items *Schema) *Schema {
	s.Items = items
	return s
}

// WithMinItems sets the minimum number of items for an array
func (s *Schema) WithMinItems(min int) *Schema {
	s.MinItems = &min
	return s
}

// WithMaxItems sets the maximum number of items for an array
func (s *Schema) WithMaxItems(max int) *Schema {
	s.MaxItems = &max
	return s
}

// WithUniqueItems sets whether array items must be unique
func (s *Schema) WithUniqueItems(unique bool) *Schema {
	s.UniqueItems = unique
	return s
}

// NewObjectSchema creates a new object schema
func NewObjectSchema(description string) *Schema {
	schema := &Schema{
		Type:        string(SchemaTypeObject),
		Description: description,
	}
	schema.Properties = make(map[string]*Schema)
	return schema
}

// WithProperty adds a property to an object schema
func (s *Schema) WithProperty(name string, schema *Schema) *Schema {
	if s.Properties == nil {
		s.Properties = make(map[string]*Schema)
	}
	s.Properties[name] = schema
	return s
}

// WithRequired sets the required properties for an object schema
func (s *Schema) WithRequired(required ...string) *Schema {
	s.Required = required
	return s
}

// WithAdditionalProperties sets whether additional properties are allowed
func (s *Schema) WithAdditionalProperties(allowed bool) *Schema {
	s.AdditionalProperties = &allowed
	return s
}

func NewEnumSchema(description string, options []any) *Schema {
	s := &Schema{
		Description: description,
	}

	s.Enum = options
	return s
}
