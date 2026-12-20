package dto

import "backend/internal/model"

type PermissionResponse struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Reserved    bool   `json:"reserved"`
}

type RoleResponse = model.RoleView

type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=100"`
	Description string   `json:"description" binding:"omitempty,max=255"`
	Permissions []string `json:"permissions"`
}

type UpdateRoleRequest struct {
	Name        *string   `json:"name" binding:"omitempty,min=2,max=100"`
	Description *string   `json:"description" binding:"omitempty,max=255"`
	Permissions *[]string `json:"permissions"`
}

type AssignRolesRequest struct {
	RoleIDs *[]uint `json:"role_ids" binding:"required"`
}
