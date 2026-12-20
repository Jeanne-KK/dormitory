package handler

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"backend/internal/service"
	"backend/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestWriteBillingErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		code int
		name string
	}{
		{service.ErrBillNotFound, http.StatusNotFound, "not_found"},
		{service.ErrSlipNotFound, http.StatusNotFound, "not_found"},
		{service.ErrContractNotFound, http.StatusNotFound, "not_found"},
		{service.ErrSettingsNotFound, http.StatusNotFound, "not_found"},
		{service.ErrDormNotFound, http.StatusNotFound, "not_found"},
		{service.ErrRoomNotFound, http.StatusNotFound, "not_found"},
		{service.ErrInvalidPeriod, http.StatusBadRequest, "invalid_period"},
		{service.ErrMeterReversed, http.StatusBadRequest, "meter_reversed"},
		{service.ErrInvalidFile, http.StatusBadRequest, "invalid_file"},
		{service.ErrInvalidBillStatus, http.StatusBadRequest, "invalid_bill_status"},
		{service.ErrInvalidSlipStatus, http.StatusBadRequest, "invalid_slip_status"},
		{service.ErrInvalidSlipAction, http.StatusBadRequest, "invalid_slip_action"},
		{service.ErrInvalidRejectReason, http.StatusBadRequest, "validation_error"},
		{service.ErrEmptyReadings, http.StatusBadRequest, "validation_error"},
		{service.ErrTooManyReadings, http.StatusBadRequest, "validation_error"},
		{service.ErrEmptyRoomIDs, http.StatusBadRequest, "validation_error"},
		{service.ErrTooManyRoomIDs, http.StatusBadRequest, "validation_error"},
		{service.ErrRoomNotInDorm, http.StatusBadRequest, "validation_error"},
		{service.ErrInvalidMoney, http.StatusBadRequest, "validation_error"},
		{service.ErrSlipStatusConflict, http.StatusConflict, "slip_status_conflict"},
		{service.ErrBillStatusConflict, http.StatusConflict, "bill_status_conflict"},
		{service.ErrBillAlreadyPaid, http.StatusConflict, "bill_already_paid"},
		{service.ErrSlipAlreadyPending, http.StatusConflict, "slip_already_pending"},
		{service.ErrAccountInactive, http.StatusForbidden, "account_inactive"},
		{service.ErrUserNotFound, http.StatusUnauthorized, "unauthorized"},
		{errors.New("db down"), http.StatusInternalServerError, "internal_error"},
	}

	gin.SetMode(gin.TestMode)
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		writeBillingError(c, tc.err)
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

func TestSaveMetersBindValidation(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.POST("/dorms/:dormId/meters", withUserID(1), h.SaveMeters)

	req := httptest.NewRequest(http.MethodPost, "/dorms/1/meters", bytes.NewBufferString(`{"readings":[{"room_id":1,"water":10,"electric":10}]}`))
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
}

func TestSaveMetersInvalidDormID(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.POST("/dorms/:dormId/meters", withUserID(1), h.SaveMeters)

	req := httptest.NewRequest(http.MethodPost, "/dorms/abc/meters", bytes.NewBufferString(`{"period":"2026-12","readings":[{"room_id":1,"water":10,"electric":10}]}`))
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

func TestIssueBillsInvalidDueDateFormat(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.POST("/dorms/:dormId/bills", withUserID(1), h.IssueBills)

	payload := `{"period":"2026-12","room_ids":[1],"due_date":"31/12/2026"}`
	req := httptest.NewRequest(http.MethodPost, "/dorms/1/bills", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	body := decodeError(t, w)
	if body.Code != "validation_error" || body.Message != "due_date must be a date in YYYY-MM-DD format" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestListBillsInvalidStatusFilter(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.GET("/dorms/:dormId/bills", withUserID(1), h.ListBills)

	req := httptest.NewRequest(http.MethodGet, "/dorms/1/bills?status=overdue", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "invalid_bill_status" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestListSlipsInvalidStatusFilter(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.GET("/dorms/:dormId/slips", withUserID(1), h.ListSlips)

	req := httptest.NewRequest(http.MethodGet, "/dorms/1/slips?status=cancelled", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "invalid_slip_status" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestReviewSlipBindValidation(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.PATCH("/dorms/:dormId/slips/:id", withUserID(1), h.ReviewSlip)

	req := httptest.NewRequest(http.MethodPatch, "/dorms/1/slips/5", bytes.NewBufferString(`{"reject_reason":"x"}`))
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

func TestReviewSlipInvalidSlipID(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.PATCH("/dorms/:dormId/slips/:id", withUserID(1), h.ReviewSlip)

	req := httptest.NewRequest(http.MethodPatch, "/dorms/1/slips/abc", bytes.NewBufferString(`{"action":"approve"}`))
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

func TestSubmitSlipMissingFile(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.POST("/me/bills/:id/slip", withUserID(1), h.SubmitSlip)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("transferred_at", "2026-12-17T21:30")
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/me/bills/1/slip", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	resp := decodeError(t, w)
	if resp.Code != "validation_error" || resp.Message != "file is required" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestSubmitSlipInvalidTransferredAt(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.POST("/me/bills/:id/slip", withUserID(1), h.SubmitSlip)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "slip.png")
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if _, err := part.Write(pngSlipBytes()); err != nil {
		t.Fatalf("multipart write: %v", err)
	}
	_ = writer.WriteField("transferred_at", "yesterday")
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/me/bills/1/slip", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	resp := decodeError(t, w)
	if resp.Code != "validation_error" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestSubmitSlipAcceptsTransferredAtLayouts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []string{
		"2026-12-17T21:30",
		"2026-12-17T21:30:00+07:00",
	}
	for _, raw := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/me/bills/1/slip", nil)
		got, ok := parseTransferredAt(c, raw)
		if !ok {
			t.Fatalf("%s: rejected (body %s)", raw, w.Body.String())
		}
		if got == nil || got.Format("2006-01-02T15:04") != "2026-12-17T21:30" {
			t.Fatalf("%s: got %v", raw, got)
		}
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/me/bills/1/slip", nil)
	// A blank value is simply omitted, not rejected.
	if got, _ := parseTransferredAt(c, "  "); got != nil {
		t.Fatal("blank transferred_at should stay nil")
	}
}

func TestMyBillInvalidID(t *testing.T) {
	r := gin.New()
	h := NewBillingHandler(nil, storage.NewLocalStore(t.TempDir()))
	r.GET("/me/bills/:id", withUserID(1), h.MyBill)

	req := httptest.NewRequest(http.MethodGet, "/me/bills/0", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "validation_error" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestServeSlipFileStreamsStoredFile(t *testing.T) {
	dir := t.TempDir()
	name := "deadbeef.png"
	data := pngSlipBytes()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/file", nil)

	h := &BillingHandler{store: storage.NewLocalStore(dir)}
	h.serveSlipFile(c, name)

	if w.Code != http.StatusOK {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type: %q", got)
	}
	if !bytes.Equal(w.Body.Bytes(), data) {
		t.Fatalf("body: %d bytes", w.Body.Len())
	}
}

func TestServeSlipFileMissingOnDisk(t *testing.T) {
	h := &BillingHandler{store: storage.NewLocalStore(t.TempDir())}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/file", nil)

	h.serveSlipFile(c, "gone.png")

	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if decodeError(t, w).Code != "not_found" {
		t.Fatalf("body: %s", w.Body.String())
	}
}

func TestServeSlipFileCannotEscapeUploadDir(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/file", nil)

	// A tampered row points outside the upload directory; it must 404
	// instead of serving the sibling file.
	h := &BillingHandler{store: storage.NewLocalStore(dir)}
	h.serveSlipFile(c, "../secret.txt")

	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d body %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("secret")) {
		t.Fatal("must not serve files outside the upload directory")
	}
}

func TestBillingInternalErrorDoesNotLeak(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	writeBillingError(c, errors.New("sql: connection refused at 10.0.0.1"))
	body := decodeError(t, w)
	if w.Code != http.StatusInternalServerError || body.Code != "internal_error" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("10.0.0.1")) || bytes.Contains(w.Body.Bytes(), []byte("connection refused")) {
		t.Fatalf("leaked internal error: %s", w.Body.String())
	}
}

// pngSlipBytes is a minimal PNG-magic payload for multipart tests.
func pngSlipBytes() []byte {
	return append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 64)...)
}
