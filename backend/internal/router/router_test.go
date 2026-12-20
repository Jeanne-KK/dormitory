package router

import (
	"testing"

	"backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// TestSetupRouterRegistersContractRoutes guards against Gin route conflicts
// when the contract paths are added next to the dorm paths.
func TestSetupRouterRegistersContractRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetupRouter(r, &Handler{
		CORS:           func(c *gin.Context) {},
		ValidateOrigin: func(c *gin.Context) {},
	})

	registered := map[string]bool{}
	for _, route := range r.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	want := []string{
		"GET /api/dorms/:dormId/contracts",
		"POST /api/dorms/:dormId/contracts",
		"GET /api/dorms/:dormId/contracts/:id",
		"PATCH /api/dorms/:dormId/contracts/:id",
		"POST /api/dorms/:dormId/contracts/:id/end",
		"GET /api/me/contract",
	}
	for _, w := range want {
		if !registered[w] {
			t.Fatalf("missing route %s", w)
		}
	}
}

// TestSetupRouterRegistersBillingRoutes guards against Gin route conflicts
// when the billing paths are added next to the dorm/contract paths and
// under the existing /api/me group.
func TestSetupRouterRegistersBillingRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetupRouter(r, &Handler{
		CORS:           func(c *gin.Context) {},
		ValidateOrigin: func(c *gin.Context) {},
	})

	registered := map[string]bool{}
	for _, route := range r.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	want := []string{
		"GET /api/dorms/:dormId/meters",
		"POST /api/dorms/:dormId/meters",
		"POST /api/dorms/:dormId/bills",
		"GET /api/dorms/:dormId/bills",
		"GET /api/dorms/:dormId/slips",
		"PATCH /api/dorms/:dormId/slips/:id",
		"GET /api/dorms/:dormId/slips/:id/file",
		"GET /api/me/bills",
		"GET /api/me/bills/:id",
		"POST /api/me/bills/:id/slip",
		"GET /api/me/bills/:id/slip/file",
	}
	for _, w := range want {
		if !registered[w] {
			t.Fatalf("missing route %s", w)
		}
	}

	// The pre-existing /api/me and /api/me/contract routes must survive.
	for _, w := range []string{
		"GET /api/me",
		"PATCH /api/me",
		"POST /api/me/password",
		"GET /api/me/contract",
	} {
		if !registered[w] {
			t.Fatalf("missing pre-existing route %s", w)
		}
	}
}

// TestEveryProtectedRouteDeclaresPermission guards against adding a protected
// endpoint without registering its operation permission. Only the five public
// endpoints, /api/auth/me and GET /api/me (own identity/profile) are exempt.
func TestEveryProtectedRouteDeclaresPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	registry := middleware.NewPermissionRegistry()
	SetupRouter(r, &Handler{
		CORS:           func(c *gin.Context) {},
		ValidateOrigin: func(c *gin.Context) {},
		Permissions:    registry,
	})
	routes := r.Routes()
	const publicOrIdentityOnly = 7
	if got, want := registry.Registrations(), len(routes)-publicOrIdentityOnly; got != want {
		t.Fatalf("gated route count = %d, want %d (routes=%d)", got, want, len(routes))
	}
	if len(registry.Codes()) == 0 {
		t.Fatal("permission registry must contain operation permissions")
	}
	// The registry validates these exact codes against the permissions table at
	// startup; an unknown or deprecated code prevents the server from starting.
}
