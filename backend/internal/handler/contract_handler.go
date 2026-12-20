package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ContractHandler struct {
	ContractService *service.ContractService
}

func NewContractHandler(contractService *service.ContractService) *ContractHandler {
	return &ContractHandler{ContractService: contractService}
}

func (h *ContractHandler) ListContracts(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !model.IsValidContractStatus(status) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_contract_status",
			Message: "invalid contract status filter",
		})
		return
	}
	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	result, err := h.ContractService.ListContracts(c.Request.Context(), uid, dormID, status, page, pageSize)
	if err != nil {
		writeContractError(c, err)
		return
	}
	out := make([]dto.ContractResponse, 0, len(result.Contracts))
	for i := range result.Contracts {
		out = append(out, dto.ContractFromModel(&result.Contracts[i]))
	}
	c.JSON(http.StatusOK, dto.FindContractsResponse{
		Contracts: out,
		Page:      result.Page,
		PageSize:  result.PageSize,
		Total:     result.Total,
	})
}

func (h *ContractHandler) CreateContract(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.CreateContractRequest
	if !bindJSON(c, &req) {
		return
	}
	startDate, ok := parseContractDate(c, req.StartDate, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseContractDate(c, req.EndDate, "end_date")
	if !ok {
		return
	}
	contract, err := h.ContractService.CreateContract(c.Request.Context(), uid, dormID, service.CreateContractInput{
		RoomID:         req.RoomID,
		Name:           req.Name,
		Phone:          req.Phone,
		NationalID:     req.NationalID,
		EmergencyName:  req.EmergencyName,
		EmergencyPhone: req.EmergencyPhone,
		Deposit:        req.Deposit,
		StartDate:      startDate,
		EndDate:        endDate,
		Email:          req.Email,
	})
	if err != nil {
		writeContractError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.ContractFromModel(contract))
}

func (h *ContractHandler) GetContract(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	contractID, ok := parseContractID(c)
	if !ok {
		return
	}
	contract, err := h.ContractService.GetContract(c.Request.Context(), uid, dormID, contractID)
	if err != nil {
		writeContractError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ContractFromModel(contract))
}

func (h *ContractHandler) UpdateContract(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	contractID, ok := parseContractID(c)
	if !ok {
		return
	}
	var req dto.UpdateContractRequest
	if !bindJSON(c, &req) {
		return
	}
	var endDate *time.Time
	if req.EndDate != nil {
		d, ok := parseContractDate(c, *req.EndDate, "end_date")
		if !ok {
			return
		}
		endDate = &d
	}
	contract, err := h.ContractService.UpdateContract(c.Request.Context(), uid, dormID, contractID, service.UpdateContractInput{
		Name:           req.Name,
		Phone:          req.Phone,
		NationalID:     req.NationalID,
		EmergencyName:  req.EmergencyName,
		EmergencyPhone: req.EmergencyPhone,
		EndDate:        endDate,
	})
	if err != nil {
		writeContractError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ContractFromModel(contract))
}

func (h *ContractHandler) EndContract(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	contractID, ok := parseContractID(c)
	if !ok {
		return
	}
	var req dto.EndContractRequest
	if !bindJSON(c, &req) {
		return
	}
	var endDate time.Time
	if strings.TrimSpace(req.EndDate) != "" {
		d, ok := parseContractDate(c, req.EndDate, "end_date")
		if !ok {
			return
		}
		endDate = d
	}
	contract, err := h.ContractService.EndContract(c.Request.Context(), uid, dormID, contractID, service.EndContractInput{
		EndDate: endDate,
		Note:    req.Note,
	})
	if err != nil {
		writeContractError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ContractFromModel(contract))
}

func (h *ContractHandler) MyContract(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	result, err := h.ContractService.MyContract(c.Request.Context(), uid)
	if err != nil {
		writeContractError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MyContractFromModel(result.Contract, result.Dorm, result.Settings))
}

func parseContractID(c *gin.Context) (uint, bool) {
	return parseNestedID(c, "contract")
}

func parseContractDate(c *gin.Context, value, field string) (time.Time, bool) {
	t, err := time.ParseInLocation(dto.DateFormat, strings.TrimSpace(value), time.Local)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: field + " must be a date in YYYY-MM-DD format",
		})
		return time.Time{}, false
	}
	return t, true
}

func writeContractError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrContractNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "contract not found"})
	case errors.Is(err, service.ErrDormNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "dorm not found"})
	case errors.Is(err, service.ErrRoomNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "room not found"})
	case errors.Is(err, service.ErrSettingsNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "settings not found"})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: "unauthorized", Message: "unauthorized"})
	case errors.Is(err, service.ErrAccountInactive):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Code: "account_inactive", Message: "account is inactive"})
	case errors.Is(err, authz.ErrForbidden):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Code: "forbidden", Message: "insufficient permissions"})
	case errors.Is(err, service.ErrInvalidContractName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "name must be 1-255 characters"})
	case errors.Is(err, service.ErrInvalidContractPhone):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "phone must be 1-32 characters"})
	case errors.Is(err, service.ErrInvalidContractDeposit):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "deposit must be a non-negative satang value of at most 1000000000"})
	case errors.Is(err, service.ErrInvalidContractDates):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "start_date and end_date are required and end_date must be on or after start_date"})
	case errors.Is(err, service.ErrInvalidContractNationalID):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "national_id must be exactly 13 digits"})
	case errors.Is(err, service.ErrInvalidContractStatus):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_contract_status", Message: "invalid contract status"})
	case errors.Is(err, service.ErrInvalidLinkEmail):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_link_email", Message: "email must be a valid address of an active account without dorm operator permissions"})
	case errors.Is(err, service.ErrNoUpdates):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "at least one field is required"})
	case errors.Is(err, service.ErrRoomNotVacant):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "room_not_vacant", Message: "room must be vacant or reserved to assign a contract"})
	case errors.Is(err, service.ErrRoomHasActiveContract):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "room_has_active_contract", Message: "room already has an active contract"})
	case errors.Is(err, service.ErrUserAlreadyLinked):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "user_already_linked", Message: "user already has an active contract"})
	case errors.Is(err, service.ErrContractNotActive):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "contract_not_active", Message: "contract is not active"})
	default:
		log.Printf("contract error: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: "internal_error", Message: "something went wrong"})
	}
}
