package model

import (
	"strings"
	"time"
	"unicode"
)

const SatangPerBaht = 100

func BahtToSatang(baht int) int {
	if baht < 0 {
		return 0
	}
	return baht * SatangPerBaht
}

type Dorm struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	ShortName string    `json:"short_name"`
	OwnerID   uint      `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (DormSettings) TableName() string {
	return "dorm_settings"
}

type DormSettings struct {
	DormID          uint `gorm:"primaryKey" json:"dorm_id"`
	WaterPerUnit    uint `json:"water_per_unit"`
	ElectricPerUnit uint `json:"electric_per_unit"`
	CommonFee       uint `json:"common_fee"`
	LateFeePerDay   uint `json:"late_fee_per_day"`
	// The migration columns are promptpay_id/promptpay_name (no underscore
	// before "pay"); the gorm tags keep the model mapping aligned with them.
	PromptPayID   string    `gorm:"column:promptpay_id" json:"promptpay_id"`
	PromptPayName string    `gorm:"column:promptpay_name" json:"promptpay_name"`
	NoticeDays    uint      `json:"notice_days"`
	ContractTerms string    `json:"contract_terms"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Building struct {
	ID        uint      `json:"id"`
	DormID    uint      `json:"dorm_id"`
	Code      string    `json:"code"`
	Label     string    `json:"label"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	RoomStatusVacant      = "vacant"
	RoomStatusOccupied    = "occupied"
	RoomStatusMaintenance = "maintenance"
	RoomStatusReserved    = "reserved"
)

func IsValidRoomStatus(status string) bool {
	switch status {
	case RoomStatusVacant, RoomStatusOccupied, RoomStatusMaintenance, RoomStatusReserved:
		return true
	default:
		return false
	}
}

// MapSeedRoomStatus maps a frontend mock status onto a stored operational
// status. "overdue" is a billing overlay, not a room status, so it becomes occupied.
func MapSeedRoomStatus(status string) string {
	if status == "overdue" {
		return RoomStatusOccupied
	}
	if IsValidRoomStatus(status) {
		return status
	}
	return ""
}

type Room struct {
	ID         uint      `json:"id"`
	BuildingID uint      `json:"building_id"`
	Number     string    `json:"number"`
	Floor      uint8     `json:"floor"`
	Rent       uint      `json:"rent"`
	Status     string    `gorm:"type:enum('vacant','occupied','maintenance','reserved');not null;default:vacant" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Building   *Building `gorm:"foreignKey:BuildingID" json:"-"`
}

func NormalizePromptPay(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func IsValidPromptPay(value string) bool {
	digits := NormalizePromptPay(value)
	if len(digits) != 10 && len(digits) != 13 {
		return false
	}
	for _, r := range digits {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func RoomDisplayCode(buildingCode, number string) string {
	if buildingCode == "" {
		return number
	}
	return buildingCode + "-" + number
}
