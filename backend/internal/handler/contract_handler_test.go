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

func TestWriteContractErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		code int
		name string
	}{
		{service.ErrContractNotFound, http.StatusNotFound, "not_found"},
		{service.ErrDormNotFound, http.StatusNotFound, "not_found"},
		{service.ErrRoomNotFound, http.StatusNotFound, "not_found"},
		{service.ErrSettingsNotFound, http.StatusNotFound, "not_found"},
		{service.ErrInvalidContractName, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidContractPhone, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidContractDeposit, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidContractDates, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidContractNationalID, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidContractStatus, http.StatusBadRequest, "invalid_contract_status"},
		{service.ErrInvalidLinkEmail, http.StatusBadRequest, "invalid_link_email"},
		{service.ErrNoUpdates, http.StatusBadRequest, "validation_error"},
		{service.ErrRoomNotVacant, http.StatusConflict, "room_not_vacant"},
		{service.ErrRoomHasActiveContract, http.StatusConflict, "room_has_active_contract"},
		{service.ErrUserAlreadyLinked, http.StatusConflict, "user_already_linked"},
		{service.ErrContractNotActive, http.StatusConflict, "contract_not_active"},
		{service.ErrAccountInactive, http.StatusForbidden, "account_inactive"},
		{service.ErrUserNotFound, http.StatusUnauthorized, "unauthorized"},
		{errors.New("db down"), http.StatusInternalServerError, "internal_error"},
	}

	gin.SetMode(gin.TestMode)
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		writeContractError(c, tc.err)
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

func TestCreateContractValidation(t *testing.T) {
	r := gin.New()
	h := NewContractHandler(nil)
	r.POST("/dorms/:dormId/contracts", withUserID(1), h.CreateContract)

	req := httptest.NewRequest(http.MethodPost, "/dorms/1/contracts", bytes.NewBufferString(`{"room_id":1,"name":"สมชาย","phone":"081-234-5678","start_date":"2026-06-01"}`))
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

func TestCreateContractInvalidDateFormat(t *testing.T) {
	r := gin.New()
	h := NewContractHandler(nil)
	r.POST("/dorms/:dormId/contracts", withUserID(1), h.CreateContract)

	payload := `{"room_id":1,"name":"สมชาย","phone":"081-234-5678","start_date":"2026-06-01","end_date":"31/05/2027"}`
	req := httptest.NewRequest(http.MethodPost, "/dorms/1/contracts", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	body := decodeError(t, w)
	if body.Code != "validation_error" {
		t.Fatalf("code: %q body %s", body.Code, w.Body.String())
	}
	if body.Message != "end_date must be a date in YYYY-MM-DD format" {
		t.Fatalf("message: %q", body.Message)
	}
}

func TestListContractsInvalidStatus(t *testing.T) {
	r := gin.New()
	h := NewContractHandler(nil)
	r.GET("/dorms/:dormId/contracts", withUserID(1), h.ListContracts)

	req := httptest.NewRequest(http.MethodGet, "/dorms/1/contracts?status=paused", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "invalid_contract_status" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestGetContractInvalidID(t *testing.T) {
	r := gin.New()
	h := NewContractHandler(nil)
	r.GET("/dorms/:dormId/contracts/:id", withUserID(1), h.GetContract)

	req := httptest.NewRequest(http.MethodGet, "/dorms/1/contracts/abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/dorms/abc/contracts/1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("dorm status: %d body %s", w.Code, w.Body.String())
	}
}

func TestEndContractInvalidDate(t *testing.T) {
	r := gin.New()
	h := NewContractHandler(nil)
	r.POST("/dorms/:dormId/contracts/:id/end", withUserID(1), h.EndContract)

	req := httptest.NewRequest(http.MethodPost, "/dorms/1/contracts/1/end", bytes.NewBufferString(`{"end_date":"tomorrow"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	body := decodeError(t, w)
	if body.Code != "validation_error" || body.Message != "end_date must be a date in YYYY-MM-DD format" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestInternalContractErrorDoesNotLeak(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	writeContractError(c, errors.New("sql: connection refused at 10.0.0.1"))
	body := decodeError(t, w)
	if w.Code != http.StatusInternalServerError || body.Code != "internal_error" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("10.0.0.1")) || bytes.Contains(w.Body.Bytes(), []byte("connection refused")) {
		t.Fatalf("leaked internal error: %s", w.Body.String())
	}
}
