package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	oasgin "github.com/xxthunderblastxx/go-oasgen/adapters/gin"
	"github.com/xxthunderblastxx/go-oasgen/openapi"
)

// Domain Models

type User struct {
	ID        int       `json:"id" oas:"description=Unique user identifier,example=1"`
	Name      string    `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email     string    `json:"email" oas:"format=email,required"`
	Role      string    `json:"role" oas:"enum=admin|user|guest,default=user"`
	CreatedAt time.Time `json:"created_at" oas:"format=date-time,readOnly"`
}

type CreateUserRequest struct {
	Name  string `json:"name" oas:"required,minLength=1,maxLength=100"`
	Email string `json:"email" oas:"format=email,required"`
	Role  string `json:"role" oas:"enum=admin|user|guest,default=user"`
}

type UpdateUserRequest struct {
	Name  string `json:"name,omitempty" oas:"minLength=1,maxLength=100"`
	Email string `json:"email,omitempty" oas:"format=email"`
	Role  string `json:"role,omitempty" oas:"enum=admin|user|guest"`
}

type Error struct {
	Code    int    `json:"code" oas:"description=Error code,example=404"`
	Message string `json:"message" oas:"description=Error message,example=Resource not found"`
}

type PaginatedUsers struct {
	Data       []User `json:"data"`
	Total      int    `json:"total" oas:"description=Total number of users"`
	Page       int    `json:"page" oas:"description=Current page number"`
	PerPage    int    `json:"per_page" oas:"description=Number of items per page"`
	TotalPages int    `json:"total_pages" oas:"description=Total number of pages"`
}

// Reusable documentation components
var (
	AuthRequired = openapi.Security("bearerAuth")
	UserResponse = openapi.Response(200, User{}, "User retrieved successfully")
	NotFound     = openapi.Response(404, Error{}, "Resource not found")
	BadRequest   = openapi.Response(400, Error{}, "Invalid request parameters")
	Unauthorized = openapi.Response(401, Error{}, "Authentication required")
)

// Handlers

func GetUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, User{
		ID:        1,
		Name:      "John Doe",
		Email:     "john@example.com",
		Role:      "user",
		CreatedAt: time.Now(),
	})
	_ = id // Use the parameter
}

func ListUsers(c *gin.Context) {
	c.JSON(http.StatusOK, PaginatedUsers{
		Data: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "user", CreatedAt: time.Now()},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "admin", CreatedAt: time.Now()},
		},
		Total:      2,
		Page:       1,
		PerPage:    10,
		TotalPages: 1,
	})
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Error{Code: 400, Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, User{
		ID:        3,
		Name:      req.Name,
		Email:     req.Email,
		Role:      req.Role,
		CreatedAt: time.Now(),
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Error{Code: 400, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, User{
		ID:        1,
		Name:      req.Name,
		Email:     req.Email,
		Role:      req.Role,
		CreatedAt: time.Now(),
	})
	_ = id
}

func DeleteUser(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func main() {
	r := gin.Default()

	// Create the OpenAPI spec with Gin adapter
	spec := oasgin.New(r,
		openapi.Title("User Management API"),
		openapi.Version("1.0.0"),
		openapi.SpecDescription("A comprehensive API for managing users with authentication and authorization"),
		openapi.ContactInfo("API Support", "support@example.com", "https://example.com/support"),
		openapi.LicenseInfo("MIT", "https://opensource.org/licenses/MIT"),
		openapi.ServerInfo("http://localhost:8080", "Development server"),
		openapi.ServerInfo("https://api.example.com", "Production server"),
		openapi.TagInfo("users", "User management operations"),
		openapi.TagInfo("auth", "Authentication operations"),
	)

	// Define security schemes
	spec.SecurityScheme("bearerAuth", openapi.BearerAuth())
	spec.SecurityScheme("apiKey", openapi.APIKeyAuth("X-API-Key", openapi.InHeader))

	// Register reusable schemas
	spec.Schema("User", User{})
	spec.Schema("Error", Error{})
	spec.Schema("CreateUserRequest", CreateUserRequest{})
	spec.Schema("UpdateUserRequest", UpdateUserRequest{})

	// Public endpoints (no auth required)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// User endpoints with documentation
	r.GET("/users/:id",
		spec.Doc(
			openapi.OperationID("getUserById"),
			openapi.Summary("Get user by ID"),
			openapi.Description("Retrieves a single user by their unique identifier"),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "The unique user ID"),
			AuthRequired,
			UserResponse,
			NotFound,
			Unauthorized,
		)(GetUser),
	)

	r.GET("/users",
		spec.Doc(
			openapi.OperationID("listUsers"),
			openapi.Summary("List all users"),
			openapi.Description("Retrieves a paginated list of all users"),
			openapi.Tags("users"),
			openapi.QueryParamOptional("page", openapi.Integer, "Page number (default: 1)"),
			openapi.QueryParamOptional("per_page", openapi.Integer, "Items per page (default: 10, max: 100)"),
			openapi.QueryParamOptional("search", openapi.String, "Search term for filtering users by name or email"),
			openapi.QueryParamOptional("role", openapi.String, "Filter by user role (admin, user, guest)"),
			AuthRequired,
			openapi.Response(200, PaginatedUsers{}, "List of users retrieved successfully"),
			Unauthorized,
		)(ListUsers),
	)

	r.POST("/users",
		spec.Doc(
			openapi.OperationID("createUser"),
			openapi.Summary("Create a new user"),
			openapi.Description("Creates a new user with the provided information"),
			openapi.Tags("users"),
			openapi.RequestBody(CreateUserRequest{}, "User data to create", true),
			AuthRequired,
			openapi.Response(201, User{}, "User created successfully"),
			BadRequest,
			Unauthorized,
		)(CreateUser),
	)

	r.PUT("/users/:id",
		spec.Doc(
			openapi.OperationID("updateUser"),
			openapi.Summary("Update a user"),
			openapi.Description("Updates an existing user with the provided information"),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "The unique user ID"),
			openapi.RequestBody(UpdateUserRequest{}, "User data to update", true),
			AuthRequired,
			UserResponse,
			NotFound,
			BadRequest,
			Unauthorized,
		)(UpdateUser),
	)

	r.DELETE("/users/:id",
		spec.Doc(
			openapi.OperationID("deleteUser"),
			openapi.Summary("Delete a user"),
			openapi.Description("Permanently deletes a user by their ID"),
			openapi.Tags("users"),
			openapi.PathParam("id", openapi.Integer, "The unique user ID"),
			AuthRequired,
			openapi.ResponseEmpty(204, "User deleted successfully"),
			NotFound,
			Unauthorized,
		)(DeleteUser),
	)

	// Using route groups with shared documentation
	adminGroup := spec.Group("/admin", openapi.Tags("admin"), openapi.Security("bearerAuth"))

	// Register admin routes statically (alternative to Doc wrapper)
	adminGroup.DocStatic("GET", "/users/stats",
		openapi.OperationID("getUserStats"),
		openapi.Summary("Get user statistics"),
		openapi.Description("Returns aggregate statistics about users"),
		openapi.Response(200, struct {
			TotalUsers  int `json:"total_users"`
			ActiveUsers int `json:"active_users"`
			AdminUsers  int `json:"admin_users"`
		}{}, "User statistics"),
	)

	// Serve OpenAPI specification
	spec.ServeJSON("/openapi.json")
	spec.ServeYAML("/openapi.yaml")
	spec.ServeSwaggerUI("/docs")

	// Generate spec files on startup
	if err := spec.GenerateJSON("openapi.json"); err != nil {
		panic(err)
	}
	if err := spec.GenerateYAML("openapi.yaml"); err != nil {
		panic(err)
	}

	// Start server
	r.Run(":8080")
}
