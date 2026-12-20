package handler

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/service"
	"backend/internal/storage"

	"github.com/gin-gonic/gin"
)

type BillingHandler struct {
	BillingService *service.BillingService
	store          storage.Store
}

func NewBillingHandler(billingService *service.BillingService, store storage.Store) *BillingHandler {
	return &BillingHandler{BillingService: billingService, store: store}
}

func (h *BillingHandler) MeterStatus(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	resp, err := h.BillingService.MeterStatus(c.Request.Context(), uid, dormID, c.Query("period"))
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) SaveMeters(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.SaveMetersRequest
	if !bindJSON(c, &req) {
		return
	}
	input := service.SaveMetersInput{Period: req.Period}
	for i := range req.Readings {
		input.Readings = append(input.Readings, service.MeterReadingInput{
			RoomID:   req.Readings[i].RoomID,
			Water:    req.Readings[i].Water,
			Electric: req.Readings[i].Electric,
		})
	}
	resp, err := h.BillingService.SaveMeters(c.Request.Context(), uid, dormID, input)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) IssueBills(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.IssueBillsRequest
	if !bindJSON(c, &req) {
		return
	}
	var dueDate *time.Time
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		d, ok := parseContractDate(c, *req.DueDate, "due_date")
		if !ok {
			return
		}
		dueDate = &d
	}
	resp, err := h.BillingService.IssueBills(c.Request.Context(), uid, dormID, service.IssueBillsInput{
		Period:  req.Period,
		RoomIDs: req.RoomIDs,
		DueDate: dueDate,
	})
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *BillingHandler) ListBills(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !model.IsValidBillStatus(status) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_bill_status",
			Message: "invalid bill status filter",
		})
		return
	}
	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	resp, err := h.BillingService.ListBills(c.Request.Context(), uid, dormID, c.Query("period"), status, page, pageSize)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) ListSlips(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !model.IsValidSlipStatus(status) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_slip_status",
			Message: "invalid slip status filter",
		})
		return
	}
	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	resp, err := h.BillingService.ListSlips(c.Request.Context(), uid, dormID, status, page, pageSize)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) ReviewSlip(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	slipID, ok := parseNestedID(c, "slip")
	if !ok {
		return
	}
	var req dto.ReviewSlipRequest
	if !bindJSON(c, &req) {
		return
	}
	resp, err := h.BillingService.ReviewSlip(c.Request.Context(), uid, dormID, slipID, service.ReviewSlipInput{
		Action:       req.Action,
		RejectReason: req.RejectReason,
	})
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) SlipFile(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	slipID, ok := parseNestedID(c, "slip")
	if !ok {
		return
	}
	slip, err := h.BillingService.SlipFile(c.Request.Context(), uid, dormID, slipID)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	h.serveSlipFile(c, slip.FilePath)
}

func (h *BillingHandler) MyBills(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	resp, err := h.BillingService.MyBills(c.Request.Context(), uid, page, pageSize)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) MyBill(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	billID, ok := parseNestedID(c, "bill")
	if !ok {
		return
	}
	resp, err := h.BillingService.MyBill(c.Request.Context(), uid, billID)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BillingHandler) SubmitSlip(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	billID, ok := parseNestedID(c, "bill")
	if !ok {
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "file is required",
		})
		return
	}
	file, err := header.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_file",
			Message: "file could not be opened",
		})
		return
	}
	defer file.Close()
	transferredAt, ok := parseTransferredAt(c, c.PostForm("transferred_at"))
	if !ok {
		return
	}
	resp, err := h.BillingService.SubmitSlip(c.Request.Context(), uid, billID, file, header, transferredAt)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *BillingHandler) MySlipFile(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	billID, ok := parseNestedID(c, "bill")
	if !ok {
		return
	}
	slip, err := h.BillingService.MySlipFile(c.Request.Context(), uid, billID)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	h.serveSlipFile(c, slip.FilePath)
}

var transferredAtLayouts = []string{time.RFC3339, "2006-01-02T15:04"}

// parseTransferredAt reads the optional transferred_at form field as
// RFC3339 or a local "YYYY-MM-DDTHH:MM" timestamp.
func parseTransferredAt(c *gin.Context, raw string) (*time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	for _, layout := range transferredAtLayouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &t, true
		}
	}
	c.JSON(http.StatusBadRequest, dto.ErrorResponse{
		Code:    "validation_error",
		Message: "transferred_at must be in RFC3339 or YYYY-MM-DDTHH:MM format",
	})
	return nil, false
}

// serveSlipFile streams a stored slip object. Keys are generated by the
// service and the store re-checks them, so a tampered row can only reach
// ErrNotFound, never another object. A missing object is a plain 404.
func (h *BillingHandler) serveSlipFile(c *gin.Context, name string) {
	rc, err := h.store.Open(c.Request.Context(), name)
	if err != nil {
		if !errors.Is(err, storage.ErrNotFound) {
			log.Printf("slip file open: %v", err)
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: "internal_error", Message: "something went wrong"})
			return
		}
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "slip file not found"})
		return
	}
	defer rc.Close()
	c.Header("Content-Type", service.SlipContentType(name))
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, rc); err != nil {
		// The 200 header is already out; ending the body short is the
		// best a mid-stream failure can do, same as a disk read error.
		log.Printf("slip file stream: %v", err)
	}
}

func writeBillingError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBillNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "bill not found"})
	case errors.Is(err, service.ErrSlipNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "slip not found"})
	case errors.Is(err, service.ErrContractNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "contract not found"})
	case errors.Is(err, service.ErrSettingsNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "settings not found"})
	case errors.Is(err, service.ErrDormNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "dorm not found"})
	case errors.Is(err, service.ErrRoomNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "room not found"})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: "unauthorized", Message: "unauthorized"})
	case errors.Is(err, service.ErrAccountInactive):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Code: "account_inactive", Message: "account is inactive"})
	case errors.Is(err, authz.ErrForbidden):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Code: "forbidden", Message: "insufficient permissions"})
	case errors.Is(err, service.ErrInvalidPeriod):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_period", Message: "period must be a month in YYYY-MM format"})
	case errors.Is(err, service.ErrMeterReversed):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "meter_reversed", Message: "meter reading must not be lower than the previous reading"})
	case errors.Is(err, service.ErrInvalidFile):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_file", Message: "file must be a JPEG, PNG, or WebP image of at most 5MB"})
	case errors.Is(err, service.ErrInvalidBillStatus):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_bill_status", Message: "invalid bill status filter"})
	case errors.Is(err, service.ErrInvalidSlipStatus):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_slip_status", Message: "invalid slip status filter"})
	case errors.Is(err, service.ErrInvalidSlipAction):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_slip_action", Message: "action must be approve or reject"})
	case errors.Is(err, service.ErrInvalidRejectReason):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "reject_reason is required and must be at most 255 characters"})
	case errors.Is(err, service.ErrEmptyReadings):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "readings must contain at least one entry"})
	case errors.Is(err, service.ErrTooManyReadings):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "readings must contain at most 200 entries"})
	case errors.Is(err, service.ErrEmptyRoomIDs):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "room_ids must contain at least one room"})
	case errors.Is(err, service.ErrTooManyRoomIDs):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "room_ids must contain at most 200 rooms"})
	case errors.Is(err, service.ErrRoomNotInDorm):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "room does not belong to this dorm"})
	case errors.Is(err, service.ErrInvalidMoney):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "amount must be a non-negative satang value of at most 1000000000"})
	case errors.Is(err, service.ErrSlipStatusConflict):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "slip_status_conflict", Message: "slip is not pending review"})
	case errors.Is(err, service.ErrBillStatusConflict):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "bill_status_conflict", Message: "bill is not waiting for a slip review"})
	case errors.Is(err, service.ErrBillAlreadyPaid):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "bill_already_paid", Message: "bill is already paid"})
	case errors.Is(err, service.ErrSlipAlreadyPending):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "slip_already_pending", Message: "a slip is already pending for this bill"})
	default:
		log.Printf("billing error: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: "internal_error", Message: "something went wrong"})
	}
}
