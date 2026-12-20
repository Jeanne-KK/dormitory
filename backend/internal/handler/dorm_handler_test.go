package handler

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

func TestWriteDormErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		code int
		name string
	}{
		{service.ErrDormNotFound, http.StatusNotFound, "not_found"},
		{service.ErrBuildingNotFound, http.StatusNotFound, "not_found"},
		{service.ErrRoomNotFound, http.StatusNotFound, "not_found"},
		{service.ErrSettingsNotFound, http.StatusNotFound, "not_found"},
		{service.ErrOwnerRequired, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidOwner, http.StatusBadRequest, "invalid_owner"},
		{service.ErrInvalidMoney, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidPromptPay, http.StatusBadRequest, "validation_error"},
		{service.ErrOccupiedNotAssignable, http.StatusBadRequest, "occupied_not_assignable"},
		{service.ErrBuildingCodeTaken, http.StatusConflict, "building_code_taken"},
		{service.ErrRoomNumberTaken, http.StatusConflict, "room_number_taken"},
		{service.ErrBuildingHasRooms, http.StatusConflict, "building_has_rooms"},
		{service.ErrRoomNotVacant, http.StatusConflict, "room_not_vacant"},
		{service.ErrRoomHasHistory, http.StatusConflict, "room_has_history"},
		{service.ErrNoUpdates, http.StatusBadRequest, "validation_error"},
		{service.ErrAccountInactive, http.StatusForbidden, "account_inactive"},
		{errors.New("db down"), http.StatusInternalServerError, "internal_error"},
	}

	gin.SetMode(gin.TestMode)
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		writeDormError(c, tc.err)
		if w.Code != tc.code {
			t.Fatalf("%v status: got %d want %d", tc.err, w.Code, tc.code)
		}
		body := decodeError(t, w)
		if body.Code != tc.name {
			t.Fatalf("%v code: %q want %q", tc.err, body.Code, tc.name)
		}
		if body.Message == "" {
			t.Fatalf("%v empty message", tc.err)
		}
		if body.Message == tc.err.Error() && tc.name == "internal_error" {
			t.Fatal("must not leak err.Error() on internal errors")
		}
	}
}

func TestCreateDormValidation(t *testing.T) {
	r := gin.New()
	h := NewDormHandler(nil)
	r.POST("/dorms", withUserID(1), h.CreateDorm)

	req := httptest.NewRequest(http.MethodPost, "/dorms", bytes.NewBufferString(`{"name":"หอ"}`))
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

func TestListRoomsInvalidQuery(t *testing.T) {
	r := gin.New()
	h := NewDormHandler(nil)
	r.GET("/dorms/:dormId/rooms", withUserID(1), h.ListRooms)

	req := httptest.NewRequest(http.MethodGet, "/dorms/1/rooms?status=overdue", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
	if decodeError(t, w).Code != "invalid_room_status" {
		t.Fatalf("body: %s", w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/dorms/1/rooms?building=abc", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("building status: %d", w.Code)
	}
}

func TestGetDormInvalidID(t *testing.T) {
	r := gin.New()
	h := NewDormHandler(nil)
	r.GET("/dorms/:dormId", withUserID(1), h.GetDorm)

	req := httptest.NewRequest(http.MethodGet, "/dorms/abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCreateBuildingValidation(t *testing.T) {
	r := gin.New()
	h := NewDormHandler(nil)
	r.POST("/dorms/:dormId/buildings", withUserID(1), h.CreateBuilding)

	req := httptest.NewRequest(http.MethodPost, "/dorms/1/buildings", bytes.NewBufferString(`{"code":"A"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
}

func TestInternalDormErrorDoesNotLeak(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	writeDormError(c, errors.New("sql: connection refused at 10.0.0.1"))
	body := decodeError(t, w)
	if w.Code != http.StatusInternalServerError || body.Code != "internal_error" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("10.0.0.1")) || bytes.Contains(w.Body.Bytes(), []byte("connection refused")) {
		t.Fatalf("leaked internal error: %s", w.Body.String())
	}
}
