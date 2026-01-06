package openapi

import (
	"fmt"
)

// OperationOption is a function that modifies an Operation
type OperationOption func(*operationBuilder)

// operationBuilder accumulates options for building an Operation
type operationBuilder struct {
	operation   *Operation
	parameters  []*Parameter
	responses   Responses
	requestBody *RequestBodyDef
	security    []SecurityRequirement
}

// newOperationBuilder creates a new operation builder
func newOperationBuilder() *operationBuilder {
	return &operationBuilder{
		operation: &Operation{
			Responses: make(Responses),
		},
		parameters: []*Parameter{},
		responses:  make(Responses),
		security:   []SecurityRequirement{},
	}
}

// build constructs the final Operation from accumulated options
func (b *operationBuilder) build(opts ...OperationOption) *Operation {
	for _, opt := range opts {
		opt(b)
	}

	b.operation.Parameters = b.parameters
	b.operation.Responses = b.responses
	b.operation.RequestBody = b.requestBody

	if len(b.security) > 0 {
		b.operation.Security = b.security
	}

	// Ensure at least a default response exists
	if len(b.operation.Responses) == 0 {
		b.operation.Responses["200"] = &ResponseDef{
			Description: "Successful response",
		}
	}

	return b.operation
}

// OperationID sets the operation ID
func OperationID(id string) OperationOption {
	return func(b *operationBuilder) {
		b.operation.OperationID = id
	}
}

// Summary sets the operation summary
func Summary(summary string) OperationOption {
	return func(b *operationBuilder) {
		b.operation.Summary = summary
	}
}

// Description sets the operation description
func Description(desc string) OperationOption {
	return func(b *operationBuilder) {
		b.operation.Description = desc
	}
}

// Tags adds tags to the operation
func Tags(tags ...string) OperationOption {
	return func(b *operationBuilder) {
		b.operation.Tags = append(b.operation.Tags, tags...)
	}
}

// Deprecated marks the operation as deprecated
func Deprecated() OperationOption {
	return func(b *operationBuilder) {
		b.operation.Deprecated = true
	}
}

// ExternalDocumentation adds external documentation to the operation
func ExternalDocumentation(url, description string) OperationOption {
	return func(b *operationBuilder) {
		b.operation.ExternalDocs = &ExternalDocs{
			URL:         url,
			Description: description,
		}
	}
}

// PathParam adds a path parameter to the operation
func PathParam(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InPath),
			Description: description,
			Required:    true, // Path parameters are always required
			Schema:      schemaType.ToSchema(),
		})
	}
}

// PathParamWithExample adds a path parameter with an example
func PathParamWithExample(name string, schemaType SchemaType, description string, example any) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InPath),
			Description: description,
			Required:    true,
			Schema:      schemaType.ToSchema(),
			Example:     example,
		})
	}
}

// QueryParam adds a required query parameter to the operation
func QueryParam(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InQuery),
			Description: description,
			Required:    true,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// QueryParamOptional adds an optional query parameter to the operation
func QueryParamOptional(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InQuery),
			Description: description,
			Required:    false,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// QueryParamWithDefault adds a query parameter with a default value
func QueryParamWithDefault(name string, schemaType SchemaType, description string, defaultValue any) OperationOption {
	return func(b *operationBuilder) {
		schema := schemaType.ToSchema()
		schema.Default = defaultValue
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InQuery),
			Description: description,
			Required:    false,
			Schema:      schema,
		})
	}
}

// HeaderParam adds a header parameter to the operation
func HeaderParam(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InHeader),
			Description: description,
			Required:    true,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// HeaderParamOptional adds an optional header parameter to the operation
func HeaderParamOptional(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InHeader),
			Description: description,
			Required:    false,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// CookieParam adds a cookie parameter to the operation
func CookieParam(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InCookie),
			Description: description,
			Required:    true,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// CookieParamOptional adds an optional cookie parameter to the operation
func CookieParamOptional(name string, schemaType SchemaType, description string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Name:        name,
			In:          string(InCookie),
			Description: description,
			Required:    false,
			Schema:      schemaType.ToSchema(),
		})
	}
}

// Param adds a custom parameter to the operation
func Param(param *Parameter) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, param)
	}
}

// ParamRef adds a parameter reference to the operation
func ParamRef(ref string) OperationOption {
	return func(b *operationBuilder) {
		b.parameters = append(b.parameters, &Parameter{
			Ref: ref,
		})
	}
}

// Response adds a response to the operation
func Response(statusCode int, body any, description string) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Description: description,
			Content: Content{
				"application/json": &MediaType{
					Schema: schema,
				},
			},
		}
	}
}

// ResponseRef adds a response reference to the operation
func ResponseRef(statusCode int, ref string, description string) OperationOption {
	return func(b *operationBuilder) {
		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Ref:         ref,
			Description: description,
		}
	}
}

// ResponseEmpty adds a response without a body (e.g., 204 No Content)
func ResponseEmpty(statusCode int, description string) OperationOption {
	return func(b *operationBuilder) {
		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Description: description,
		}
	}
}

// ResponseArray adds an array response to the operation
func ResponseArray(statusCode int, itemType any, description string) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		itemSchema := generator.GenerateSchema(itemType)

		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Description: description,
			Content: Content{
				"application/json": &MediaType{
					Schema: &Schema{
						Type:  string(TypeArray),
						Items: itemSchema,
					},
				},
			},
		}
	}
}

// ResponseWithHeaders adds a response with custom headers
func ResponseWithHeaders(statusCode int, body any, description string, headers map[string]*Header) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Description: description,
			Content: Content{
				"application/json": &MediaType{
					Schema: schema,
				},
			},
			Headers: headers,
		}
	}
}

// ResponseWithExample adds a response with an example
func ResponseWithExample(statusCode int, body any, description string, example any) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.responses[fmt.Sprintf("%d", statusCode)] = &ResponseDef{
			Description: description,
			Content: Content{
				"application/json": &MediaType{
					Schema:  schema,
					Example: example,
				},
			},
		}
	}
}

// RequestBody adds a request body to the operation (JSON content type)
func RequestBody(body any, description string, required bool) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.requestBody = &RequestBodyDef{
			Description: description,
			Required:    required,
			Content: Content{
				"application/json": &MediaType{
					Schema: schema,
				},
			},
		}
	}
}

// RequestBodyJSON is an alias for RequestBody with JSON content type
func RequestBodyJSON(body any, description string, required bool) OperationOption {
	return RequestBody(body, description, required)
}

// RequestBodyForm adds a form-encoded request body to the operation
func RequestBodyForm(body any, description string, required bool) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.requestBody = &RequestBodyDef{
			Description: description,
			Required:    required,
			Content: Content{
				"application/x-www-form-urlencoded": &MediaType{
					Schema: schema,
				},
			},
		}
	}
}

// RequestBodyMultipart adds a multipart form request body to the operation
func RequestBodyMultipart(body any, description string, required bool) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.requestBody = &RequestBodyDef{
			Description: description,
			Required:    required,
			Content: Content{
				"multipart/form-data": &MediaType{
					Schema: schema,
				},
			},
		}
	}
}

// RequestBodyWithContentType adds a request body with custom content type
func RequestBodyWithContentType(body any, contentType, description string, required bool) OperationOption {
	return func(b *operationBuilder) {
		generator := NewSchemaGenerator()
		schema := generator.GenerateSchema(body)

		b.requestBody = &RequestBodyDef{
			Description: description,
			Required:    required,
			Content: Content{
				contentType: &MediaType{
					Schema: schema,
				},
			},
		}
	}
}

// RequestBodyRef adds a request body reference to the operation
func RequestBodyRef(ref string, description string, required bool) OperationOption {
	return func(b *operationBuilder) {
		b.requestBody = &RequestBodyDef{
			Ref:         ref,
			Description: description,
			Required:    required,
		}
	}
}

// Security adds a security requirement to the operation
func Security(schemeName string, scopes ...string) OperationOption {
	return func(b *operationBuilder) {
		req := SecurityRequirement{
			schemeName: scopes,
		}
		b.security = append(b.security, req)
	}
}

// SecurityWithScopes adds a security requirement with specific scopes
func SecurityWithScopes(schemeName string, scopes ...string) OperationOption {
	return Security(schemeName, scopes...)
}

// NoSecurity explicitly removes security requirements from this operation
func NoSecurity() OperationOption {
	return func(b *operationBuilder) {
		b.security = []SecurityRequirement{{}}
	}
}

// Servers adds operation-specific servers
func Servers(servers ...Server) OperationOption {
	return func(b *operationBuilder) {
		b.operation.Servers = append(b.operation.Servers, servers...)
	}
}

// WithCallback adds a callback to the operation
func WithCallback(name string, callback *CallbackDef) OperationOption {
	return func(b *operationBuilder) {
		if b.operation.Callbacks == nil {
			b.operation.Callbacks = make(map[string]*CallbackDef)
		}
		b.operation.Callbacks[name] = callback
	}
}
