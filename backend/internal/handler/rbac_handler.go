package handler

import (
	"errors"
	"log"
	"net/http"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type RBACHandler struct {
	RBAC *service.RBACService
}

func NewRBACHandler(rbac *service.RBACService) *RBACHandler {
	return &RBACHandler{RBAC: rbac}
}

func (h *RBACHandler) ListPermissions(c *gin.Context) {
	permissions, err := h.RBAC.ListPermissions(c.Request.Context())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	out := make([]dto.PermissionResponse, 0, len(permissions))
	for _, permission := range permissions {
		out = append(out, dto.PermissionResponse{
			Code: permission.Code, Description: permission.Description, Group: permission.Group,
			Reserved: authz.IsReserved(permission.Code),
		})
	}
	c.JSON(http.StatusOK, gin.H{"permissions": out})
}

func (h *RBACHandler) ListRoles(c *gin.Context) {
	roles, err := h.RBAC.ListRoles(c.Request.Context())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if !bindJSON(c, &req) {
		return
	}
	role, err := h.RBAC.CreateRole(c.Request.Context(), service.CreateRoleInput{
		Name: req.Name, Description: req.Description, Permissions: req.Permissions,
	})
	if err != nil {
		writeRBACError(c, err)
		return
	}
	c.JSON(http.StatusCreated, role)
}

func (h *RBACHandler) UpdateRole(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	var req dto.UpdateRoleRequest
	if !bindJSON(c, &req) {
		return
	}
	role, err := h.RBAC.UpdateRole(c.Request.Context(), id, service.RoleInput{
		Name: req.Name, Description: req.Description, Permissions: req.Permissions,
	})
	if err != nil {
		writeRBACError(c, err)
		return
	}
	c.JSON(http.StatusOK, role)
}

func (h *RBACHandler) DeleteRole(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	if err := h.RBAC.DeleteRole(c.Request.Context(), id); err != nil {
		writeRBACError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *RBACHandler) AssignRoles(c *gin.Context) {
	targetID, ok := parseUserID(c)
	if !ok {
		return
	}
	actorID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req dto.AssignRolesRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.RoleIDs == nil {
		writeRBACError(c, service.ErrInvalidRoleAssignment)
		return
	}
	if err := h.RBAC.AssignRoles(c.Request.Context(), actorID, targetID, *req.RoleIDs); err != nil {
		writeRBACError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "roles updated"})
}

func writeRBACError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, authz.ErrForbidden):
		respondRBACError(c, http.StatusForbidden, "forbidden", "insufficient permissions")
	case errors.Is(err, authz.ErrPrivilegeEscalation):
		respondRBACError(c, http.StatusForbidden, "privilege_escalation_denied", "cannot grant permissions you do not hold")
	case errors.Is(err, service.ErrSystemRoleImmutable):
		respondRBACError(c, http.StatusForbidden, "system_role_immutable", "system roles cannot be edited or deleted")
	case errors.Is(err, service.ErrCannotChangeOwnRoles):
		respondRBACError(c, http.StatusForbidden, "cannot_change_own_roles", "cannot change your own roles")
	case errors.Is(err, service.ErrInvalidPermission):
		respondRBACError(c, http.StatusUnprocessableEntity, "invalid_permission", "permission code is absent or deprecated")
	case errors.Is(err, service.ErrReservedPermission):
		respondRBACError(c, http.StatusUnprocessableEntity, "reserved_permission", "reserved permissions cannot be assigned to custom roles")
	case errors.Is(err, service.ErrInvalidRoleAssignment):
		respondRBACError(c, http.StatusUnprocessableEntity, "invalid_role_assignment", "user and tenant roles are managed by the system")
	case errors.Is(err, service.ErrInvalidRoleInput):
		respondRBACError(c, http.StatusUnprocessableEntity, "validation_error", "invalid role name or description")
	case errors.Is(err, service.ErrRoleNameTaken):
		respondRBACError(c, http.StatusConflict, "role_name_taken", "role name is already in use")
	case errors.Is(err, service.ErrRoleInUse):
		respondRBACError(c, http.StatusConflict, "role_in_use", "role is still assigned to users")
	case errors.Is(err, service.ErrLastPrivilegeHolder):
		respondRBACError(c, http.StatusConflict, "last_privilege_holder", "at least one active user with roles.manage must remain")
	case errors.Is(err, service.ErrRoleNotFound):
		respondRBACError(c, http.StatusNotFound, "role_not_found", "role not found")
	case errors.Is(err, service.ErrUserNotFound):
		respondRBACError(c, http.StatusNotFound, "not_found", "user not found")
	case errors.Is(err, service.ErrAccountInactive):
		respondRBACError(c, http.StatusForbidden, "account_inactive", "account is inactive")
	default:
		log.Printf("rbac error: %v", err)
		respondRBACError(c, http.StatusInternalServerError, "internal_error", "something went wrong")
	}
}

func respondRBACError(c *gin.Context, status int, code, message string) {
	c.JSON(status, dto.ErrorResponse{Code: code, Message: message})
}
