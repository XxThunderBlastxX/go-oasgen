package openapi

import (
	"testing"
	"time"
)

// Test types for schema generation
type BasicTypes struct {
	StringField  string  `json:"string_field"`
	IntField     int     `json:"int_field"`
	Int32Field   int32   `json:"int32_field"`
	Int64Field   int64   `json:"int64_field"`
	Float32Field float32 `json:"float32_field"`
	Float64Field float64 `json:"float64_field"`
	BoolField    bool    `json:"bool_field"`
}

type PointerTypes struct {
	StringPtr *string `json:"string_ptr"`
	IntPtr    *int    `json:"int_ptr"`
	BoolPtr   *bool   `json:"bool_ptr"`
}

type SliceTypes struct {
	StringSlice []string `json:"string_slice"`
	IntSlice    []int    `json:"int_slice"`
}

type NestedStruct struct {
	Name    string `json:"name"`
	Details struct {
		Description string `json:"description"`
		Count       int    `json:"count"`
	} `json:"details"`
}

type WithTime struct {
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type WithBytes struct {
	Data []byte `json:"data"`
}

type MapTypes struct {
	StringMap map[string]string `json:"string_map"`
	IntMap    map[string]int    `json:"int_map"`
}

type WithOASTags struct {
	ID          int    `json:"id" oas:"description=Unique identifier,example=1"`
	Name        string `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email       string `json:"email" oas:"required,format=email"`
	Role        string `json:"role" oas:"enum=admin|user|guest,default=user"`
	Age         int    `json:"age" oas:"minimum=0,maximum=150"`
	IsActive    bool   `json:"is_active" oas:"description=Whether the entity is active"`
	Secret      string `json:"secret" oas:"writeOnly"`
	DisplayName string `json:"display_name" oas:"readOnly"`
	OldField    string `json:"old_field" oas:"deprecated"`
}

type IgnoredFields struct {
	Public   string `json:"public"`
	Ignored  string `json:"-"`
	internal string // unexported, should be ignored
}

type ArrayType struct {
	Tags [5]string `json:"tags"`
}

func TestBasicTypeSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(BasicTypes{})

	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got '%s'", schema.Type)
	}

	// Check string field
	if schema.Properties["string_field"] == nil {
		t.Fatal("Expected string_field property")
	}
	if schema.Properties["string_field"].Type != "string" {
		t.Errorf("Expected string type, got '%s'", schema.Properties["string_field"].Type)
	}

	// Check int field
	if schema.Properties["int_field"] == nil {
		t.Fatal("Expected int_field property")
	}
	if schema.Properties["int_field"].Type != "integer" {
		t.Errorf("Expected integer type, got '%s'", schema.Properties["int_field"].Type)
	}
	if schema.Properties["int_field"].Format != "int64" {
		t.Errorf("Expected int64 format, got '%s'", schema.Properties["int_field"].Format)
	}

	// Check int32 field
	if schema.Properties["int32_field"].Format != "int32" {
		t.Errorf("Expected int32 format, got '%s'", schema.Properties["int32_field"].Format)
	}

	// Check float32 field
	if schema.Properties["float32_field"].Type != "number" {
		t.Errorf("Expected number type, got '%s'", schema.Properties["float32_field"].Type)
	}
	if schema.Properties["float32_field"].Format != "float" {
		t.Errorf("Expected float format, got '%s'", schema.Properties["float32_field"].Format)
	}

	// Check float64 field
	if schema.Properties["float64_field"].Format != "double" {
		t.Errorf("Expected double format, got '%s'", schema.Properties["float64_field"].Format)
	}

	// Check bool field
	if schema.Properties["bool_field"].Type != "boolean" {
		t.Errorf("Expected boolean type, got '%s'", schema.Properties["bool_field"].Type)
	}
}

func TestPointerTypeSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(PointerTypes{})

	// Pointer types should be nullable
	if schema.Properties["string_ptr"] == nil {
		t.Fatal("Expected string_ptr property")
	}
	if !schema.Properties["string_ptr"].Nullable {
		t.Error("Expected string_ptr to be nullable")
	}
	if schema.Properties["string_ptr"].Type != "string" {
		t.Errorf("Expected string type, got '%s'", schema.Properties["string_ptr"].Type)
	}

	if !schema.Properties["int_ptr"].Nullable {
		t.Error("Expected int_ptr to be nullable")
	}
}

func TestSliceTypeSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(SliceTypes{})

	// String slice
	stringSlice := schema.Properties["string_slice"]
	if stringSlice == nil {
		t.Fatal("Expected string_slice property")
	}
	if stringSlice.Type != "array" {
		t.Errorf("Expected array type, got '%s'", stringSlice.Type)
	}
	if stringSlice.Items == nil {
		t.Fatal("Expected items schema")
	}
	if stringSlice.Items.Type != "string" {
		t.Errorf("Expected items type 'string', got '%s'", stringSlice.Items.Type)
	}

	// Int slice
	intSlice := schema.Properties["int_slice"]
	if intSlice.Items.Type != "integer" {
		t.Errorf("Expected items type 'integer', got '%s'", intSlice.Items.Type)
	}
}

func TestArrayTypeSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(ArrayType{})

	tags := schema.Properties["tags"]
	if tags == nil {
		t.Fatal("Expected tags property")
	}
	if tags.Type != "array" {
		t.Errorf("Expected array type, got '%s'", tags.Type)
	}
	// Fixed size arrays should have min/max items
	if tags.MinItems == nil || *tags.MinItems != 5 {
		t.Error("Expected minItems to be 5")
	}
	if tags.MaxItems == nil || *tags.MaxItems != 5 {
		t.Error("Expected maxItems to be 5")
	}
}

func TestNestedStructSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(NestedStruct{})

	if schema.Properties["name"] == nil {
		t.Fatal("Expected name property")
	}

	details := schema.Properties["details"]
	if details == nil {
		t.Fatal("Expected details property")
	}
	if details.Type != "object" {
		t.Errorf("Expected object type, got '%s'", details.Type)
	}
	if details.Properties["description"] == nil {
		t.Error("Expected nested description property")
	}
	if details.Properties["count"] == nil {
		t.Error("Expected nested count property")
	}
}

func TestTimeSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(WithTime{})

	createdAt := schema.Properties["created_at"]
	if createdAt == nil {
		t.Fatal("Expected created_at property")
	}
	if createdAt.Type != "string" {
		t.Errorf("Expected string type for time, got '%s'", createdAt.Type)
	}
	if createdAt.Format != "date-time" {
		t.Errorf("Expected date-time format, got '%s'", createdAt.Format)
	}

	updatedAt := schema.Properties["updated_at"]
	if updatedAt == nil {
		t.Fatal("Expected updated_at property")
	}
	if !updatedAt.Nullable {
		t.Error("Expected pointer time to be nullable")
	}
}

func TestBytesSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(WithBytes{})

	data := schema.Properties["data"]
	if data == nil {
		t.Fatal("Expected data property")
	}
	if data.Type != "string" {
		t.Errorf("Expected string type for bytes, got '%s'", data.Type)
	}
	if data.Format != "binary" {
		t.Errorf("Expected binary format, got '%s'", data.Format)
	}
}

func TestMapSchema(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(MapTypes{})

	stringMap := schema.Properties["string_map"]
	if stringMap == nil {
		t.Fatal("Expected string_map property")
	}
	if stringMap.Type != "object" {
		t.Errorf("Expected object type, got '%s'", stringMap.Type)
	}
	if stringMap.AdditionalProperties == nil {
		t.Fatal("Expected additionalProperties")
	}
	addProps, ok := stringMap.AdditionalProperties.(*Schema)
	if !ok {
		t.Fatal("Expected additionalProperties to be *Schema")
	}
	if addProps.Type != "string" {
		t.Errorf("Expected additionalProperties type 'string', got '%s'", addProps.Type)
	}
}

func TestOASTagParsing(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(WithOASTags{})

	// Check description and example
	id := schema.Properties["id"]
	if id.Description != "Unique identifier" {
		t.Errorf("Expected description 'Unique identifier', got '%s'", id.Description)
	}
	if id.Example != "1" {
		t.Errorf("Expected example '1', got '%v'", id.Example)
	}

	// Check required and length constraints
	name := schema.Properties["name"]
	if name.MinLength == nil || *name.MinLength != 1 {
		t.Error("Expected minLength 1")
	}
	if name.MaxLength == nil || *name.MaxLength != 100 {
		t.Error("Expected maxLength 100")
	}

	// Check required fields
	if len(schema.Required) < 2 {
		t.Error("Expected at least 2 required fields")
	}
	hasName := false
	hasEmail := false
	for _, r := range schema.Required {
		if r == "name" {
			hasName = true
		}
		if r == "email" {
			hasEmail = true
		}
	}
	if !hasName || !hasEmail {
		t.Error("Expected 'name' and 'email' to be required")
	}

	// Check email format
	email := schema.Properties["email"]
	if email.Format != "email" {
		t.Errorf("Expected format 'email', got '%s'", email.Format)
	}

	// Check enum
	role := schema.Properties["role"]
	if len(role.Enum) != 3 {
		t.Fatalf("Expected 3 enum values, got %d", len(role.Enum))
	}
	if role.Default != "user" {
		t.Errorf("Expected default 'user', got '%v'", role.Default)
	}

	// Check min/max
	age := schema.Properties["age"]
	if age.Minimum == nil || *age.Minimum != 0 {
		t.Error("Expected minimum 0")
	}
	if age.Maximum == nil || *age.Maximum != 150 {
		t.Error("Expected maximum 150")
	}

	// Check writeOnly
	secret := schema.Properties["secret"]
	if !secret.WriteOnly {
		t.Error("Expected secret to be writeOnly")
	}

	// Check readOnly
	displayName := schema.Properties["display_name"]
	if !displayName.ReadOnly {
		t.Error("Expected display_name to be readOnly")
	}

	// Check deprecated
	oldField := schema.Properties["old_field"]
	if !oldField.Deprecated {
		t.Error("Expected old_field to be deprecated")
	}
}

func TestIgnoredFields(t *testing.T) {
	g := NewSchemaGenerator()
	schema := g.GenerateSchema(IgnoredFields{})

	if schema.Properties["public"] == nil {
		t.Error("Expected public property")
	}

	if schema.Properties["Ignored"] != nil {
		t.Error("Expected Ignored field to be excluded (json:\"-\")")
	}

	if schema.Properties["internal"] != nil {
		t.Error("Expected internal field to be excluded (unexported)")
	}
}

func TestSchemaTypeToSchema(t *testing.T) {
	// Test basic types
	stringSchema := String.ToSchema()
	if stringSchema.Type != "string" {
		t.Errorf("Expected string type, got '%s'", stringSchema.Type)
	}

	intSchema := Integer.ToSchema()
	if intSchema.Type != "integer" || intSchema.Format != "int64" {
		t.Errorf("Expected integer/int64, got '%s/%s'", intSchema.Type, intSchema.Format)
	}

	boolSchema := Boolean.ToSchema()
	if boolSchema.Type != "boolean" {
		t.Errorf("Expected boolean type, got '%s'", boolSchema.Type)
	}

	// Test formatted types
	emailSchema := Email.ToSchema()
	if emailSchema.Type != "string" || emailSchema.Format != "email" {
		t.Errorf("Expected string/email, got '%s/%s'", emailSchema.Type, emailSchema.Format)
	}

	uuidSchema := UUID.ToSchema()
	if uuidSchema.Format != "uuid" {
		t.Errorf("Expected uuid format, got '%s'", uuidSchema.Format)
	}

	// Test array type
	arrayType := Array(String)
	arraySchema := arrayType.ToSchema()
	if arraySchema.Type != "array" {
		t.Errorf("Expected array type, got '%s'", arraySchema.Type)
	}
	if arraySchema.Items == nil || arraySchema.Items.Type != "string" {
		t.Error("Expected string items in array")
	}
}

func TestGenerateSchemaRef(t *testing.T) {
	g := NewSchemaGenerator()

	// For basic types, should return inline schema
	intSchema := g.GenerateSchemaRef(123)
	if intSchema.Ref != "" {
		t.Error("Expected inline schema for basic type, got ref")
	}
	if intSchema.Type != "integer" {
		t.Errorf("Expected integer type, got '%s'", intSchema.Type)
	}

	// For struct types, should return a reference
	userSchema := g.GenerateSchemaRef(BasicTypes{})
	if userSchema.Ref == "" {
		t.Error("Expected schema reference for struct type")
	}
	expectedRef := "#/components/schemas/BasicTypes"
	if userSchema.Ref != expectedRef {
		t.Errorf("Expected ref '%s', got '%s'", expectedRef, userSchema.Ref)
	}

	// Schema should be registered
	schemas := g.GetSchemas()
	if schemas["BasicTypes"] == nil {
		t.Error("Expected BasicTypes to be registered in schemas")
	}
}

func TestNilInput(t *testing.T) {
	g := NewSchemaGenerator()

	schema := g.GenerateSchema(nil)
	if schema.Type != "object" {
		t.Errorf("Expected object type for nil, got '%s'", schema.Type)
	}

	schemaRef := g.GenerateSchemaRef(nil)
	if schemaRef.Type != "object" {
		t.Errorf("Expected object type for nil ref, got '%s'", schemaRef.Type)
	}
}

func TestSliceOfStructs(t *testing.T) {
	g := NewSchemaGenerator()

	type Item struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	schema := g.GenerateSchema([]Item{})

	if schema.Type != "array" {
		t.Errorf("Expected array type, got '%s'", schema.Type)
	}
	if schema.Items == nil {
		t.Fatal("Expected items schema")
	}
	if schema.Items.Type != "object" {
		t.Errorf("Expected items type 'object', got '%s'", schema.Items.Type)
	}
	if schema.Items.Properties["id"] == nil {
		t.Error("Expected id property in items")
	}
}

func TestInterfaceType(t *testing.T) {
	g := NewSchemaGenerator()

	type WithInterface struct {
		Data interface{} `json:"data"`
	}

	schema := g.GenerateSchema(WithInterface{})

	data := schema.Properties["data"]
	if data == nil {
		t.Fatal("Expected data property")
	}
	// Interface type should default to object
	if data.Type != "object" {
		t.Errorf("Expected object type for interface, got '%s'", data.Type)
	}
}
