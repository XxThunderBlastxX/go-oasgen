// Package gin provides a Gin framework adapter for go-oasgen.
package gin

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xxthunderblastxx/go-oasgen/openapi"
)

// Adapter wraps a Gin router and provides OpenAPI documentation capabilities
type Adapter struct {
	router          *gin.Engine
	spec            *openapi.Spec
	pendingPaths    map[string]map[string][]openapi.OperationOption // path -> method -> options
	basePath        string
	defaultTags     []string
	defaultSecurity []openapi.SecurityRequirement
}

// New creates a new Gin adapter with an OpenAPI specification
func New(router *gin.Engine, opts ...openapi.SpecOption) *Adapter {
	return &Adapter{
		router:       router,
		spec:         openapi.New(opts...),
		pendingPaths: make(map[string]map[string][]openapi.OperationOption),
	}
}

// Doc returns a function that wraps a Gin handler and registers its documentation
// This enables the fluent API pattern:
//
//	r.GET("/users/:id",
//	    spec.Doc(
//	        openapi.Summary("Get user by ID"),
//	        openapi.PathParam("id", openapi.Integer, "User ID"),
//	    )(GetUser),
//	)
func (a *Adapter) Doc(opts ...openapi.OperationOption) func(gin.HandlerFunc) gin.HandlerFunc {
	// Merge default tags if set
	if len(a.defaultTags) > 0 {
		opts = append([]openapi.OperationOption{openapi.Tags(a.defaultTags...)}, opts...)
	}

	// Merge default security if set
	for _, sec := range a.defaultSecurity {
		for name, scopes := range sec {
			opts = append([]openapi.OperationOption{openapi.Security(name, scopes...)}, opts...)
		}
	}

	return func(handler gin.HandlerFunc) gin.HandlerFunc {
		// Store the options to be registered when we know the path and method
		// This is a workaround since Gin doesn't give us the path at middleware time
		return func(c *gin.Context) {
			// Get the matched route path (e.g., /users/:id)
			path := c.FullPath()
			method := c.Request.Method

			// Convert Gin path params to OpenAPI format (:id -> {id})
			oasPath := convertGinPath(path)

			// Register the path if not already done
			a.registerPath(oasPath, method, opts)

			handler(c)
		}
	}
}

// DocStatic registers documentation for a path statically (without middleware)
// Use this when you want to register documentation without going through the handler
func (a *Adapter) DocStatic(method, path string, opts ...openapi.OperationOption) *Adapter {
	oasPath := convertGinPath(path)
	a.registerPath(oasPath, method, opts)
	return a
}

// Group creates a new adapter group with shared options
func (a *Adapter) Group(basePath string, opts ...openapi.OperationOption) *AdapterGroup {
	return &AdapterGroup{
		adapter:  a,
		basePath: basePath,
		options:  opts,
	}
}

// WithTags sets default tags for all operations registered through this adapter
func (a *Adapter) WithTags(tags ...string) *Adapter {
	a.defaultTags = tags
	return a
}

// WithSecurity sets default security for all operations registered through this adapter
func (a *Adapter) WithSecurity(requirements ...openapi.SecurityRequirement) *Adapter {
	a.defaultSecurity = requirements
	return a
}

// SecurityScheme adds a security scheme to the specification
func (a *Adapter) SecurityScheme(name string, scheme *openapi.SecurityScheme) *Adapter {
	a.spec.SecurityScheme(name, scheme)
	return a
}

// Schema registers a schema component
func (a *Adapter) Schema(name string, v any) *Adapter {
	a.spec.Schema(name, v)
	return a
}

// AddServer adds a server to the specification
func (a *Adapter) AddServer(url, description string) *Adapter {
	a.spec.AddServer(url, description)
	return a
}

// AddTag adds a tag to the specification
func (a *Adapter) AddTag(name, description string) *Adapter {
	a.spec.AddTag(name, description)
	return a
}

// Spec returns the underlying OpenAPI spec
func (a *Adapter) Spec() *openapi.Spec {
	return a.spec
}

// Build finalizes and returns the OpenAPI document
func (a *Adapter) Build() *openapi.OpenAPI {
	return a.spec.Build()
}

// JSON returns the OpenAPI specification as JSON bytes
func (a *Adapter) JSON() ([]byte, error) {
	return a.spec.JSON()
}

// YAML returns the OpenAPI specification as YAML bytes
func (a *Adapter) YAML() ([]byte, error) {
	return a.spec.YAML()
}

// GenerateJSON writes the OpenAPI specification to a JSON file
func (a *Adapter) GenerateJSON(filename string) error {
	return a.spec.GenerateJSON(filename)
}

// GenerateYAML writes the OpenAPI specification to a YAML file
func (a *Adapter) GenerateYAML(filename string) error {
	return a.spec.GenerateYAML(filename)
}

// ServeJSON serves the OpenAPI specification as JSON at the given path
func (a *Adapter) ServeJSON(path string) {
	a.router.GET(path, func(c *gin.Context) {
		data, err := a.JSON()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	})
}

// ServeYAML serves the OpenAPI specification as YAML at the given path
func (a *Adapter) ServeYAML(path string) {
	a.router.GET(path, func(c *gin.Context) {
		data, err := a.YAML()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/x-yaml", data)
	})
}

// ServeSwaggerUI serves a Swagger UI at the given path
func (a *Adapter) ServeSwaggerUI(path string) {
	a.ServeSwaggerUIWithSpec(path, path+"/openapi.json")
}

// ServeSwaggerUIWithSpec serves a Swagger UI at the given path with a custom spec URL
func (a *Adapter) ServeSwaggerUIWithSpec(uiPath, specURL string) {
	// Serve the spec
	a.ServeJSON(specURL)

	// Serve Swagger UI
	a.router.GET(uiPath, func(c *gin.Context) {
		html := generateSwaggerUIHTML(specURL)
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	})
}

// registerPath registers an operation for a path and method
func (a *Adapter) registerPath(path, method string, opts []openapi.OperationOption) {
	pb := a.spec.Path(path)

	switch strings.ToUpper(method) {
	case http.MethodGet:
		pb.GET(opts...)
	case http.MethodPost:
		pb.POST(opts...)
	case http.MethodPut:
		pb.PUT(opts...)
	case http.MethodPatch:
		pb.PATCH(opts...)
	case http.MethodDelete:
		pb.DELETE(opts...)
	case http.MethodOptions:
		pb.OPTIONS(opts...)
	case http.MethodHead:
		pb.HEAD(opts...)
	case http.MethodTrace:
		pb.TRACE(opts...)
	}
}

// AdapterGroup represents a group of routes with shared options
type AdapterGroup struct {
	adapter  *Adapter
	basePath string
	options  []openapi.OperationOption
}

// Doc returns a function that wraps a Gin handler with group options
func (g *AdapterGroup) Doc(opts ...openapi.OperationOption) func(gin.HandlerFunc) gin.HandlerFunc {
	// Merge group options with operation-specific options
	mergedOpts := append(g.options, opts...)
	return g.adapter.Doc(mergedOpts...)
}

// DocStatic registers documentation for a path statically with group options
func (g *AdapterGroup) DocStatic(method, path string, opts ...openapi.OperationOption) *AdapterGroup {
	fullPath := g.basePath + path
	mergedOpts := append(g.options, opts...)
	g.adapter.DocStatic(method, fullPath, mergedOpts...)
	return g
}

// convertGinPath converts Gin path parameters to OpenAPI format
// e.g., /users/:id -> /users/{id}
func convertGinPath(ginPath string) string {
	result := ginPath
	for {
		start := strings.Index(result, ":")
		if start == -1 {
			break
		}

		// Find the end of the parameter name
		end := start + 1
		for end < len(result) && result[end] != '/' {
			end++
		}

		paramName := result[start+1 : end]
		result = result[:start] + "{" + paramName + "}" + result[end:]
	}

	// Also handle *param wildcard parameters
	for {
		start := strings.Index(result, "*")
		if start == -1 {
			break
		}

		end := start + 1
		for end < len(result) && result[end] != '/' {
			end++
		}

		paramName := result[start+1 : end]
		result = result[:start] + "{" + paramName + "}" + result[end:]
	}

	return result
}

// generateSwaggerUIHTML generates the HTML for Swagger UI
func generateSwaggerUIHTML(specURL string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "` + specURL + `",
                dom_id: '#swagger-ui',
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIBundle.SwaggerUIStandalonePreset
                ],
                layout: "BaseLayout"
            });
        }
    </script>
</body>
</html>`
}
