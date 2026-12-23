package notelink

import "github.com/gofiber/fiber/v3"

// Config holds the API documentation configuration
type Config struct {
	Title                string
	Description          string
	Version              string
	Host                 string
	BasePath             string
	AuthToken            string // Optional token pre-filled in the custom docs page. Only used when DocsMiddleware is set, because everyone who can open the page can read it
	DocsUI               string // UI to use for /api-docs endpoint: "scalar" (default) or "swagger"
	EnableValidation     bool   // Enable server-side validation (default: true)
	StrictTypeValidation bool   // Strict type checking vs coercion (default: false)
	DisableDocs          bool   // Do not serve anything under /api-docs, e.g. in production (default: false)
	EnableDebugRoutes    bool   // Serve /api-docs/metrics and /api-docs/indent (default: false)

	// DocsMiddleware runs before every /api-docs route. Use it to require authentication.
	DocsMiddleware []fiber.Handler
}

// Parameter represents an API parameter
type Parameter struct {
	Name        string
	In          string // "query", "path", "header"
	Type        string // e.g., "string", "number", "boolean"
	Description string
	Required    bool
}

// Endpoint represents a single API endpoint with schema and parameters
type Endpoint struct {
	Method         string
	Path           string
	Description    string
	Responses      map[string]string
	RequestSchema  interface{}
	ResponseSchema interface{}
	Parameters     []Parameter
	AuthRequired   bool // Indicates if authorization is required
}

// DocumentedRouteInput represents the input for registering a documented route
type DocumentedRouteInput struct {
	SchemasRequest  interface{}       `json:"schemasRequest"`
	SchemasResponse interface{}       `json:"schemasResponse"`
	Responses       map[string]string `json:"responses"`
	Handler         fiber.Handler     `json:"handler"`
	AuthRequired    *bool             `json:"authRequired"`
	Method          string            `json:"method"`
	Path            string            `json:"path"`
	Description     string            `json:"description"`
	Params          []Parameter       `json:"params"`
}
