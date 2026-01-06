package openapi

import (
	"encoding/json"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

// Spec is the main OpenAPI specification builder
type Spec struct {
	mu              sync.RWMutex
	doc             *OpenAPI
	schemaGenerator *SchemaGenerator
	pathBuilders    map[string]*PathBuilder
}

// SpecOption is a function that configures the Spec
type SpecOption func(*Spec)

// New creates a new OpenAPI specification builder
func New(opts ...SpecOption) *Spec {
	s := &Spec{
		doc: &OpenAPI{
			OpenAPI: "3.0.3",
			Info: Info{
				Title:   "API",
				Version: "1.0.0",
			},
			Paths: make(Paths),
			Components: &Components{
				Schemas:         make(map[string]*Schema),
				SecuritySchemes: make(map[string]*SecurityScheme),
				Responses:       make(map[string]*ResponseDef),
				Parameters:      make(map[string]*Parameter),
				RequestBodies:   make(map[string]*RequestBodyDef),
			},
		},
		schemaGenerator: NewSchemaGenerator(),
		pathBuilders:    make(map[string]*PathBuilder),
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Title sets the API title
func Title(title string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.Title = title
	}
}

// Version sets the API version
func Version(version string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.Version = version
	}
}

// SpecDescription sets the API description (named differently to avoid conflict with OperationOption)
func SpecDescription(desc string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.Description = desc
	}
}

// TermsOfService sets the terms of service URL
func TermsOfService(url string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.TermsOfService = url
	}
}

// ContactInfo sets the contact information
func ContactInfo(name, email, url string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.Contact = &Contact{
			Name:  name,
			Email: email,
			URL:   url,
		}
	}
}

// LicenseInfo sets the license information
func LicenseInfo(name, url string) SpecOption {
	return func(s *Spec) {
		s.doc.Info.License = &License{
			Name: name,
			URL:  url,
		}
	}
}

// ServerInfo adds a server to the specification
func ServerInfo(url, description string) SpecOption {
	return func(s *Spec) {
		s.doc.Servers = append(s.doc.Servers, Server{
			URL:         url,
			Description: description,
		})
	}
}

// TagInfo adds a tag to the specification
func TagInfo(name, description string) SpecOption {
	return func(s *Spec) {
		s.doc.Tags = append(s.doc.Tags, Tag{
			Name:        name,
			Description: description,
		})
	}
}

// Path returns a PathBuilder for the given path
func (s *Spec) Path(path string) *PathBuilder {
	s.mu.Lock()
	defer s.mu.Unlock()

	if pb, exists := s.pathBuilders[path]; exists {
		return pb
	}

	pb := &PathBuilder{
		spec: s,
		path: path,
		item: &PathItem{},
	}
	s.pathBuilders[path] = pb

	return pb
}

// SecurityScheme adds a security scheme to the specification
func (s *Spec) SecurityScheme(name string, scheme *SecurityScheme) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Components.SecuritySchemes[name] = scheme
	return s
}

// Schema registers a schema component
func (s *Spec) Schema(name string, v any) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	schema := s.schemaGenerator.GenerateSchema(v)
	s.doc.Components.Schemas[name] = schema
	return s
}

// ResponseComponent registers a reusable response component
func (s *Spec) ResponseComponent(name string, response *ResponseDef) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Components.Responses[name] = response
	return s
}

// ParameterComponent registers a reusable parameter component
func (s *Spec) ParameterComponent(name string, param *Parameter) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Components.Parameters[name] = param
	return s
}

// RequestBodyComponent registers a reusable request body component
func (s *Spec) RequestBodyComponent(name string, body *RequestBodyDef) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Components.RequestBodies[name] = body
	return s
}

// GlobalSecurity sets global security requirements
func (s *Spec) GlobalSecurity(requirements ...SecurityRequirement) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Security = append(s.doc.Security, requirements...)
	return s
}

// AddServer adds a server to the specification
func (s *Spec) AddServer(url, description string) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Servers = append(s.doc.Servers, Server{
		URL:         url,
		Description: description,
	})
	return s
}

// AddTag adds a tag to the specification
func (s *Spec) AddTag(name, description string) *Spec {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.doc.Tags = append(s.doc.Tags, Tag{
		Name:        name,
		Description: description,
	})
	return s
}

// Build finalizes and returns the OpenAPI document
func (s *Spec) Build() *OpenAPI {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Add all path items to the document
	for path, pb := range s.pathBuilders {
		s.doc.Paths[path] = pb.item
	}

	// Merge schemas from generator
	for name, schema := range s.schemaGenerator.GetSchemas() {
		if _, exists := s.doc.Components.Schemas[name]; !exists {
			s.doc.Components.Schemas[name] = schema
		}
	}

	// Clean up empty components
	if len(s.doc.Components.Schemas) == 0 &&
		len(s.doc.Components.SecuritySchemes) == 0 &&
		len(s.doc.Components.Responses) == 0 &&
		len(s.doc.Components.Parameters) == 0 &&
		len(s.doc.Components.RequestBodies) == 0 {
		s.doc.Components = nil
	}

	return s.doc
}

// JSON returns the OpenAPI specification as JSON bytes
func (s *Spec) JSON() ([]byte, error) {
	doc := s.Build()
	return json.MarshalIndent(doc, "", "  ")
}

// YAML returns the OpenAPI specification as YAML bytes
func (s *Spec) YAML() ([]byte, error) {
	doc := s.Build()
	return yaml.Marshal(doc)
}

// GenerateJSON writes the OpenAPI specification to a JSON file
func (s *Spec) GenerateJSON(filename string) error {
	data, err := s.JSON()
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// GenerateYAML writes the OpenAPI specification to a YAML file
func (s *Spec) GenerateYAML(filename string) error {
	data, err := s.YAML()
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// PathBuilder builds operations for a specific path
type PathBuilder struct {
	spec *Spec
	path string
	item *PathItem
}

// GET adds a GET operation to the path
func (pb *PathBuilder) GET(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Get = builder.build(opts...)
	return pb
}

// POST adds a POST operation to the path
func (pb *PathBuilder) POST(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Post = builder.build(opts...)
	return pb
}

// PUT adds a PUT operation to the path
func (pb *PathBuilder) PUT(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Put = builder.build(opts...)
	return pb
}

// PATCH adds a PATCH operation to the path
func (pb *PathBuilder) PATCH(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Patch = builder.build(opts...)
	return pb
}

// DELETE adds a DELETE operation to the path
func (pb *PathBuilder) DELETE(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Delete = builder.build(opts...)
	return pb
}

// OPTIONS adds an OPTIONS operation to the path
func (pb *PathBuilder) OPTIONS(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Options = builder.build(opts...)
	return pb
}

// HEAD adds a HEAD operation to the path
func (pb *PathBuilder) HEAD(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Head = builder.build(opts...)
	return pb
}

// TRACE adds a TRACE operation to the path
func (pb *PathBuilder) TRACE(opts ...OperationOption) *PathBuilder {
	builder := newOperationBuilder()
	pb.item.Trace = builder.build(opts...)
	return pb
}

// WithPathParameters adds common parameters to all operations on this path
func (pb *PathBuilder) WithPathParameters(params ...*Parameter) *PathBuilder {
	pb.item.Parameters = append(pb.item.Parameters, params...)
	return pb
}

// BearerAuth creates a Bearer authentication security scheme
func BearerAuth() *SecurityScheme {
	return &SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "JWT",
	}
}

// BasicAuth creates a Basic authentication security scheme
func BasicAuth() *SecurityScheme {
	return &SecurityScheme{
		Type:   "http",
		Scheme: "basic",
	}
}

// APIKeyAuth creates an API Key authentication security scheme
func APIKeyAuth(name string, in ParameterLocation) *SecurityScheme {
	return &SecurityScheme{
		Type: "apiKey",
		Name: name,
		In:   string(in),
	}
}

// OAuth2AuthImplicit creates an OAuth2 implicit flow security scheme
func OAuth2AuthImplicit(authURL string, scopes map[string]string) *SecurityScheme {
	return &SecurityScheme{
		Type: "oauth2",
		Flows: &OAuthFlows{
			Implicit: &OAuthFlow{
				AuthorizationURL: authURL,
				Scopes:           scopes,
			},
		},
	}
}

// OAuth2AuthCode creates an OAuth2 authorization code flow security scheme
func OAuth2AuthCode(authURL, tokenURL string, scopes map[string]string) *SecurityScheme {
	return &SecurityScheme{
		Type: "oauth2",
		Flows: &OAuthFlows{
			AuthorizationCode: &OAuthFlow{
				AuthorizationURL: authURL,
				TokenURL:         tokenURL,
				Scopes:           scopes,
			},
		},
	}
}

// OAuth2ClientCredentials creates an OAuth2 client credentials flow security scheme
func OAuth2ClientCredentials(tokenURL string, scopes map[string]string) *SecurityScheme {
	return &SecurityScheme{
		Type: "oauth2",
		Flows: &OAuthFlows{
			ClientCredentials: &OAuthFlow{
				TokenURL: tokenURL,
				Scopes:   scopes,
			},
		},
	}
}

// OAuth2Password creates an OAuth2 password flow security scheme
func OAuth2Password(tokenURL string, scopes map[string]string) *SecurityScheme {
	return &SecurityScheme{
		Type: "oauth2",
		Flows: &OAuthFlows{
			Password: &OAuthFlow{
				TokenURL: tokenURL,
				Scopes:   scopes,
			},
		},
	}
}

// OpenIDConnect creates an OpenID Connect security scheme
func OpenIDConnect(openIDConnectURL string) *SecurityScheme {
	return &SecurityScheme{
		Type:             "openIdConnect",
		OpenIDConnectURL: openIDConnectURL,
	}
}

// NewSecurityRequirement creates a security requirement
func NewSecurityRequirement(schemeName string, scopes ...string) SecurityRequirement {
	return SecurityRequirement{
		schemeName: scopes,
	}
}
