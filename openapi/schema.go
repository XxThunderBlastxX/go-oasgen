package openapi

import (
	"reflect"
	"strings"
	"time"
)

// SchemaGenerator generates OpenAPI schemas from Go types
type SchemaGenerator struct {
	schemas    map[string]*Schema
	typeToName map[reflect.Type]string
}

// NewSchemaGenerator creates a new schema generator
func NewSchemaGenerator() *SchemaGenerator {
	return &SchemaGenerator{
		schemas:    make(map[string]*Schema),
		typeToName: make(map[reflect.Type]string),
	}
}

// GenerateSchema generates an OpenAPI schema from a Go type
func (g *SchemaGenerator) GenerateSchema(v any) *Schema {
	if v == nil {
		return &Schema{Type: string(TypeObject)}
	}
	return g.generateSchemaFromType(reflect.TypeOf(v))
}

// GenerateSchemaRef generates a schema and returns a reference to it
func (g *SchemaGenerator) GenerateSchemaRef(v any) *Schema {
	if v == nil {
		return &Schema{Type: string(TypeObject)}
	}

	t := reflect.TypeOf(v)
	name := g.getTypeName(t)

	// If it's a basic type or slice, return inline schema
	if isBasicType(t) || (t.Kind() == reflect.Slice && isBasicType(t.Elem())) {
		return g.generateSchemaFromType(t)
	}

	// Generate and register the schema
	if _, exists := g.schemas[name]; !exists {
		schema := g.generateSchemaFromType(t)
		g.schemas[name] = schema
		g.typeToName[t] = name
	}

	return &Schema{Ref: "#/components/schemas/" + name}
}

// GetSchemas returns all registered schemas
func (g *SchemaGenerator) GetSchemas() map[string]*Schema {
	return g.schemas
}

func (g *SchemaGenerator) generateSchemaFromType(t reflect.Type) *Schema {
	// Handle pointer types
	if t.Kind() == reflect.Ptr {
		schema := g.generateSchemaFromType(t.Elem())
		schema.Nullable = true
		return schema
	}

	// Handle special types first
	if schema := g.handleSpecialTypes(t); schema != nil {
		return schema
	}

	switch t.Kind() {
	case reflect.String:
		return &Schema{Type: string(TypeString)}
	case reflect.Int, reflect.Int64:
		return &Schema{Type: string(TypeInteger), Format: string(FormatInt64)}
	case reflect.Int8, reflect.Int16, reflect.Int32:
		return &Schema{Type: string(TypeInteger), Format: string(FormatInt32)}
	case reflect.Uint, reflect.Uint64:
		return &Schema{Type: string(TypeInteger), Format: string(FormatInt64)}
	case reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return &Schema{Type: string(TypeInteger), Format: string(FormatInt32)}
	case reflect.Float32:
		return &Schema{Type: string(TypeNumber), Format: string(FormatFloat)}
	case reflect.Float64:
		return &Schema{Type: string(TypeNumber), Format: string(FormatDouble)}
	case reflect.Bool:
		return &Schema{Type: string(TypeBoolean)}
	case reflect.Slice:
		return g.handleSlice(t)
	case reflect.Array:
		return g.handleArray(t)
	case reflect.Map:
		return g.handleMap(t)
	case reflect.Struct:
		return g.handleStruct(t)
	case reflect.Interface:
		return &Schema{Type: string(TypeObject)}
	default:
		return &Schema{Type: string(TypeObject)}
	}
}

func (g *SchemaGenerator) handleSpecialTypes(t reflect.Type) *Schema {
	// Handle time.Time
	if t == reflect.TypeOf(time.Time{}) {
		return &Schema{Type: string(TypeString), Format: string(FormatDateTime)}
	}

	// Handle []byte
	if t == reflect.TypeOf([]byte{}) {
		return &Schema{Type: string(TypeString), Format: string(FormatBinary)}
	}

	return nil
}

func (g *SchemaGenerator) handleSlice(t reflect.Type) *Schema {
	elemSchema := g.generateSchemaFromType(t.Elem())
	return &Schema{
		Type:  string(TypeArray),
		Items: elemSchema,
	}
}

func (g *SchemaGenerator) handleArray(t reflect.Type) *Schema {
	elemSchema := g.generateSchemaFromType(t.Elem())
	maxItems := t.Len()
	minItems := t.Len()
	return &Schema{
		Type:     string(TypeArray),
		Items:    elemSchema,
		MaxItems: &maxItems,
		MinItems: &minItems,
	}
}

func (g *SchemaGenerator) handleMap(t reflect.Type) *Schema {
	valueSchema := g.generateSchemaFromType(t.Elem())
	return &Schema{
		Type:                 string(TypeObject),
		AdditionalProperties: valueSchema,
	}
}

func (g *SchemaGenerator) handleStruct(t reflect.Type) *Schema {
	schema := &Schema{
		Type:       string(TypeObject),
		Properties: make(map[string]*Schema),
		Required:   []string{},
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get JSON tag for property name
		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}

		propName := getJSONName(field, jsonTag)
		propSchema := g.generateSchemaFromType(field.Type)

		// Apply oas tag customizations
		g.applyOASTag(field, propSchema, schema, propName)

		schema.Properties[propName] = propSchema
	}

	// Clean up empty required slice
	if len(schema.Required) == 0 {
		schema.Required = nil
	}

	return schema
}

func (g *SchemaGenerator) applyOASTag(field reflect.StructField, propSchema, parentSchema *Schema, propName string) {
	oasTag := field.Tag.Get("oas")
	if oasTag == "" {
		return
	}

	parts := strings.Split(oasTag, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if part == "required" {
			parentSchema.Required = append(parentSchema.Required, propName)
			continue
		}

		if part == "readOnly" {
			propSchema.ReadOnly = true
			continue
		}

		if part == "writeOnly" {
			propSchema.WriteOnly = true
			continue
		}

		if part == "nullable" {
			propSchema.Nullable = true
			continue
		}

		if part == "deprecated" {
			propSchema.Deprecated = true
			continue
		}

		// Handle key=value pairs
		if kv := strings.SplitN(part, "=", 2); len(kv) == 2 {
			key, value := kv[0], kv[1]
			g.applyOASKeyValue(key, value, propSchema)
		}
	}
}

func (g *SchemaGenerator) applyOASKeyValue(key, value string, schema *Schema) {
	switch key {
	case "description":
		schema.Description = value
	case "example":
		schema.Example = value
	case "format":
		schema.Format = value
	case "pattern":
		schema.Pattern = value
	case "default":
		schema.Default = value
	case "title":
		schema.Title = value
	case "enum":
		values := strings.Split(value, "|")
		schema.Enum = make([]any, len(values))
		for i, v := range values {
			schema.Enum[i] = v
		}
	case "minimum":
		if v := parseFloat(value); v != nil {
			schema.Minimum = v
		}
	case "maximum":
		if v := parseFloat(value); v != nil {
			schema.Maximum = v
		}
	case "minLength":
		if v := parseInt(value); v != nil {
			schema.MinLength = v
		}
	case "maxLength":
		if v := parseInt(value); v != nil {
			schema.MaxLength = v
		}
	case "minItems":
		if v := parseInt(value); v != nil {
			schema.MinItems = v
		}
	case "maxItems":
		if v := parseInt(value); v != nil {
			schema.MaxItems = v
		}
	}
}

func (g *SchemaGenerator) getTypeName(t reflect.Type) string {
	// Handle pointer types
	if t.Kind() == reflect.Ptr {
		return g.getTypeName(t.Elem())
	}

	// Handle slice types
	if t.Kind() == reflect.Slice {
		return g.getTypeName(t.Elem()) + "List"
	}

	// Use the type name
	name := t.Name()
	if name == "" {
		// Anonymous type, generate a name
		return "Anonymous"
	}

	return name
}

func getJSONName(field reflect.StructField, jsonTag string) string {
	if jsonTag == "" {
		return field.Name
	}

	parts := strings.Split(jsonTag, ",")
	if parts[0] != "" {
		return parts[0]
	}

	return field.Name
}

func isBasicType(t reflect.Type) bool {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}

	// Also treat time.Time as basic
	if t == reflect.TypeOf(time.Time{}) {
		return true
	}

	return false
}

func parseFloat(s string) *float64 {
	var v float64
	_, err := stringToFloat(s, &v)
	if err != nil {
		return nil
	}
	return &v
}

func parseInt(s string) *int {
	var v int
	_, err := stringToInt(s, &v)
	if err != nil {
		return nil
	}
	return &v
}

func stringToFloat(s string, v *float64) (bool, error) {
	var f float64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			f = f*10 + float64(c-'0')
		} else if c == '.' {
			// Handle decimal parsing
			decimal := 0.1
			for _, dc := range s[strings.Index(s, ".")+1:] {
				if dc >= '0' && dc <= '9' {
					f += float64(dc-'0') * decimal
					decimal /= 10
				} else {
					return false, nil
				}
			}
			break
		} else if c == '-' && f == 0 {
			continue
		} else {
			return false, nil
		}
	}
	if len(s) > 0 && s[0] == '-' {
		f = -f
	}
	*v = f
	return true, nil
}

func stringToInt(s string, v *int) (bool, error) {
	var i int
	negative := false
	for idx, c := range s {
		if c >= '0' && c <= '9' {
			i = i*10 + int(c-'0')
		} else if c == '-' && idx == 0 {
			negative = true
		} else {
			return false, nil
		}
	}
	if negative {
		i = -i
	}
	*v = i
	return true, nil
}

// SchemaType represents a parameter type with its OpenAPI type and format
type SchemaType struct {
	Type   DataType
	Format DataFormat
	Items  *SchemaType // For arrays
}

// Predefined schema types for convenience
var (
	String   = SchemaType{Type: TypeString}
	Integer  = SchemaType{Type: TypeInteger, Format: FormatInt64}
	Int32    = SchemaType{Type: TypeInteger, Format: FormatInt32}
	Int64    = SchemaType{Type: TypeInteger, Format: FormatInt64}
	Number   = SchemaType{Type: TypeNumber, Format: FormatDouble}
	Float    = SchemaType{Type: TypeNumber, Format: FormatFloat}
	Double   = SchemaType{Type: TypeNumber, Format: FormatDouble}
	Boolean  = SchemaType{Type: TypeBoolean}
	Binary   = SchemaType{Type: TypeString, Format: FormatBinary}
	Byte     = SchemaType{Type: TypeString, Format: FormatByte}
	Date     = SchemaType{Type: TypeString, Format: FormatDate}
	DateTime = SchemaType{Type: TypeString, Format: FormatDateTime}
	Password = SchemaType{Type: TypeString, Format: FormatPassword}
	Email    = SchemaType{Type: TypeString, Format: FormatEmail}
	URI      = SchemaType{Type: TypeString, Format: FormatURI}
	UUID     = SchemaType{Type: TypeString, Format: FormatUUID}
)

// Array creates an array schema type
func Array(itemType SchemaType) SchemaType {
	return SchemaType{
		Type:  TypeArray,
		Items: &itemType,
	}
}

// ToSchema converts a SchemaType to a Schema
func (st SchemaType) ToSchema() *Schema {
	schema := &Schema{
		Type:   string(st.Type),
		Format: string(st.Format),
	}

	if st.Items != nil {
		schema.Items = st.Items.ToSchema()
	}

	return schema
}
