// Example: Standalone usage of go-oasgen core library without any web framework
// This demonstrates how to use the library to generate OpenAPI specs programmatically.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/xxthunderblastxx/go-oasgen/openapi"
)

// Domain models
type User struct {
	ID        int       `json:"id" oas:"description=Unique user identifier,example=1"`
	Name      string    `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email     string    `json:"email" oas:"required,format=email"`
	Role      string    `json:"role" oas:"enum=admin|user|guest,default=user"`
	Active    bool      `json:"active" oas:"description=Whether the user is active"`
	CreatedAt time.Time `json:"created_at" oas:"format=date-time,readOnly"`
	UpdatedAt time.Time `json:"updated_at" oas:"format=date-time,readOnly"`
}

type CreateUserRequest struct {
	Name  string `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email string `json:"email" oas:"required,format=email"`
	Role  string `json:"role" oas:"enum=admin|user|guest,default=user"`
}

type UpdateUserRequest struct {
	Name  string `json:"name" oas:"minLength=1,maxLength=100"`
	Email string `json:"email" oas:"format=email"`
	Role  string `json:"role" oas:"enum=admin|user|guest"`
}

type Error struct {
	Code    int    `json:"code" oas:"description=Error code"`
	Message string `json:"message" oas:"description=Error message"`
	Details string `json:"details,omitempty" oas:"description=Additional error details"`
}

type PaginatedUsers struct {
	Data       []User `json:"data"`
	Total      int    `json:"total" oas:"description=Total number of users"`
	Page       int    `json:"page" oas:"description=Current page number"`
	PerPage    int    `json:"per_page" oas:"description=Number of items per page"`
	TotalPages int    `json:"total_pages" oas:"description=Total number of pages"`
}

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name" oas:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" oas:"required,minimum=0"`
	InStock     bool    `json:"in_stock"`
}

// Reusable documentation components
var (
	// Security
	AuthRequired = openapi.Security("bearerAuth")

	// Common responses
	UserResponse       = openapi.Response(200, User{}, "User retrieved successfully")
	UserCreatedResp    = openapi.Response(201, User{}, "User created successfully")
	UserListResponse   = openapi.Response(200, PaginatedUsers{}, "List of users")
	NotFoundResponse   = openapi.Response(404, Error{}, "Resource not found")
	BadRequestResponse = openapi.Response(400, Error{}, "Invalid request")
	UnauthorizedResp   = openapi.Response(401, Error{}, "Unauthorized")
	NoContentResponse  = openapi.ResponseEmpty(204, "Successfully deleted")
)

func main() {
	// Create a new OpenAPI specification
	spec := openapi.New(
		openapi.Title("User Management API"),
		openapi.Version("1.0.0"),
		openapi.SpecDescription("A comprehensive API for managing users and products"),
		openapi.TermsOfService("https://example.com/terms"),
		openapi.ContactInfo("API Support", "support@example.com", "https://example.com/support"),
		openapi.LicenseInfo("MIT", "https://opensource.org/licenses/MIT"),
		openapi.ServerInfo("https://api.example.com", "Production server"),
		openapi.ServerInfo("https://staging-api.example.com", "Staging server"),
		openapi.ServerInfo("http://localhost:8080", "Development server"),
		openapi.TagInfo("users", "User management operations"),
		openapi.TagInfo("products", "Product catalog operations"),
		openapi.TagInfo("auth", "Authentication operations"),
	)

	// Define security schemes
	spec.SecurityScheme("bearerAuth", openapi.BearerAuth())
	spec.SecurityScheme("apiKey", openapi.APIKeyAuth("X-API-Key", openapi.InHeader))
	spec.SecurityScheme("oauth2", openapi.OAuth2AuthCode(
		"https://example.com/oauth/authorize",
		"https://example.com/oauth/token",
		map[string]string{
			"read:users":  "Read user information",
			"write:users": "Create and update users",
			"admin":       "Full administrative access",
		},
	))

	// Register reusable schemas
	spec.Schema("User", User{})
	spec.Schema("CreateUserRequest", CreateUserRequest{})
	spec.Schema("UpdateUserRequest", UpdateUserRequest{})
	spec.Schema("Error", Error{})
	spec.Schema("PaginatedUsers", PaginatedUsers{})
	spec.Schema("Product", Product{})

	// ============================================
	// User endpoints
	// ============================================

	// List users
	spec.Path("/users").
		GET(
			openapi.OperationID("listUsers"),
			openapi.Summary("List all users"),
			openapi.Description("Returns a paginated list of all users. Supports filtering and sorting."),
			openapi.Tags("users"),
			openapi.QueryParamOptional("page", openapi.Integer, "Page number (default: 1)"),
			openapi.QueryParamOptional("per_page", openapi.Integer, "Items per page (default: 20, max: 100)"),
			openapi.QueryParamOptional("sort", openapi.String, "Sort field (e.g., 'name', '-created_at')"),
			openapi.QueryParamOptional("filter", openapi.String, "Filter expression"),
			openapi.QueryParamOptional("role", openapi.String, "Filter by role"),
			AuthRequired,
			UserListResponse,
			UnauthorizedResp,
		).
		POST(
			openapi.OperationID("createUser"),
			openapi.Summary("Create a new user"),
			openapi.Description("Creates a new user with the provided information."),
			openapi.Tags("users"),
			openapi.RequestBody(CreateUserRequest{}, "User data to create", true),
			AuthRequired,
			UserCreatedResp,
			BadRequestResponse,
			UnauthorizedResp,
		)

	// Get, update, delete user by ID
	spec.Path("/users/{id}").
		GET(
			openapi.OperationID("getUserById"),
			openapi.Summary("Get user by ID"),
			openapi.Description("Retrieves a single user by their unique identifier."),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "Unique user identifier"),
			AuthRequired,
			UserResponse,
			NotFoundResponse,
			UnauthorizedResp,
		).
		PUT(
			openapi.OperationID("updateUser"),
			openapi.Summary("Update user"),
			openapi.Description("Updates an existing user with the provided information."),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "Unique user identifier"),
			openapi.RequestBody(UpdateUserRequest{}, "User data to update", true),
			AuthRequired,
			UserResponse,
			NotFoundResponse,
			BadRequestResponse,
			UnauthorizedResp,
		).
		PATCH(
			openapi.OperationID("patchUser"),
			openapi.Summary("Partially update user"),
			openapi.Description("Partially updates an existing user. Only provided fields will be updated."),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "Unique user identifier"),
			openapi.RequestBody(UpdateUserRequest{}, "Partial user data to update", true),
			AuthRequired,
			UserResponse,
			NotFoundResponse,
			BadRequestResponse,
			UnauthorizedResp,
		).
		DELETE(
			openapi.OperationID("deleteUser"),
			openapi.Summary("Delete user"),
			openapi.Description("Permanently deletes a user. This action cannot be undone."),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "Unique user identifier"),
			AuthRequired,
			NoContentResponse,
			NotFoundResponse,
			UnauthorizedResp,
		)

	// User search
	spec.Path("/users/search").
		GET(
			openapi.OperationID("searchUsers"),
			openapi.Summary("Search users"),
			openapi.Description("Search for users using various criteria."),
			openapi.Tags("users"),
			openapi.QueryParam("q", openapi.String, "Search query"),
			openapi.QueryParamOptional("fields", openapi.String, "Fields to search in (comma-separated)"),
			AuthRequired,
			UserListResponse,
			UnauthorizedResp,
		)

	// ============================================
	// Product endpoints
	// ============================================

	spec.Path("/products").
		GET(
			openapi.OperationID("listProducts"),
			openapi.Summary("List all products"),
			openapi.Description("Returns a list of all products in the catalog."),
			openapi.Tags("products"),
			openapi.QueryParamOptional("category", openapi.String, "Filter by category"),
			openapi.QueryParamOptional("min_price", openapi.Number, "Minimum price filter"),
			openapi.QueryParamOptional("max_price", openapi.Number, "Maximum price filter"),
			openapi.QueryParamOptional("in_stock", openapi.Boolean, "Filter by stock availability"),
			openapi.ResponseArray(200, Product{}, "List of products"),
		).
		POST(
			openapi.OperationID("createProduct"),
			openapi.Summary("Create a new product"),
			openapi.Tags("products"),
			openapi.RequestBody(Product{}, "Product data", true),
			AuthRequired,
			openapi.Response(201, Product{}, "Product created"),
			BadRequestResponse,
			UnauthorizedResp,
		)

	spec.Path("/products/{id}").
		GET(
			openapi.OperationID("getProductById"),
			openapi.Summary("Get product by ID"),
			openapi.Tags("products"),
			openapi.PathParam("id", openapi.Integer, "Product ID"),
			openapi.Response(200, Product{}, "Product details"),
			NotFoundResponse,
		).
		PUT(
			openapi.OperationID("updateProduct"),
			openapi.Summary("Update product"),
			openapi.Tags("products"),
			openapi.PathParam("id", openapi.Integer, "Product ID"),
			openapi.RequestBody(Product{}, "Product data", true),
			AuthRequired,
			openapi.Response(200, Product{}, "Product updated"),
			NotFoundResponse,
			BadRequestResponse,
			UnauthorizedResp,
		).
		DELETE(
			openapi.OperationID("deleteProduct"),
			openapi.Summary("Delete product"),
			openapi.Tags("products"),
			openapi.PathParam("id", openapi.Integer, "Product ID"),
			AuthRequired,
			NoContentResponse,
			NotFoundResponse,
			UnauthorizedResp,
		)

	// ============================================
	// Authentication endpoints
	// ============================================

	spec.Path("/auth/login").
		POST(
			openapi.OperationID("login"),
			openapi.Summary("User login"),
			openapi.Description("Authenticate a user and receive an access token."),
			openapi.Tags("auth"),
			openapi.RequestBody(struct {
				Email    string `json:"email" oas:"required,format=email"`
				Password string `json:"password" oas:"required,format=password"`
			}{}, "Login credentials", true),
			openapi.Response(200, struct {
				AccessToken  string `json:"access_token"`
				RefreshToken string `json:"refresh_token"`
				ExpiresIn    int    `json:"expires_in"`
				TokenType    string `json:"token_type"`
			}{}, "Successful authentication"),
			openapi.Response(401, Error{}, "Invalid credentials"),
		)

	spec.Path("/auth/refresh").
		POST(
			openapi.OperationID("refreshToken"),
			openapi.Summary("Refresh access token"),
			openapi.Description("Get a new access token using a refresh token."),
			openapi.Tags("auth"),
			openapi.RequestBody(struct {
				RefreshToken string `json:"refresh_token" oas:"required"`
			}{}, "Refresh token", true),
			openapi.Response(200, struct {
				AccessToken string `json:"access_token"`
				ExpiresIn   int    `json:"expires_in"`
			}{}, "Token refreshed"),
			openapi.Response(401, Error{}, "Invalid refresh token"),
		)

	spec.Path("/auth/logout").
		POST(
			openapi.OperationID("logout"),
			openapi.Summary("User logout"),
			openapi.Description("Invalidate the current access token."),
			openapi.Tags("auth"),
			AuthRequired,
			NoContentResponse,
			UnauthorizedResp,
		)

	spec.Path("/auth/me").
		GET(
			openapi.OperationID("getCurrentUser"),
			openapi.Summary("Get current user"),
			openapi.Description("Returns the currently authenticated user's information."),
			openapi.Tags("auth", "users"),
			AuthRequired,
			UserResponse,
			UnauthorizedResp,
		)

	// ============================================
	// Generate the specification files
	// ============================================

	// Generate JSON specification
	if err := spec.GenerateJSON("openapi.json"); err != nil {
		log.Fatalf("Failed to generate JSON spec: %v", err)
	}
	fmt.Println("Generated openapi.json")

	// Generate YAML specification
	if err := spec.GenerateYAML("openapi.yaml"); err != nil {
		log.Fatalf("Failed to generate YAML spec: %v", err)
	}
	fmt.Println("Generated openapi.yaml")

	// You can also get the spec as bytes for other uses
	jsonBytes, _ := spec.JSON()
	fmt.Printf("\nGenerated OpenAPI spec (%d bytes)\n", len(jsonBytes))

	// Or access the OpenAPI document directly
	doc := spec.Build()
	fmt.Printf("API: %s v%s\n", doc.Info.Title, doc.Info.Version)
	fmt.Printf("Paths: %d\n", len(doc.Paths))
	fmt.Printf("Schemas: %d\n", len(doc.Components.Schemas))
	fmt.Printf("Security Schemes: %d\n", len(doc.Components.SecuritySchemes))
}
