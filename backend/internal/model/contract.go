package model

import "time"

const (
	ContractStatusActive = "active"
	ContractStatusEnded  = "ended"
)

func IsValidContractStatus(status string) bool {
	switch status {
	case ContractStatusActive, ContractStatusEnded:
		return true
	default:
		return false
	}
}

// Contract links a room to a tenant for a fixed term. Money (deposit) is
// stored as integer satang. UserID is NULL for walk-in tenants; when set it
// must be the only active binding for that user. Dates are DATE columns.
type Contract struct {
	ID             uint       `json:"id"`
	DormID         uint       `json:"dorm_id"`
	RoomID         uint       `json:"room_id"`
	UserID         *uint      `json:"user_id"`
	Name           string     `json:"name"`
	Phone          string     `json:"phone"`
	NationalID     *string    `json:"national_id"`
	EmergencyName  *string    `json:"emergency_name"`
	EmergencyPhone *string    `json:"emergency_phone"`
	Deposit        uint       `json:"deposit"`
	StartDate      time.Time  `json:"start_date"`
	EndDate        time.Time  `json:"end_date"`
	Status         string     `gorm:"type:enum('active','ended');not null;default:active" json:"status"`
	EndedAt        *time.Time `json:"ended_at"`
	EndNote        *string    `json:"end_note"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Room           *Room      `gorm:"foreignKey:RoomID" json:"-"`
}
