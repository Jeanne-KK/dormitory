package model

import "time"

const (
	BillStatusIssued      = "issued"
	BillStatusPendingSlip = "pending_slip"
	BillStatusPaid        = "paid"
)

func IsValidBillStatus(status string) bool {
	switch status {
	case BillStatusIssued, BillStatusPendingSlip, BillStatusPaid:
		return true
	default:
		return false
	}
}

const (
	SlipStatusPending  = "pending"
	SlipStatusApproved = "approved"
	SlipStatusRejected = "rejected"
)

func IsValidSlipStatus(status string) bool {
	switch status {
	case SlipStatusPending, SlipStatusApproved, SlipStatusRejected:
		return true
	default:
		return false
	}
}

// MeterReading stores one utility reading per room per period. period is
// CHAR(7) 'YYYY-MM'; water/electric are meter units, not money. The
// UNIQUE(room_id, period) index backs the Upsert repository method.
type MeterReading struct {
	ID        uint      `json:"id"`
	RoomID    uint      `json:"room_id"`
	Period    string    `gorm:"type:char(7);not null" json:"period"`
	Water     uint      `json:"water"`
	Electric  uint      `json:"electric"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Room      *Room     `gorm:"foreignKey:RoomID" json:"-"`
}

// Bill is one room's invoice for one period. Money fields are integer
// satang. water_units/electric_units are the consumption used to compute
// the fees, kept on the row so later rate changes never rewrite history.
type Bill struct {
	ID            uint       `json:"id"`
	DormID        uint       `json:"dorm_id"`
	RoomID        uint       `json:"room_id"`
	ContractID    uint       `json:"contract_id"`
	Period        string     `gorm:"type:char(7);not null" json:"period"`
	DueDate       time.Time  `json:"due_date"`
	Status        string     `gorm:"type:enum('issued','pending_slip','paid');not null;default:issued" json:"status"`
	Rent          uint       `json:"rent"`
	WaterFee      uint       `json:"water_fee"`
	ElectricFee   uint       `json:"electric_fee"`
	CommonFee     uint       `json:"common_fee"`
	LateFee       uint       `json:"late_fee"`
	WaterUnits    uint       `json:"water_units"`
	ElectricUnits uint       `json:"electric_units"`
	Total         uint       `json:"total"`
	PaidAt        *time.Time `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Room          *Room      `gorm:"foreignKey:RoomID" json:"-"`
	Contract      *Contract  `gorm:"foreignKey:ContractID" json:"-"`
}

// PaymentSlip is one tenant slip submission for a bill. One row per
// submission: a rejected slip is never reused, the tenant uploads a new
// row and the latest one per bill decides the review state.
type PaymentSlip struct {
	ID            uint       `json:"id"`
	BillID        uint       `json:"bill_id"`
	UserID        *uint      `json:"user_id"`
	FilePath      string     `json:"file_path"`
	OriginalName  string     `json:"original_name"`
	TransferredAt *time.Time `json:"transferred_at"`
	Status        string     `gorm:"type:enum('pending','approved','rejected');not null;default:pending" json:"status"`
	RejectReason  *string    `json:"reject_reason"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Bill          *Bill      `gorm:"foreignKey:BillID" json:"-"`
}
