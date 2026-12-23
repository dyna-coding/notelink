package notelink

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func getDocs(t *testing.T, config *Config, path string) (status int, body string) {
	t.Helper()
	resp, err := NewApiNote(config, testSecret).Fiber().Test(httptest.NewRequest(http.MethodGet, path, http.NoBody))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}
	return resp.StatusCode, string(data)
}

func TestDocsRouteAccess(t *testing.T) {
	deny := []fiber.Handler{func(c fiber.Ctx) error { return c.SendStatus(http.StatusUnauthorized) }}
	tests := []struct {
		name   string
		config Config
		path   string
		want   int
	}{
		{"docs on by default", Config{}, "/api-docs", http.StatusOK},
		{"spec on by default", Config{}, "/api-docs/openapi.json", http.StatusOK},
		{"metrics off by default", Config{}, "/api-docs/metrics", http.StatusNotFound},
		{"route list off by default", Config{}, "/api-docs/indent", http.StatusNotFound},
		{"metrics enabled", Config{EnableDebugRoutes: true}, "/api-docs/metrics", http.StatusOK},
		{"route list enabled", Config{EnableDebugRoutes: true}, "/api-docs/indent", http.StatusOK},
		{"docs disabled", Config{DisableDocs: true}, "/api-docs", http.StatusNotFound},
		{"spec disabled", Config{DisableDocs: true}, "/api-docs/openapi.json", http.StatusNotFound},
		{"docs protected", Config{DocsMiddleware: deny}, "/api-docs", http.StatusUnauthorized},
		{"docs protected, other case", Config{DocsMiddleware: deny}, "/API-DOCS/", http.StatusUnauthorized},
		{"spec protected", Config{DocsMiddleware: deny}, "/api-docs/openapi.json", http.StatusUnauthorized},
		{"metrics protected", Config{DocsMiddleware: deny, EnableDebugRoutes: true}, "/api-docs/metrics", http.StatusUnauthorized},
	}
	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := getDocs(t, &tt.config, tt.path); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestAuthTokenOnlyInProtectedDocs(t *testing.T) {
	const token = "docs-token-value"
	if _, body := getDocs(t, &Config{DocsUI: "custom", AuthToken: token}, "/api-docs"); strings.Contains(body, token) {
		t.Error("token must not be in a publicly readable page")
	}
	allow := []fiber.Handler{func(c fiber.Ctx) error { return c.Next() }}
	if _, body := getDocs(t, &Config{DocsUI: "custom", AuthToken: token, DocsMiddleware: allow}, "/api-docs"); !strings.Contains(body, token) {
		t.Error("token should be pre-filled when the docs are protected")
	}
}
