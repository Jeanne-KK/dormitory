package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"backend/internal/authz"
	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/model"
	authcookie "backend/internal/pkg/cookie"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService *service.UserService
	RBAC        *service.RBACService
	Config      *config.Config
}

func NewUserHandler(userService *service.UserService, cfg *config.Config, rbac ...*service.RBACService) *UserHandler {
	h := &UserHandler{
		UserService: userService,
		Config:      cfg,
	}
	if len(rbac) > 0 {
		h.RBAC = rbac[0]
	}
	return h
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateMeRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.Name == nil && req.Phone == nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "at least one of name or phone is required",
		})
		return
	}

	user, err := h.UserService.UpdateProfile(c.Request.Context(), uid, req.Name, req.Phone)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.userResponse(c, user, true))
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}

	var req dto.ChangePasswordRequest
	if !bindJSON(c, &req) {
		return
	}

	raw, _ := authcookie.RefreshTokenFromRequest(c, h.Config.Cookie)
	kept, err := h.UserService.ChangePassword(c.Request.Context(), uid, req.OldPassword, req.NewPassword, raw)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ChangePasswordResponse{
		Message:            "password updated",
		CurrentSessionKept: kept,
	})
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	role := strings.TrimSpace(c.Query("role"))

	var isActive *bool
	if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    "validation_error",
				Message: "is_active must be true or false",
			})
			return
		}
		isActive = &parsed
	}

	page, pageSize := parsePage(c.Query("page"), c.Query("page_size"))
	result, err := h.UserService.List(c.Request.Context(), c.Query("q"), role, isActive, page, pageSize)
	if err != nil {
		writeUserError(c, err)
		return
	}

	out := make([]dto.UserResponse, 0, len(result.Users))
	for i := range result.Users {
		out = append(out, h.userResponse(c, &result.Users[i], false))
	}
	c.JSON(http.StatusOK, dto.FindUsersResponse{
		Users:    out,
		Page:     result.Page,
		PageSize: result.PageSize,
		Total:    result.Total,
	})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	user, err := h.UserService.GetByID(c.Request.Context(), id)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.userResponse(c, user, false))
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if !bindJSON(c, &req) {
		return
	}

	user, err := h.UserService.Create(c.Request.Context(), req.Name, req.Email, req.Password, req.Phone)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusCreated, h.userResponse(c, user, false))
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	actorID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateUserRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.Name == nil && req.Phone == nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "at least one of name or phone is required",
		})
		return
	}

	user, err := h.UserService.Update(c.Request.Context(), actorID, id, req.Name, req.Phone)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.userResponse(c, user, false))
}

func (h *UserHandler) DeactivateUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	actorID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := h.UserService.Deactivate(c.Request.Context(), actorID, id)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.userResponse(c, user, false))
}

func (h *UserHandler) ActivateUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	user, err := h.UserService.Activate(c.Request.Context(), id)
	if err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.userResponse(c, user, false))
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	var req dto.ResetPasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.UserService.ResetPassword(c.Request.Context(), id, req.Password); err != nil {
		writeUserError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "password reset"})
}

func (h *UserHandler) userResponse(c *gin.Context, user *model.User, includePermissions bool) dto.UserResponse {
	if h.RBAC == nil {
		return dto.UserFromModel(user)
	}
	actor, err := h.RBAC.Actor(c.Request.Context(), user.ID)
	if err != nil || actor == nil {
		log.Printf("user response: load role snapshot for user %d: %v", user.ID, err)
		return dto.UserFromModel(user)
	}
	names, err := h.RBAC.RoleNameMap(c.Request.Context())
	if err != nil {
		log.Printf("user response: load role names: %v", err)
	}
	return dto.UserFromAccess(user, actor.Roles, names, actor.Permissions, includePermissions)
}

func currentUserID(c *gin.Context) (uint, bool) {
	userID, ok := c.Get(middleware.ContextUserIDKey)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return 0, false
	}
	uid, ok := userID.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return 0, false
	}
	return uid, true
}

func parseUserID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "invalid user id",
		})
		return 0, false
	}
	return uint(id), true
}

func parsePage(rawPage, rawSize string) (int, int) {
	page := service.DefaultPage
	if rawPage != "" {
		if n, err := strconv.Atoi(rawPage); err == nil && n > 0 {
			page = n
		}
	}
	pageSize := service.DefaultPageSize
	if rawSize != "" {
		if n, err := strconv.Atoi(rawSize); err == nil && n > 0 {
			pageSize = n
		}
	}
	if pageSize > service.MaxPageSize {
		pageSize = service.MaxPageSize
	}
	return page, pageSize
}

func writeUserError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    "not_found",
			Message: "user not found",
		})
	case errors.Is(err, service.ErrAccountInactive):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Code:    "account_inactive",
			Message: "account is inactive",
		})
	case errors.Is(err, service.ErrEmailTaken):
		c.JSON(http.StatusConflict, dto.ErrorResponse{
			Code:    "email_taken",
			Message: "email already registered",
		})
	case errors.Is(err, service.ErrInvalidRole):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_role",
			Message: "invalid role",
		})
	case errors.Is(err, service.ErrCannotChangeOwnRole):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Code:    "cannot_change_own_role",
			Message: "cannot change your own role",
		})
	case errors.Is(err, service.ErrCannotDeactivateSelf):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Code:    "cannot_deactivate_self",
			Message: "cannot deactivate your own account",
		})
	case errors.Is(err, service.ErrLastAdmin):
		c.JSON(http.StatusConflict, dto.ErrorResponse{
			Code:    "last_admin",
			Message: "at least one active admin must remain",
		})
	case errors.Is(err, service.ErrLastPrivilegeHolder):
		c.JSON(http.StatusConflict, dto.ErrorResponse{
			Code:    "last_privilege_holder",
			Message: "at least one active user with roles.manage must remain",
		})
	case errors.Is(err, authz.ErrForbidden):
		c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Code:    "forbidden",
			Message: "insufficient permissions",
		})
	case errors.Is(err, service.ErrInvalidPassword):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "invalid_password",
			Message: "current password is incorrect",
		})
	case errors.Is(err, service.ErrInvalidNewPassword):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "password must be 8-128 characters",
		})
	case errors.Is(err, service.ErrSamePassword):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "same_password",
			Message: "new password must be different from the current password",
		})
	case errors.Is(err, service.ErrNoUpdates):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "at least one field is required",
		})
	case errors.Is(err, service.ErrInvalidName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "name must be 2-100 characters",
		})
	case errors.Is(err, service.ErrInvalidPhone):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    "validation_error",
			Message: "phone must be at most 32 characters",
		})
	default:
		log.Printf("user error: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    "internal_error",
			Message: "something went wrong",
		})
	}
}
