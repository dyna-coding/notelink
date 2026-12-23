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
	resp, err := NewApiNote(config, testSecret).Fiber().Test(httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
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
		path   string
		config Config
		want   int
	}{
		{"docs on by default", "/api-docs", Config{}, http.StatusOK},
		{"spec on by default", "/api-docs/openapi.json", Config{}, http.StatusOK},
		{"metrics off by default", "/api-docs/metrics", Config{}, http.StatusNotFound},
		{"route list off by default", "/api-docs/indent", Config{}, http.StatusNotFound},
		{"metrics enabled", "/api-docs/metrics", Config{EnableDebugRoutes: true}, http.StatusOK},
		{"route list enabled", "/api-docs/indent", Config{EnableDebugRoutes: true}, http.StatusOK},
		{"docs disabled", "/api-docs", Config{DisableDocs: true}, http.StatusNotFound},
		{"spec disabled", "/api-docs/openapi.json", Config{DisableDocs: true}, http.StatusNotFound},
		{"docs protected", "/api-docs", Config{DocsMiddleware: deny}, http.StatusUnauthorized},
		{"docs protected, other case", "/API-DOCS/", Config{DocsMiddleware: deny}, http.StatusUnauthorized},
		{"spec protected", "/api-docs/openapi.json", Config{DocsMiddleware: deny}, http.StatusUnauthorized},
		{"metrics protected", "/api-docs/metrics", Config{DocsMiddleware: deny, EnableDebugRoutes: true}, http.StatusUnauthorized},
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
