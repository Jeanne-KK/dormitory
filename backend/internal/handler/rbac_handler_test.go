package handler

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/authz"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

func TestWriteRBACErrorMapping(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{authz.ErrForbidden, http.StatusForbidden, "forbidden"},
		{authz.ErrPrivilegeEscalation, http.StatusForbidden, "privilege_escalation_denied"},
		{service.ErrSystemRoleImmutable, http.StatusForbidden, "system_role_immutable"},
		{service.ErrCannotChangeOwnRoles, http.StatusForbidden, "cannot_change_own_roles"},
		{service.ErrInvalidPermission, http.StatusUnprocessableEntity, "invalid_permission"},
		{service.ErrReservedPermission, http.StatusUnprocessableEntity, "reserved_permission"},
		{service.ErrInvalidRoleAssignment, http.StatusUnprocessableEntity, "invalid_role_assignment"},
		{service.ErrRoleNameTaken, http.StatusConflict, "role_name_taken"},
		{service.ErrRoleInUse, http.StatusConflict, "role_in_use"},
		{service.ErrLastPrivilegeHolder, http.StatusConflict, "last_privilege_holder"},
		{service.ErrRoleNotFound, http.StatusNotFound, "role_not_found"},
		{service.ErrUserNotFound, http.StatusNotFound, "not_found"},
	}
	gin.SetMode(gin.TestMode)
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		writeRBACError(c, tc.err)
		if w.Code != tc.status {
			t.Fatalf("%v status: got %d want %d", tc.err, w.Code, tc.status)
		}
		if body := decodeError(t, w); body.Code != tc.code {
			t.Fatalf("%v code: got %q want %q", tc.err, body.Code, tc.code)
		}
	}
	// Unknown errors must not leak details.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	writeRBACError(c, errors.New("secret db detail"))
	if w.Code != http.StatusInternalServerError || decodeError(t, w).Code != "internal_error" {
		t.Fatalf("unknown error mapping: %d %s", w.Code, w.Body.String())
	}
}

func TestAssignRolesRejectsMissingPayloadBeforeServiceCall(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewRBACHandler(nil)
	r.PUT("/users/:id/roles", withUserID(1), h.AssignRoles)
	for _, payload := range []string{`{}`, `not-json`} {
		req := httptest.NewRequest(http.MethodPut, "/users/2/roles", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("payload %s: got %d %s", payload, w.Code, w.Body.String())
		}
	}
}
