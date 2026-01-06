package openapi

import (
	"encoding/json"
	"testing"
	"time"
)

// Test models
type TestUser struct {
	ID        int       `json:"id" oas:"description=User ID,example=1"`
	Name      string    `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email     string    `json:"email" oas:"format=email,required"`
	Role      string    `json:"role" oas:"enum=admin|user|guest,default=user"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at" oas:"format=date-time,readOnly"`
}

type TestError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type TestCreateRequest struct {
	Name  string `json:"name" oas:"required"`
	Email string `json:"email" oas:"required,format=email"`
}

func TestNew(t *testing.T) {
	spec := New(
		Title("Test API"),
		Version("1.0.0"),
		SpecDescription("A test API"),
	)

	if spec == nil {
		t.Fatal("Expected spec to be created")
	}

	doc := spec.Build()
	if doc.Info.Title != "Test API" {
		t.Errorf("Expected title 'Test API', got '%s'", doc.Info.Title)
	}
	if doc.Info.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", doc.Info.Version)
	}
	if doc.Info.Description != "A test API" {
		t.Errorf("Expected description 'A test API', got '%s'", doc.Info.Description)
	}
	if doc.OpenAPI != "3.0.3" {
		t.Errorf("Expected OpenAPI version '3.0.3', got '%s'", doc.OpenAPI)
	}
}

func TestSpecOptions(t *testing.T) {
	spec := New(
		Title("Test API"),
		Version("2.0.0"),
		SpecDescription("Test Description"),
		TermsOfService("https://example.com/terms"),
		ContactInfo("Support", "support@example.com", "https://example.com"),
		LicenseInfo("MIT", "https://opensource.org/licenses/MIT"),
		ServerInfo("https://api.example.com", "Production"),
		TagInfo("users", "User operations"),
	)

	doc := spec.Build()

	// Check contact
	if doc.Info.Contact == nil {
		t.Fatal("Expected contact to be set")
	}
	if doc.Info.Contact.Name != "Support" {
		t.Errorf("Expected contact name 'Support', got '%s'", doc.Info.Contact.Name)
	}
	if doc.Info.Contact.Email != "support@example.com" {
		t.Errorf("Expected contact email 'support@example.com', got '%s'", doc.Info.Contact.Email)
	}

	// Check license
	if doc.Info.License == nil {
		t.Fatal("Expected license to be set")
	}
	if doc.Info.License.Name != "MIT" {
		t.Errorf("Expected license name 'MIT', got '%s'", doc.Info.License.Name)
	}

	// Check servers
	if len(doc.Servers) != 1 {
		t.Fatalf("Expected 1 server, got %d", len(doc.Servers))
	}
	if doc.Servers[0].URL != "https://api.example.com" {
		t.Errorf("Expected server URL 'https://api.example.com', got '%s'", doc.Servers[0].URL)
	}

	// Check tags
	if len(doc.Tags) != 1 {
		t.Fatalf("Expected 1 tag, got %d", len(doc.Tags))
	}
	if doc.Tags[0].Name != "users" {
		t.Errorf("Expected tag name 'users', got '%s'", doc.Tags[0].Name)
	}
}

func TestPathBuilder(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/users/{id}").
		GET(
			OperationID("getUser"),
			Summary("Get user by ID"),
			Description("Retrieves a user"),
			Tags("users"),
			PathParam("id", Integer, "User ID"),
			Response(200, TestUser{}, "User found"),
			Response(404, TestError{}, "User not found"),
		).
		DELETE(
			OperationID("deleteUser"),
			Summary("Delete user"),
			PathParam("id", Integer, "User ID"),
			ResponseEmpty(204, "User deleted"),
		)

	doc := spec.Build()

	pathItem, exists := doc.Paths["/users/{id}"]
	if !exists {
		t.Fatal("Expected path '/users/{id}' to exist")
	}

	// Check GET operation
	if pathItem.Get == nil {
		t.Fatal("Expected GET operation")
	}
	if pathItem.Get.OperationID != "getUser" {
		t.Errorf("Expected operation ID 'getUser', got '%s'", pathItem.Get.OperationID)
	}
	if pathItem.Get.Summary != "Get user by ID" {
		t.Errorf("Expected summary 'Get user by ID', got '%s'", pathItem.Get.Summary)
	}
	if len(pathItem.Get.Tags) != 1 || pathItem.Get.Tags[0] != "users" {
		t.Errorf("Expected tags ['users'], got %v", pathItem.Get.Tags)
	}
	if len(pathItem.Get.Parameters) != 1 {
		t.Fatalf("Expected 1 parameter, got %d", len(pathItem.Get.Parameters))
	}
	if pathItem.Get.Parameters[0].Name != "id" {
		t.Errorf("Expected parameter name 'id', got '%s'", pathItem.Get.Parameters[0].Name)
	}
	if pathItem.Get.Parameters[0].In != "path" {
		t.Errorf("Expected parameter in 'path', got '%s'", pathItem.Get.Parameters[0].In)
	}
	if !pathItem.Get.Parameters[0].Required {
		t.Error("Expected path parameter to be required")
	}

	// Check responses
	if len(pathItem.Get.Responses) != 2 {
		t.Fatalf("Expected 2 responses, got %d", len(pathItem.Get.Responses))
	}
	if _, exists := pathItem.Get.Responses["200"]; !exists {
		t.Error("Expected 200 response")
	}
	if _, exists := pathItem.Get.Responses["404"]; !exists {
		t.Error("Expected 404 response")
	}

	// Check DELETE operation
	if pathItem.Delete == nil {
		t.Fatal("Expected DELETE operation")
	}
	if pathItem.Delete.OperationID != "deleteUser" {
		t.Errorf("Expected operation ID 'deleteUser', got '%s'", pathItem.Delete.OperationID)
	}
}

func TestSecuritySchemes(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.SecurityScheme("bearerAuth", BearerAuth())
	spec.SecurityScheme("apiKey", APIKeyAuth("X-API-Key", InHeader))
	spec.SecurityScheme("basic", BasicAuth())

	doc := spec.Build()

	if doc.Components == nil {
		t.Fatal("Expected components to exist")
	}
	if len(doc.Components.SecuritySchemes) != 3 {
		t.Fatalf("Expected 3 security schemes, got %d", len(doc.Components.SecuritySchemes))
	}

	// Check bearer auth
	bearer := doc.Components.SecuritySchemes["bearerAuth"]
	if bearer == nil {
		t.Fatal("Expected bearerAuth scheme")
	}
	if bearer.Type != "http" {
		t.Errorf("Expected type 'http', got '%s'", bearer.Type)
	}
	if bearer.Scheme != "bearer" {
		t.Errorf("Expected scheme 'bearer', got '%s'", bearer.Scheme)
	}

	// Check API key auth
	apiKey := doc.Components.SecuritySchemes["apiKey"]
	if apiKey == nil {
		t.Fatal("Expected apiKey scheme")
	}
	if apiKey.Type != "apiKey" {
		t.Errorf("Expected type 'apiKey', got '%s'", apiKey.Type)
	}
	if apiKey.Name != "X-API-Key" {
		t.Errorf("Expected name 'X-API-Key', got '%s'", apiKey.Name)
	}
	if apiKey.In != "header" {
		t.Errorf("Expected in 'header', got '%s'", apiKey.In)
	}

	// Check basic auth
	basic := doc.Components.SecuritySchemes["basic"]
	if basic == nil {
		t.Fatal("Expected basic scheme")
	}
	if basic.Type != "http" {
		t.Errorf("Expected type 'http', got '%s'", basic.Type)
	}
	if basic.Scheme != "basic" {
		t.Errorf("Expected scheme 'basic', got '%s'", basic.Scheme)
	}
}

func TestRequestBody(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/users").
		POST(
			OperationID("createUser"),
			RequestBody(TestCreateRequest{}, "User data", true),
			Response(201, TestUser{}, "User created"),
		)

	doc := spec.Build()

	pathItem := doc.Paths["/users"]
	if pathItem == nil || pathItem.Post == nil {
		t.Fatal("Expected POST /users")
	}

	reqBody := pathItem.Post.RequestBody
	if reqBody == nil {
		t.Fatal("Expected request body")
	}
	if reqBody.Description != "User data" {
		t.Errorf("Expected description 'User data', got '%s'", reqBody.Description)
	}
	if !reqBody.Required {
		t.Error("Expected required to be true")
	}
	if reqBody.Content["application/json"] == nil {
		t.Error("Expected application/json content type")
	}
}

func TestQueryParameters(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/users").
		GET(
			QueryParam("status", String, "Filter by status"),
			QueryParamOptional("page", Integer, "Page number"),
			QueryParamWithDefault("limit", Integer, "Items per page", 20),
		)

	doc := spec.Build()

	params := doc.Paths["/users"].Get.Parameters
	if len(params) != 3 {
		t.Fatalf("Expected 3 parameters, got %d", len(params))
	}

	// Check required param
	if params[0].Name != "status" || !params[0].Required {
		t.Error("Expected required 'status' parameter")
	}

	// Check optional param
	if params[1].Name != "page" || params[1].Required {
		t.Error("Expected optional 'page' parameter")
	}

	// Check param with default
	if params[2].Name != "limit" || params[2].Schema.Default != 20 {
		t.Error("Expected 'limit' parameter with default 20")
	}
}

func TestOperationSecurity(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))
	spec.SecurityScheme("bearerAuth", BearerAuth())

	spec.Path("/protected").
		GET(
			Security("bearerAuth"),
			Response(200, TestUser{}, "Success"),
		)

	spec.Path("/public").
		GET(
			NoSecurity(),
			Response(200, TestUser{}, "Success"),
		)

	doc := spec.Build()

	// Check protected endpoint
	protectedOp := doc.Paths["/protected"].Get
	if len(protectedOp.Security) != 1 {
		t.Fatalf("Expected 1 security requirement, got %d", len(protectedOp.Security))
	}
	if _, exists := protectedOp.Security[0]["bearerAuth"]; !exists {
		t.Error("Expected bearerAuth security requirement")
	}

	// Check public endpoint
	publicOp := doc.Paths["/public"].Get
	if len(publicOp.Security) != 1 {
		t.Fatalf("Expected 1 security requirement (empty), got %d", len(publicOp.Security))
	}
	if len(publicOp.Security[0]) != 0 {
		t.Error("Expected empty security requirement for public endpoint")
	}
}

func TestJSONGeneration(t *testing.T) {
	spec := New(
		Title("Test API"),
		Version("1.0.0"),
	)

	spec.Path("/users").
		GET(
			Summary("List users"),
			Response(200, []TestUser{}, "Success"),
		)

	jsonBytes, err := spec.JSON()
	if err != nil {
		t.Fatalf("Failed to generate JSON: %v", err)
	}

	// Verify it's valid JSON
	var doc OpenAPI
	if err := json.Unmarshal(jsonBytes, &doc); err != nil {
		t.Fatalf("Generated invalid JSON: %v", err)
	}

	if doc.Info.Title != "Test API" {
		t.Errorf("Expected title 'Test API', got '%s'", doc.Info.Title)
	}
}

func TestYAMLGeneration(t *testing.T) {
	spec := New(
		Title("Test API"),
		Version("1.0.0"),
	)

	spec.Path("/health").
		GET(
			Summary("Health check"),
			ResponseEmpty(200, "OK"),
		)

	yamlBytes, err := spec.YAML()
	if err != nil {
		t.Fatalf("Failed to generate YAML: %v", err)
	}

	// Basic check that YAML was generated
	if len(yamlBytes) == 0 {
		t.Error("Expected non-empty YAML output")
	}

	// Check for expected content
	yamlStr := string(yamlBytes)
	if !contains(yamlStr, "openapi:") {
		t.Error("Expected YAML to contain 'openapi:'")
	}
	if !contains(yamlStr, "title: Test API") {
		t.Error("Expected YAML to contain 'title: Test API'")
	}
}

func TestSchemaRegistration(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Schema("User", TestUser{})
	spec.Schema("Error", TestError{})

	doc := spec.Build()

	if doc.Components == nil || doc.Components.Schemas == nil {
		t.Fatal("Expected schemas to be registered")
	}

	if len(doc.Components.Schemas) != 2 {
		t.Errorf("Expected 2 schemas, got %d", len(doc.Components.Schemas))
	}

	userSchema := doc.Components.Schemas["User"]
	if userSchema == nil {
		t.Fatal("Expected User schema")
	}
	if userSchema.Type != "object" {
		t.Errorf("Expected type 'object', got '%s'", userSchema.Type)
	}
	if userSchema.Properties["id"] == nil {
		t.Error("Expected 'id' property in User schema")
	}
}

func TestDeprecatedOperation(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/old-endpoint").
		GET(
			Summary("Old endpoint"),
			Deprecated(),
			Response(200, TestUser{}, "Success"),
		)

	doc := spec.Build()

	if !doc.Paths["/old-endpoint"].Get.Deprecated {
		t.Error("Expected operation to be marked as deprecated")
	}
}

func TestMultipleTags(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/users/{id}/posts").
		GET(
			Tags("users", "posts"),
			Response(200, nil, "Success"),
		)

	doc := spec.Build()

	tags := doc.Paths["/users/{id}/posts"].Get.Tags
	if len(tags) != 2 {
		t.Fatalf("Expected 2 tags, got %d", len(tags))
	}
	if tags[0] != "users" || tags[1] != "posts" {
		t.Errorf("Expected tags ['users', 'posts'], got %v", tags)
	}
}

func TestHeaderAndCookieParams(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/test").
		GET(
			HeaderParam("X-Request-ID", String, "Request ID"),
			HeaderParamOptional("X-Correlation-ID", String, "Correlation ID"),
			CookieParam("session", String, "Session token"),
			Response(200, nil, "Success"),
		)

	doc := spec.Build()

	params := doc.Paths["/test"].Get.Parameters
	if len(params) != 3 {
		t.Fatalf("Expected 3 parameters, got %d", len(params))
	}

	// Check header param
	if params[0].In != "header" || params[0].Name != "X-Request-ID" {
		t.Error("Expected header parameter 'X-Request-ID'")
	}
	if !params[0].Required {
		t.Error("Expected X-Request-ID to be required")
	}

	// Check optional header param
	if params[1].In != "header" || params[1].Required {
		t.Error("Expected optional header parameter")
	}

	// Check cookie param
	if params[2].In != "cookie" || params[2].Name != "session" {
		t.Error("Expected cookie parameter 'session'")
	}
}

func TestResponseArray(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.Path("/users").
		GET(
			ResponseArray(200, TestUser{}, "List of users"),
		)

	doc := spec.Build()

	response := doc.Paths["/users"].Get.Responses["200"]
	if response == nil {
		t.Fatal("Expected 200 response")
	}

	content := response.Content["application/json"]
	if content == nil {
		t.Fatal("Expected application/json content")
	}

	schema := content.Schema
	if schema.Type != "array" {
		t.Errorf("Expected array type, got '%s'", schema.Type)
	}
	if schema.Items == nil {
		t.Error("Expected items schema")
	}
}

func TestGlobalSecurity(t *testing.T) {
	spec := New(Title("Test API"), Version("1.0.0"))

	spec.SecurityScheme("bearerAuth", BearerAuth())
	spec.GlobalSecurity(NewSecurityRequirement("bearerAuth"))

	doc := spec.Build()

	if len(doc.Security) != 1 {
		t.Fatalf("Expected 1 global security requirement, got %d", len(doc.Security))
	}
	if _, exists := doc.Security[0]["bearerAuth"]; !exists {
		t.Error("Expected bearerAuth in global security")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
