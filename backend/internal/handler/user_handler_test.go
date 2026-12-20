package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

func withUserID(uid uint) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, uid)
		c.Next()
	}
}

func decodeError(t *testing.T, w *httptest.ResponseRecorder) dto.ErrorResponse {
	t.Helper()
	var body dto.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v body %s", err, w.Body.String())
	}
	return body
}

func TestUpdateMeValidationRequiresField(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.PATCH("/me", withUserID(1), h.UpdateMe)

	req := httptest.NewRequest(http.MethodPatch, "/me", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "validation_error" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestUpdateMeValidationShortName(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.PATCH("/me", withUserID(1), h.UpdateMe)

	req := httptest.NewRequest(http.MethodPatch, "/me", bytes.NewBufferString(`{"name":"A"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
	body := decodeError(t, w)
	if body.Details["name"] == "" {
		t.Fatalf("expected name detail, got %v", body.Details)
	}
}

func TestChangePasswordValidation(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.POST("/me/password", withUserID(1), h.ChangePassword)

	req := httptest.NewRequest(http.MethodPost, "/me/password", bytes.NewBufferString(`{"old_password":"old","new_password":"short"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	body := decodeError(t, w)
	if body.Code != "validation_error" {
		t.Fatalf("code: %q", body.Code)
	}
}

func TestGetUsersInvalidIsActive(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.GET("/users", h.GetUsers)

	req := httptest.NewRequest(http.MethodGet, "/users?is_active=yes", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
	if decodeError(t, w).Code != "validation_error" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestParsePage(t *testing.T) {
	page, size := parsePage("", "")
	if page != service.DefaultPage || size != service.DefaultPageSize {
		t.Fatalf("defaults: %d %d", page, size)
	}
	page, size = parsePage("2", "50")
	if page != 2 || size != 50 {
		t.Fatalf("valid: %d %d", page, size)
	}
	page, size = parsePage("0", "1000")
	if page != service.DefaultPage || size != service.MaxPageSize {
		t.Fatalf("clamped: %d %d", page, size)
	}
	page, size = parsePage("abc", "-1")
	if page != service.DefaultPage || size != service.DefaultPageSize {
		t.Fatalf("invalid: %d %d", page, size)
	}
}

func TestGetUserInvalidID(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.GET("/users/:id", h.GetUser)

	req := httptest.NewRequest(http.MethodGet, "/users/abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestWriteUserErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		code int
		name string
	}{
		{service.ErrUserNotFound, http.StatusNotFound, "not_found"},
		{service.ErrEmailTaken, http.StatusConflict, "email_taken"},
		{service.ErrCannotChangeOwnRole, http.StatusForbidden, "cannot_change_own_role"},
		{service.ErrCannotDeactivateSelf, http.StatusForbidden, "cannot_deactivate_self"},
		{service.ErrLastAdmin, http.StatusConflict, "last_admin"},
		{service.ErrInvalidPassword, http.StatusBadRequest, "invalid_password"},
		{service.ErrAccountInactive, http.StatusForbidden, "account_inactive"},
	}

	gin.SetMode(gin.TestMode)
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		writeUserError(c, tc.err)
		if w.Code != tc.code {
			t.Fatalf("%s status: got %d want %d", tc.name, w.Code, tc.code)
		}
		body := decodeError(t, w)
		if body.Code != tc.name {
			t.Fatalf("%s code: %q", tc.name, body.Code)
		}
		if body.Message == "" {
			t.Fatalf("%s empty message", tc.name)
		}
	}
}

func TestResetPasswordValidation(t *testing.T) {
	r := gin.New()
	h := NewUserHandler(nil, testHandlerConfig())
	r.POST("/users/:id/reset-password", h.ResetPassword)

	req := httptest.NewRequest(http.MethodPost, "/users/2/reset-password", bytes.NewBufferString(`{"password":"short"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
}
