package dto

import (
	"time"

	"backend/internal/model"
)

type UserResponse struct {
	ID          uint          `json:"id"`
	Name        string        `json:"name"`
	Email       string        `json:"email"`
	Role        string        `json:"role"`
	Roles       []RoleSummary `json:"roles"`
	Permissions []string      `json:"permissions,omitempty"`
	Phone       *string       `json:"phone,omitempty"`
	IsActive    bool          `json:"is_active"`
	LastLoginAt *time.Time    `json:"last_login_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
}

type RoleSummary struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type FindUsersResponse struct {
	Users    []UserResponse `json:"users"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int64          `json:"total"`
}

type UpdateMeRequest struct {
	Name  *string `json:"name" binding:"omitempty,min=2,max=100"`
	Phone *string `json:"phone" binding:"omitempty,max=32"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

type ChangePasswordResponse struct {
	Message            string `json:"message"`
	CurrentSessionKept bool   `json:"current_session_kept"`
}

type CreateUserRequest struct {
	Name     string  `json:"name" binding:"required,min=2,max=100"`
	Email    string  `json:"email" binding:"required,email,max=255"`
	Password string  `json:"password" binding:"required,min=8,max=128"`
	Phone    *string `json:"phone" binding:"omitempty,max=32"`
}

type UpdateUserRequest struct {
	Name  *string `json:"name" binding:"omitempty,min=2,max=100"`
	Phone *string `json:"phone" binding:"omitempty,max=32"`
}

type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func UserFromModel(u *model.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       u.Email,
		Role:        u.Role,
		Roles:       legacyRoles(u.Role),
		Phone:       u.Phone,
		IsActive:    u.IsActive,
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
	}
}

// UserFromAccess augments a user with an effective authorization snapshot.
// includePermissions is true only for the account's own auth/me responses.
func UserFromAccess(u *model.User, actorRoles []string, names map[string]string, permissions []string, includePermissions bool) UserResponse {
	out := UserFromModel(u)
	out.Role = legacyPrimary(actorRoles)
	out.Roles = make([]RoleSummary, 0, len(actorRoles))
	for _, key := range actorRoles {
		name := names[key]
		if name == "" {
			name = key
		}
		out.Roles = append(out.Roles, RoleSummary{Key: key, Name: name})
	}
	if includePermissions {
		out.Permissions = permissions
		if out.Permissions == nil {
			out.Permissions = []string{}
		}
	}
	return out
}

func legacyPrimary(roles []string) string {
	for _, primary := range []string{"admin", "owner", "tenant", "user"} {
		for _, role := range roles {
			if role == primary {
				return primary
			}
		}
	}
	return "user"
}

func legacyRoles(role string) []RoleSummary {
	names := map[string]string{
		"user": "ผู้ใช้", "tenant": "ผู้เช่า", "owner": "เจ้าของหอ", "admin": "ผู้ดูแลระบบ",
	}
	if role == "" {
		return []RoleSummary{}
	}
	name := names[role]
	if name == "" {
		name = role
	}
	return []RoleSummary{{Key: role, Name: name}}
}
