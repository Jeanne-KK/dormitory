package model

import "time"

// Permission is the runtime source of truth for permission codes. Rows are
// changed only by the startup reconciler; there is no CRUD API for them.
type Permission struct {
	Code        string    `gorm:"column:code;primaryKey;size:100" json:"code"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	Group       string    `gorm:"column:permission_group;size:100;not null;default:''" json:"group"`
	Status      string    `gorm:"size:16;not null;default:'active'" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Permission) TableName() string { return "permissions" }

type Role struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Key         string    `gorm:"column:role_key;size:64;uniqueIndex;not null" json:"key"`
	Name        string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	IsSystem    bool      `gorm:"not null;default:false" json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Role) TableName() string { return "roles" }

type RolePermission struct {
	RoleID         uint   `gorm:"column:role_id;primaryKey" json:"role_id"`
	PermissionCode string `gorm:"column:permission_code;primaryKey;size:100" json:"permission_code"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type UserRole struct {
	UserID     uint      `gorm:"column:user_id;primaryKey" json:"user_id"`
	RoleID     uint      `gorm:"column:role_id;primaryKey" json:"role_id"`
	AssignedAt time.Time `gorm:"column:assigned_at;autoCreateTime" json:"assigned_at"`
}

func (UserRole) TableName() string { return "user_roles" }

// RoleView is a small response projection with computed API capabilities.
type RoleView struct {
	ID          uint     `json:"id"`
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	IsSystem    bool     `json:"is_system"`
	Editable    bool     `json:"editable"`
	Assignable  bool     `json:"assignable"`
	Permissions []string `json:"permissions"`
}
