# go-oasgen

A Go library for generating OpenAPI 3.0 specifications programmatically. Framework-agnostic core with adapters for popular web frameworks.

[![Go Reference](https://pkg.go.dev/badge/github.com/xxthunderblastxx/go-oasgen.svg)](https://pkg.go.dev/github.com/xxthunderblastxx/go-oasgen)
[![Go Report Card](https://goreportcard.com/badge/github.com/xxthunderblastxx/go-oasgen)](https://goreportcard.com/report/github.com/xxthunderblastxx/go-oasgen)

## Features

- **Framework Agnostic Core**: Build OpenAPI specs programmatically without framework dependencies
- **Framework Adapters**: First-class support for Gin, Echo, and Fiber
- **Fluent API**: Intuitive, chainable API design
- **Reusable Components**: Define responses, security schemes, and parameters once, use everywhere
- **Type-Safe**: Leverage Go's type system for schema generation
- **Multiple Output Formats**: Generate both JSON and YAML specifications

## Architecture

```
┌─────────────────────────────────────┐
│   Core: OpenAPI Spec Builder        │  <- Framework agnostic
│   (Programmatic API)                │
└─────────────────────────────────────┘
              ↑
              │
    ┌─────────┴─────────┬─────────────┐
    │                   │             │
┌───┴────┐      ┌───────┴──┐   ┌──────┴───┐
│  Gin   │      │   Echo   │   │  Fiber   │  <- Framework adapters
│ Adapter│      │  Adapter │   │  Adapter │     (Middleware-based)
└────────┘      └──────────┘   └──────────┘
```

## Installation

```bash
go get github.com/xxthunderblastxx/go-oasgen
```

For framework-specific adapters:

```bash
# Gin adapter
go get github.com/xxthunderblastxx/go-oasgen/adapters/gin

# Echo adapter
go get github.com/xxthunderblastxx/go-oasgen/adapters/echo

# Fiber adapter
go get github.com/xxthunderblastxx/go-oasgen/adapters/fiber
```

## Quick Start

### Using the Core Library (Framework Agnostic)

```go
package main

import (
    "github.com/xxthunderblastxx/go-oasgen/openapi"
)

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

type Error struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

func main() {
    // Create a new OpenAPI spec
    spec := openapi.New(
        openapi.Title("My API"),
        openapi.Version("1.0.0"),
        openapi.Description("A sample API"),
    )

    // Define security scheme
    spec.SecurityScheme("bearerAuth", openapi.BearerAuth())

    // Define reusable components
    UserResponse := openapi.Response(200, User{}, "User retrieved successfully")
    NotFound := openapi.Response(404, Error{}, "Resource not found")
    AuthRequired := openapi.Security("bearerAuth")

    // Add paths
    spec.Path("/users/{id}").
        GET(
            openapi.OperationID("getUserById"),
            openapi.Summary("Get user by ID"),
            openapi.Description("Retrieves a user by their unique identifier"),
            openapi.PathParam("id", openapi.Integer, "User ID"),
            AuthRequired,
            UserResponse,
            NotFound,
        )

    spec.Path("/users").
        GET(
            openapi.OperationID("listUsers"),
            openapi.Summary("List all users"),
            openapi.QueryParam("limit", openapi.Integer, "Maximum number of users to return"),
            openapi.QueryParam("offset", openapi.Integer, "Number of users to skip"),
            openapi.Response(200, []User{}, "List of users"),
        ).
        POST(
            openapi.OperationID("createUser"),
            openapi.Summary("Create a new user"),
            openapi.RequestBody(User{}, "User to create", true),
            openapi.Response(201, User{}, "User created successfully"),
            openapi.Response(400, Error{}, "Invalid input"),
            AuthRequired,
        )

    // Generate specifications
    spec.GenerateJSON("openapi.json")
    spec.GenerateYAML("openapi.yaml")
}
```

### Using with Gin

```go
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/xxthunderblastxx/go-oasgen/openapi"
    oasgin "github.com/xxthunderblastxx/go-oasgen/adapters/gin"
)

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

type Error struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

// Reusable documentation
var (
    AuthRequired = openapi.Security("bearerAuth")
    UserResponse = openapi.Response(200, User{}, "User retrieved")
    NotFound     = openapi.Response(404, Error{}, "Not found")
)

func GetUser(c *gin.Context) {
    id := c.Param("id")
    c.JSON(http.StatusOK, User{ID: 1, Name: "John", Email: "john@example.com"})
}

func main() {
    r := gin.Default()

    // Create spec with Gin adapter
    spec := oasgin.New(r,
        openapi.Title("User API"),
        openapi.Version("1.0.0"),
    )

    // Define security scheme
    spec.SecurityScheme("bearerAuth", openapi.BearerAuth())

    // Register routes with documentation
    r.GET("/users/:id",
        spec.Doc(
            openapi.OperationID("getUserById"),
            openapi.Summary("Get user by ID"),
            openapi.PathParam("id", openapi.Integer, "User ID"),
            AuthRequired,
            UserResponse,
            NotFound,
        )(GetUser),
    )

    // Serve OpenAPI spec
    spec.ServeJSON("/openapi.json")
    spec.ServeYAML("/openapi.yaml")
    spec.ServeSwaggerUI("/docs")

    // Generate spec files
    spec.GenerateJSON("openapi.json")
    spec.GenerateYAML("openapi.yaml")

    r.Run(":8080")
}
```

### Using with Echo

```go
package main

import (
    "net/http"

    "github.com/labstack/echo/v4"
    "github.com/xxthunderblastxx/go-oasgen/openapi"
    oasecho "github.com/xxthunderblastxx/go-oasgen/adapters/echo"
)

func main() {
    e := echo.New()

    spec := oasecho.New(e,
        openapi.Title("User API"),
        openapi.Version("1.0.0"),
    )

    spec.SecurityScheme("bearerAuth", openapi.BearerAuth())

    e.GET("/users/:id",
        spec.Doc(
            openapi.Summary("Get user by ID"),
            openapi.PathParam("id", openapi.Integer, "User ID"),
            openapi.Response(200, User{}, "User retrieved"),
        )(func(c echo.Context) error {
            return c.JSON(http.StatusOK, User{ID: 1, Name: "John"})
        }),
    )

    spec.ServeJSON("/openapi.json")
    spec.ServeYAML("/openapi.yaml")

    e.Logger.Fatal(e.Start(":8080"))
}
```

### Using with Fiber

```go
package main

import (
    "github.com/gofiber/fiber/v2"
    "github.com/xxthunderblastxx/go-oasgen/openapi"
    oasfiber "github.com/xxthunderblastxx/go-oasgen/adapters/fiber"
)

func main() {
    app := fiber.New()

    spec := oasfiber.New(app,
        openapi.Title("User API"),
        openapi.Version("1.0.0"),
    )

    spec.SecurityScheme("bearerAuth", openapi.BearerAuth())

    app.Get("/users/:id",
        spec.Doc(
            openapi.Summary("Get user by ID"),
            openapi.PathParam("id", openapi.Integer, "User ID"),
            openapi.Response(200, User{}, "User retrieved"),
        )(func(c *fiber.Ctx) error {
            return c.JSON(User{ID: 1, Name: "John"})
        }),
    )

    spec.ServeJSON("/openapi.json")
    spec.ServeYAML("/openapi.yaml")

    app.Listen(":8080")
}
```

## API Reference

### Spec Options

```go
openapi.Title("API Title")                    // Set API title
openapi.Version("1.0.0")                      // Set API version
openapi.Description("API Description")        // Set API description
openapi.TermsOfService("https://...")         // Set terms of service URL
openapi.Contact("name", "email", "url")       // Set contact information
openapi.License("MIT", "https://...")         // Set license information
openapi.Server("https://api.example.com", "Production") // Add server
```

### Operation Options

```go
openapi.OperationID("uniqueOperationId")      // Set operation ID
openapi.Summary("Short summary")              // Set operation summary
openapi.Description("Detailed description")   // Set operation description
openapi.Tags("users", "admin")                // Add tags
openapi.Deprecated()                          // Mark as deprecated
```

### Parameters

```go
// Path parameters
openapi.PathParam("id", openapi.Integer, "Description")
openapi.PathParam("slug", openapi.String, "Description")

// Query parameters
openapi.QueryParam("limit", openapi.Integer, "Description")
openapi.QueryParamOptional("search", openapi.String, "Description")

// Header parameters
openapi.HeaderParam("X-Request-ID", openapi.String, "Description")

// Cookie parameters
openapi.CookieParam("session", openapi.String, "Description")
```

### Parameter Types

```go
openapi.String      // string
openapi.Integer     // integer (int64)
openapi.Int32       // integer (int32)
openapi.Number      // number (double)
openapi.Float       // number (float)
openapi.Boolean     // boolean
openapi.Array(type) // array of type
openapi.Object      // object (use with schema)
```

### Request Body

```go
openapi.RequestBody(StructType{}, "Description", required)
openapi.RequestBodyJSON(StructType{}, "Description", required)
openapi.RequestBodyForm(StructType{}, "Description", required)
openapi.RequestBodyMultipart(StructType{}, "Description", required)
```

### Responses

```go
openapi.Response(200, StructType{}, "Description")
openapi.ResponseEmpty(204, "No content")
openapi.ResponseArray(200, StructType{}, "Description")
openapi.ResponseHeaders(200, StructType{}, "Description", headers...)
```

### Security

```go
// Define security schemes
spec.SecurityScheme("bearerAuth", openapi.BearerAuth())
spec.SecurityScheme("apiKey", openapi.APIKeyAuth("X-API-Key", openapi.InHeader))
spec.SecurityScheme("oauth2", openapi.OAuth2Auth(flows...))
spec.SecurityScheme("basic", openapi.BasicAuth())

// Apply security to operations
openapi.Security("bearerAuth")
openapi.SecurityWithScopes("oauth2", "read:users", "write:users")
```

### Schema Customization

Use struct tags to customize generated schemas:

```go
type User struct {
    ID        int       `json:"id" oas:"description=User ID,example=1"`
    Name      string    `json:"name" oas:"required,minLength=1,maxLength=100"`
    Email     string    `json:"email" oas:"format=email,required"`
    Age       int       `json:"age" oas:"minimum=0,maximum=150"`
    Role      string    `json:"role" oas:"enum=admin|user|guest,default=user"`
    CreatedAt time.Time `json:"created_at" oas:"format=date-time,readOnly"`
}
```

### Grouping Routes

```go
// Create a route group with common options
usersGroup := spec.Group("/users",
    openapi.Tag("users"),
    openapi.Security("bearerAuth"),
)

usersGroup.GET("/{id}", getUser,
    openapi.Summary("Get user"),
    openapi.PathParam("id", openapi.Integer, "User ID"),
)

usersGroup.POST("", createUser,
    openapi.Summary("Create user"),
    openapi.RequestBody(CreateUserRequest{}, "User data", true),
)
```

## Advanced Usage

### Custom Schema Registration

```go
// Register a custom schema for reuse
spec.Schema("User", User{})
spec.Schema("Error", Error{})

// Reference the schema in responses
openapi.ResponseRef(200, "#/components/schemas/User", "User retrieved")
```

### Extending Schemas

```go
// Add additional properties to generated schemas
spec.ExtendSchema("User", func(schema *openapi.Schema) {
    schema.AddProperty("computed_field", openapi.String)
    schema.Description = "Extended user schema"
})
```

### Middleware Integration

```go
// The Doc() function returns a middleware-wrapped handler
r.GET("/users/:id",
    authMiddleware,
    loggingMiddleware,
    spec.Doc(
        openapi.Summary("Get user"),
    )(GetUser),
)
```

### Generating Spec at Build Time

```go
//go:generate go run gen/main.go

// gen/main.go
package main

func main() {
    spec := openapi.New(
        openapi.Title("My API"),
        openapi.Version("1.0.0"),
    )
    
    // ... define paths ...
    
    spec.GenerateJSON("api/openapi.json")
    spec.GenerateYAML("api/openapi.yaml")
}
```

## Project Structure

```
go-oasgen/
├── openapi/           # Core OpenAPI builder (framework agnostic)
│   ├── spec.go        # Main spec builder
│   ├── schema.go      # JSON Schema generation
│   ├── operation.go   # Operation builder
│   ├── parameter.go   # Parameter types
│   ├── response.go    # Response builder
│   ├── security.go    # Security schemes
│   ├── types.go       # OpenAPI types
│   └── generator.go   # JSON/YAML generation
├── adapters/          # Framework-specific adapters
│   ├── gin/           # Gin adapter
│   ├── echo/          # Echo adapter
│   └── fiber/         # Fiber adapter
├── examples/          # Usage examples
│   ├── gin/
│   ├── echo/
│   └── fiber/
└── internal/          # Internal utilities
    └── reflect/       # Reflection helpers for schema generation
```

## Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.