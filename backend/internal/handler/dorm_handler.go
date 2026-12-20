package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type DormHandler struct {
	DormService *service.DormService
}

func NewDormHandler(dormService *service.DormService) *DormHandler {
	return &DormHandler{DormService: dormService}
}

func (h *DormHandler) ListDorms(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	result, err := h.DormService.ListDorms(c.Request.Context(), uid, page, pageSize)
	if err != nil {
		writeDormError(c, err)
		return
	}
	out := make([]dto.DormResponse, 0, len(result.Dorms))
	for i := range result.Dorms {
		out = append(out, dto.DormFromModel(&result.Dorms[i]))
	}
	c.JSON(http.StatusOK, dto.FindDormsResponse{
		Dorms:    out,
		Page:     result.Page,
		PageSize: result.PageSize,
		Total:    result.Total,
	})
}

func (h *DormHandler) GetDorm(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	dorm, err := h.DormService.GetDorm(c.Request.Context(), uid, dormID)
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DormFromModel(dorm))
}

func (h *DormHandler) CreateDorm(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	var req dto.CreateDormRequest
	if !bindJSON(c, &req) {
		return
	}
	dorm, err := h.DormService.CreateDorm(c.Request.Context(), uid, service.CreateDormInput{
		Name:      req.Name,
		ShortName: req.ShortName,
		OwnerID:   req.OwnerID,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.DormFromModel(dorm))
}

func (h *DormHandler) UpdateDorm(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.UpdateDormRequest
	if !bindJSON(c, &req) {
		return
	}
	dorm, err := h.DormService.UpdateDorm(c.Request.Context(), uid, dormID, service.UpdateDormInput{
		Name:      req.Name,
		ShortName: req.ShortName,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DormFromModel(dorm))
}

func (h *DormHandler) GetSettings(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	settings, err := h.DormService.GetSettings(c.Request.Context(), uid, dormID)
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DormSettingsFromModel(settings))
}

func (h *DormHandler) UpdateSettings(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.UpdateDormSettingsRequest
	if !bindJSON(c, &req) {
		return
	}
	settings, err := h.DormService.UpdateSettings(c.Request.Context(), uid, dormID, service.UpdateSettingsInput{
		WaterPerUnit:    req.WaterPerUnit,
		ElectricPerUnit: req.ElectricPerUnit,
		CommonFee:       req.CommonFee,
		LateFeePerDay:   req.LateFeePerDay,
		PromptPayID:     req.PromptPayID,
		PromptPayName:   req.PromptPayName,
		NoticeDays:      req.NoticeDays,
		ContractTerms:   req.ContractTerms,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DormSettingsFromModel(settings))
}

func (h *DormHandler) ListBuildings(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	buildings, err := h.DormService.ListBuildings(c.Request.Context(), uid, dormID)
	if err != nil {
		writeDormError(c, err)
		return
	}
	out := make([]dto.BuildingResponse, 0, len(buildings))
	for i := range buildings {
		out = append(out, dto.BuildingFromModel(&buildings[i]))
	}
	c.JSON(http.StatusOK, gin.H{"buildings": out})
}

func (h *DormHandler) CreateBuilding(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.CreateBuildingRequest
	if !bindJSON(c, &req) {
		return
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	building, err := h.DormService.CreateBuilding(c.Request.Context(), uid, dormID, service.CreateBuildingInput{
		Code:      req.Code,
		Label:     req.Label,
		SortOrder: sortOrder,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.BuildingFromModel(building))
}

func (h *DormHandler) UpdateBuilding(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	buildingID, ok := parseNestedID(c, "building")
	if !ok {
		return
	}
	var req dto.UpdateBuildingRequest
	if !bindJSON(c, &req) {
		return
	}
	building, err := h.DormService.UpdateBuilding(c.Request.Context(), uid, dormID, buildingID, service.UpdateBuildingInput{
		Code:      req.Code,
		Label:     req.Label,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.BuildingFromModel(building))
}

func (h *DormHandler) DeleteBuilding(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	buildingID, ok := parseNestedID(c, "building")
	if !ok {
		return
	}
	if err := h.DormService.DeleteBuilding(c.Request.Context(), uid, dormID, buildingID); err != nil {
		writeDormError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *DormHandler) ListRooms(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}

	var buildingID *uint
	if raw := strings.TrimSpace(c.Query("building")); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    "validation_error",
				Message: "building must be a positive id",
			})
			return
		}
		v := uint(id)
		buildingID = &v
	}

	var floor *uint8
	if raw := strings.TrimSpace(c.Query("floor")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < service.MinFloor || n > service.MaxFloor {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    "validation_error",
				Message: "floor must be between 1 and 100",
			})
			return
		}
		v := uint8(n)
		floor = &v
	}

	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !model.IsValidRoomStatus(status) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_room_status",
			Message: "invalid room status filter",
		})
		return
	}

	rooms, err := h.DormService.ListRooms(c.Request.Context(), uid, dormID, service.RoomListInput{
		BuildingID: buildingID,
		Floor:      floor,
		Status:     status,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	out := make([]dto.RoomResponse, 0, len(rooms))
	for i := range rooms {
		out = append(out, dto.RoomFromModel(&rooms[i]))
	}
	c.JSON(http.StatusOK, gin.H{"rooms": out})
}

func (h *DormHandler) GetRoom(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	roomID, ok := parseNestedID(c, "room")
	if !ok {
		return
	}
	room, err := h.DormService.GetRoom(c.Request.Context(), uid, dormID, roomID)
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.RoomFromModel(room))
}

func (h *DormHandler) CreateRoom(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	var req dto.CreateRoomRequest
	if !bindJSON(c, &req) {
		return
	}
	room, err := h.DormService.CreateRoom(c.Request.Context(), uid, dormID, service.CreateRoomInput{
		BuildingID: req.BuildingID,
		Number:     req.Number,
		Floor:      req.Floor,
		Rent:       req.Rent,
		Status:     req.Status,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.RoomFromModel(room))
}

func (h *DormHandler) UpdateRoom(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	roomID, ok := parseNestedID(c, "room")
	if !ok {
		return
	}
	var req dto.UpdateRoomRequest
	if !bindJSON(c, &req) {
		return
	}
	room, err := h.DormService.UpdateRoom(c.Request.Context(), uid, dormID, roomID, service.UpdateRoomInput{
		Number: req.Number,
		Floor:  req.Floor,
		Rent:   req.Rent,
		Status: req.Status,
	})
	if err != nil {
		writeDormError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.RoomFromModel(room))
}

func (h *DormHandler) DeleteRoom(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	dormID, ok := parseDormID(c)
	if !ok {
		return
	}
	roomID, ok := parseNestedID(c, "room")
	if !ok {
		return
	}
	if err := h.DormService.DeleteRoom(c.Request.Context(), uid, dormID, roomID); err != nil {
		writeDormError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseDormID(c *gin.Context) (uint, bool) {
	return parsePathID(c, "dormId", "invalid dorm id")
}

func parseNestedID(c *gin.Context, kind string) (uint, bool) {
	return parsePathID(c, "id", "invalid "+kind+" id")
}

func parsePathID(c *gin.Context, param, message string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: message,
		})
		return 0, false
	}
	return uint(id), true
}

func writeDormError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrDormNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "dorm not found"})
	case errors.Is(err, service.ErrBuildingNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: "not_found", Message: "building not found"})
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
	case errors.Is(err, service.ErrOwnerRequired):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "owner_id is required"})
	case errors.Is(err, service.ErrInvalidOwner):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_owner", Message: "owner_id must be an active user able to access their dorm"})
	case errors.Is(err, service.ErrInvalidDormName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "name must be 1-255 characters"})
	case errors.Is(err, service.ErrInvalidShortName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "short_name must be 1-64 characters"})
	case errors.Is(err, service.ErrInvalidMoney):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "amount must be a non-negative satang value of at most 1000000000"})
	case errors.Is(err, service.ErrInvalidPromptPay):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "promptpay_id must be a 10-digit phone number or a 13-digit national id"})
	case errors.Is(err, service.ErrInvalidPromptPayName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "promptpay_name must be 1-255 characters"})
	case errors.Is(err, service.ErrInvalidNoticeDays):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "notice_days must be between 0 and 365"})
	case errors.Is(err, service.ErrInvalidContractTerms):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "contract_terms is too long"})
	case errors.Is(err, service.ErrInvalidBuildingCode):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "code must be 1-8 characters"})
	case errors.Is(err, service.ErrInvalidBuildingLabel):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "label must be 1-64 characters"})
	case errors.Is(err, service.ErrInvalidRoomNumber):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "number must be 1-16 characters"})
	case errors.Is(err, service.ErrInvalidFloor):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "floor must be between 1 and 100"})
	case errors.Is(err, service.ErrInvalidRoomStatus):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "invalid_room_status", Message: "invalid room status"})
	case errors.Is(err, service.ErrOccupiedNotAssignable):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "occupied_not_assignable", Message: "occupied cannot be set manually; it is assigned when a tenant is linked to the room"})
	case errors.Is(err, service.ErrBuildingCodeTaken):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "building_code_taken", Message: "building code already exists in this dorm"})
	case errors.Is(err, service.ErrRoomNumberTaken):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "room_number_taken", Message: "room number already exists in this building"})
	case errors.Is(err, service.ErrBuildingHasRooms):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "building_has_rooms", Message: "building still has rooms"})
	case errors.Is(err, service.ErrBuildingHasHistory):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "building_has_history", Message: "building has history and cannot be deleted"})
	case errors.Is(err, service.ErrRoomNotVacant):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "room_not_vacant", Message: "only a vacant room can be deleted"})
	case errors.Is(err, service.ErrRoomHasHistory):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Code: "room_has_history", Message: "room has history and cannot be deleted"})
	case errors.Is(err, service.ErrNoUpdates):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: "validation_error", Message: "at least one field is required"})
	default:
		log.Printf("dorm error: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: "internal_error", Message: "something went wrong"})
	}
}
