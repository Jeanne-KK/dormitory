package middleware

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/authz"

	"github.com/gin-gonic/gin"
)

type testAccess struct {
	actors map[uint]*authz.Actor
	err    error
}

func (a *testAccess) Actor(_ context.Context, id uint) (*authz.Actor, error) {
	if a.err != nil {
		return nil, a.err
	}
	return a.actors[id], nil
}
func (*testAccess) GrantRole(context.Context, uint, string) error                    { return nil }
func (*testAccess) RevokeRole(context.Context, uint, string) error                   { return nil }
func (*testAccess) RoleExists(context.Context, string) (bool, error)                 { return true, nil }
func (*testAccess) CountActiveWithPermission(context.Context, string) (int64, error) { return 1, nil }
func (*testAccess) CheckCanDeactivate(context.Context, uint) error                   { return nil }

func actor(id uint, active bool, perms ...string) *authz.Actor {
	a := authz.NewActor(id, active, nil, perms)
	return &a
}

func runPermission(access authz.Access, actorID uint, setID bool, code string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mw := RequirePermission(access, NewPermissionRegistry(), code)
	if setID {
		r.GET("/protected", func(c *gin.Context) {
			c.Set(ContextUserIDKey, actorID)
			c.Next()
		}, mw, func(c *gin.Context) {
			got, ok := authz.ActorFromContext(c.Request.Context())
			if !ok || got.UserID != actorID {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.Status(http.StatusOK)
		})
	} else {
		r.GET("/protected", mw, func(c *gin.Context) { c.Status(http.StatusOK) })
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/protected", nil))
	return w
}

func TestRequirePermissionAuthAndInactive(t *testing.T) {
	access := &testAccess{actors: map[uint]*authz.Actor{1: actor(1, true, authz.DormRead), 2: actor(2, false, authz.DormRead)}}
	if w := runPermission(access, 0, false, authz.DormRead); w.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth: %d", w.Code)
	}
	if w := runPermission(access, 2, true, authz.DormRead); w.Code != http.StatusForbidden || !contains(w.Body.String(), "account_inactive") {
		t.Fatalf("inactive: %d %s", w.Code, w.Body.String())
	}
	if w := runPermission(&testAccess{actors: map[uint]*authz.Actor{}}, 9, true, authz.DormRead); w.Code != http.StatusUnauthorized {
		t.Fatalf("deleted actor: %d", w.Code)
	}
}

func TestRequirePermissionChecksExplicitPermissionOnly(t *testing.T) {
	access := &testAccess{actors: map[uint]*authz.Actor{
		1: actor(1, true, authz.DormRead),
		7: actor(7, true),
	}}
	if w := runPermission(access, 1, true, authz.DormRead); w.Code != http.StatusOK {
		t.Fatalf("allowed: %d %s", w.Code, w.Body.String())
	}
	if !contains(runPermission(access, 1, true, authz.DormUpdate).Body.String(), "insufficient permissions") {
		t.Fatal("missing permission should return forbidden code")
	}
	// Admin role is a name only here: without the explicit scope permission it
	// is denied, and the snapshot is propagated to downstream services.
	adminOnlyName := authz.NewActor(8, true, []string{authz.SystemRoleAdmin}, []string{authz.DormRead})
	access.actors[8] = &adminOnlyName
	if w := runPermission(access, 8, true, authz.DormUpdate); w.Code != http.StatusForbidden {
		t.Fatalf("role-name-only actor: %d", w.Code)
	}
	if w := runPermission(access, 7, true, authz.DormRead); w.Code != http.StatusForbidden {
		t.Fatalf("empty perms: %d", w.Code)
	}
}

func TestRequirePermissionResolverErrorIs500(t *testing.T) {
	access := &testAccess{err: fmt.Errorf("database unavailable")}
	w := runPermission(access, 1, true, authz.DormRead)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestPermissionRegistryCollectsCodes(t *testing.T) {
	registry := NewPermissionRegistry()
	access := &testAccess{}
	_ = RequirePermission(access, registry, authz.DormRead)
	_ = RequirePermission(access, registry, authz.DormRead)
	_ = RequirePermission(access, registry, authz.BillsRead)
	codes := registry.Codes()
	if len(codes) != 2 || codes[0] != authz.BillsRead || codes[1] != authz.DormRead {
		t.Fatalf("codes: %v", codes)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
