package notelink

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-that-is-at-least-32-characters"

func authTestInput(authRequired *bool) *DocumentedRouteInput {
	return &DocumentedRouteInput{
		Method:       "GET",
		Path:         "/private",
		AuthRequired: authRequired,
		Handler:      func(c fiber.Ctx) error { return c.SendString("ok") },
	}
}

func signTestToken(t *testing.T, secret string) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1"}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}
	return token
}

func requestStatus(t *testing.T, api *ApiNote, token string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/private", http.NoBody)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := api.Fiber().Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode
}

func TestAuthRequiredWithoutUseJWTIsProtected(t *testing.T) {
	required := true
	api := NewApiNote(&Config{}, testSecret)
	if err := api.DocumentedRoute(authTestInput(&required)); err != nil {
		t.Fatalf("DocumentedRoute: %v", err)
	}
	if got := requestStatus(t, api, ""); got != http.StatusUnauthorized {
		t.Errorf("without token: got %d, want 401", got)
	}
	if got := requestStatus(t, api, signTestToken(t, "wrong-secret")); got != http.StatusUnauthorized {
		t.Errorf("with forged token: got %d, want 401", got)
	}
	if got := requestStatus(t, api, signTestToken(t, testSecret)); got != http.StatusOK {
		t.Errorf("with valid token: got %d, want 200", got)
	}
}

func TestAuthRequiredWithoutSecretIsRejected(t *testing.T) {
	required := true
	api := NewApiNote(&Config{}, "")
	if err := api.DocumentedRoute(authTestInput(&required)); err == nil {
		t.Fatal("expected an error when auth is required but not configured")
	}
	if got := requestStatus(t, api, ""); got != http.StatusNotFound {
		t.Errorf("route should not be registered: got %d, want 404", got)
	}
}

func TestEmptySecretRejectsRequests(t *testing.T) {
	api := NewApiNote(&Config{}, "")
	api.UseJWT()
	if err := api.DocumentedRoute(authTestInput(nil)); err != nil {
		t.Fatalf("DocumentedRoute: %v", err)
	}
	if got := requestStatus(t, api, ""); got != http.StatusInternalServerError {
		t.Errorf("got %d, want 500", got)
	}
}

func TestPublicAndCustomAuthRoutesStillWork(t *testing.T) {
	public := false
	api := NewApiNote(&Config{}, testSecret)
	api.UseJWT()
	if err := api.DocumentedRoute(authTestInput(&public)); err != nil {
		t.Fatalf("DocumentedRoute: %v", err)
	}
	if got := requestStatus(t, api, ""); got != http.StatusOK {
		t.Errorf("public route: got %d, want 200", got)
	}

	required := true
	custom := NewApiNote(&Config{}, "")
	custom.UseCustomAuth(func(c fiber.Ctx) error { return c.Next() })
	if err := custom.DocumentedRoute(authTestInput(&required)); err != nil {
		t.Fatalf("DocumentedRoute with custom auth: %v", err)
	}
	if got := requestStatus(t, custom, ""); got != http.StatusOK {
		t.Errorf("custom auth route: got %d, want 200", got)
	}
}
