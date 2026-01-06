// Package reflect provides internal reflection utilities for schema generation.
package reflect

import (
	"reflect"
	"strings"
)

// GetTypeName returns the name of a type, handling pointers and slices.
func GetTypeName(t reflect.Type) string {
	// Handle pointer types
	if t.Kind() == reflect.Ptr {
		return GetTypeName(t.Elem())
	}

	// Handle slice types
	if t.Kind() == reflect.Slice {
		return GetTypeName(t.Elem()) + "List"
	}

	// Use the type name
	name := t.Name()
	if name == "" {
		// Anonymous type, generate a name based on kind
		return "Anonymous" + strings.Title(t.Kind().String())
	}

	return name
}

// IsBasicType checks if a type is a basic Go type (string, int, bool, etc.)
func IsBasicType(t reflect.Type) bool {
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

	return false
}

// IsExported checks if a struct field is exported (public).
func IsExported(field reflect.StructField) bool {
	return field.PkgPath == ""
}

// GetJSONName extracts the JSON field name from a struct field.
// Returns the field name if no json tag is present.
func GetJSONName(field reflect.StructField) string {
	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return field.Name
	}

	if jsonTag == "-" {
		return "-"
	}

	parts := strings.Split(jsonTag, ",")
	if parts[0] != "" {
		return parts[0]
	}

	return field.Name
}

// HasJSONOmitEmpty checks if a field has the "omitempty" option in its json tag.
func HasJSONOmitEmpty(field reflect.StructField) bool {
	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return false
	}

	parts := strings.Split(jsonTag, ",")
	for _, part := range parts[1:] {
		if part == "omitempty" {
			return true
		}
	}

	return false
}

// ParseTag parses a struct tag and returns a map of key-value pairs.
// Supports both "key=value" and standalone "key" formats.
func ParseTag(tag string) map[string]string {
	result := make(map[string]string)

	if tag == "" {
		return result
	}

	parts := strings.Split(tag, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if kv := strings.SplitN(part, "=", 2); len(kv) == 2 {
			result[kv[0]] = kv[1]
		} else {
			// Standalone key, set value to "true"
			result[part] = "true"
		}
	}

	return result
}

// DerefType returns the underlying type after dereferencing pointers.
func DerefType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t
}

// DerefValue returns the underlying value after dereferencing pointers.
func DerefValue(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return v
		}
		v = v.Elem()
	}
	return v
}

// IsNilOrEmpty checks if a value is nil or empty.
func IsNilOrEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Slice, reflect.Map:
		return v.IsNil() || v.Len() == 0
	case reflect.String:
		return v.Len() == 0
	case reflect.Struct:
		return false
	default:
		return false
	}
}

// GetFieldByJSONName finds a struct field by its JSON name.
func GetFieldByJSONName(t reflect.Type, jsonName string) (reflect.StructField, bool) {
	t = DerefType(t)
	if t.Kind() != reflect.Struct {
		return reflect.StructField{}, false
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if GetJSONName(field) == jsonName {
			return field, true
		}
	}

	return reflect.StructField{}, false
}

// StructFields returns all exported struct fields with their JSON names.
func StructFields(t reflect.Type) []struct {
	Field    reflect.StructField
	JSONName string
} {
	t = DerefType(t)
	if t.Kind() != reflect.Struct {
		return nil
	}

	var fields []struct {
		Field    reflect.StructField
		JSONName string
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !IsExported(field) {
			continue
		}

		jsonName := GetJSONName(field)
		if jsonName == "-" {
			continue
		}

		fields = append(fields, struct {
			Field    reflect.StructField
			JSONName string
		}{
			Field:    field,
			JSONName: jsonName,
		})
	}

	return fields
}

// TypeOf is a helper that returns the reflect.Type of a value.
// This is useful for getting the type of a nil interface value.
func TypeOf(v interface{}) reflect.Type {
	if v == nil {
		return nil
	}
	return reflect.TypeOf(v)
}

// ValueOf is a helper that returns the reflect.Value of a value.
func ValueOf(v interface{}) reflect.Value {
	return reflect.ValueOf(v)
}
