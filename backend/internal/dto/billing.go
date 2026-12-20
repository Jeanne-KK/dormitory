package dto

import (
	"time"

	"backend/internal/model"
)

// PeriodFormat is the wire format for billing periods (YYYY-MM).
const PeriodFormat = "2006-01"

// MeterRoomEntry is one row of the GET meters response: a room of the dorm
// with its previous reading, this period's reading (null when not yet
// recorded), and the active tenant name ("" when the room has none).
type MeterRoomEntry struct {
	RoomID          uint   `json:"room_id"`
	RoomCode        string `json:"room_code"`
	RoomNumber      string `json:"room_number"`
	BuildingCode    string `json:"building_code"`
	BuildingLabel   string `json:"building_label"`
	Floor           uint8  `json:"floor"`
	Rent            uint   `json:"rent"`
	RoomStatus      string `json:"room_status"`
	TenantName      string `json:"tenant_name"`
	WaterPrev       uint   `json:"water_prev"`
	ElectricPrev    uint   `json:"electric_prev"`
	WaterCurrent    *uint  `json:"water_current"`
	ElectricCurrent *uint  `json:"electric_current"`
	Recorded        bool   `json:"recorded"`
}

type MeterStatusResponse struct {
	Period string           `json:"period"`
	Rooms  []MeterRoomEntry `json:"rooms"`
}

type MeterReadingResponse struct {
	ID           uint      `json:"id"`
	RoomID       uint      `json:"room_id"`
	RoomCode     string    `json:"room_code"`
	RoomNumber   string    `json:"room_number"`
	BuildingCode string    `json:"building_code"`
	Period       string    `json:"period"`
	Water        uint      `json:"water"`
	Electric     uint      `json:"electric"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SaveMetersResponse struct {
	Readings []MeterReadingResponse `json:"readings"`
}

// BillSlipSummary is the latest slip of a bill in BillResponse.
type BillSlipSummary struct {
	ID            uint       `json:"id"`
	Status        string     `json:"status"`
	RejectReason  *string    `json:"reject_reason"`
	TransferredAt *time.Time `json:"transferred_at"`
}

// BillResponse is one bill row. Money fields are satang. overdue is
// computed, not stored: due_date is before the reference day and the bill
// is not paid yet.
type BillResponse struct {
	ID            uint             `json:"id"`
	DormID        uint             `json:"dorm_id"`
	RoomID        uint             `json:"room_id"`
	RoomCode      string           `json:"room_code"`
	RoomNumber    string           `json:"room_number"`
	BuildingCode  string           `json:"building_code"`
	ContractID    uint             `json:"contract_id"`
	TenantName    string           `json:"tenant_name"`
	Period        string           `json:"period"`
	DueDate       string           `json:"due_date"`
	Status        string           `json:"status"`
	Rent          uint             `json:"rent"`
	WaterFee      uint             `json:"water_fee"`
	ElectricFee   uint             `json:"electric_fee"`
	CommonFee     uint             `json:"common_fee"`
	LateFee       uint             `json:"late_fee"`
	Total         uint             `json:"total"`
	WaterUnits    uint             `json:"water_units"`
	ElectricUnits uint             `json:"electric_units"`
	Overdue       bool             `json:"overdue"`
	PaidAt        *time.Time       `json:"paid_at"`
	LatestSlip    *BillSlipSummary `json:"latest_slip"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

type FindBillsResponse struct {
	Bills    []BillResponse `json:"bills"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int64          `json:"total"`
}

// SkippedRoomResponse explains one room that IssueBills skipped.
type SkippedRoomResponse struct {
	RoomID   uint   `json:"room_id"`
	RoomCode string `json:"room_code"`
	Reason   string `json:"reason"`
}

type IssueBillsResponse struct {
	Period  string                `json:"period"`
	Bills   []BillResponse        `json:"bills"`
	Skipped []SkippedRoomResponse `json:"skipped"`
}

// SlipResponse is one payment slip row joined with its bill. amount is the
// bill total in satang.
type SlipResponse struct {
	ID            uint       `json:"id"`
	BillID        uint       `json:"bill_id"`
	RoomID        uint       `json:"room_id"`
	RoomCode      string     `json:"room_code"`
	RoomNumber    string     `json:"room_number"`
	TenantName    string     `json:"tenant_name"`
	BillPeriod    string     `json:"bill_period"`
	BillStatus    string     `json:"bill_status"`
	Amount        uint       `json:"amount"`
	FileName      string     `json:"file_name"`
	TransferredAt *time.Time `json:"transferred_at"`
	Status        string     `json:"status"`
	RejectReason  *string    `json:"reject_reason"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type FindSlipsResponse struct {
	Slips    []SlipResponse `json:"slips"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int64          `json:"total"`
}

type MeterReadingInput struct {
	RoomID   uint `json:"room_id"`
	Water    uint `json:"water"`
	Electric uint `json:"electric"`
}

type SaveMetersRequest struct {
	Period   string              `json:"period" binding:"required"`
	Readings []MeterReadingInput `json:"readings"`
}

type IssueBillsRequest struct {
	Period  string  `json:"period" binding:"required"`
	RoomIDs []uint  `json:"room_ids"`
	DueDate *string `json:"due_date"`
}

type ReviewSlipRequest struct {
	Action       string `json:"action" binding:"required"`
	RejectReason string `json:"reject_reason"`
}

// MeterRoomEntryFromParts assembles one meter status row. prev is the
// latest reading strictly before the period (nil means 0), current is this
// period's reading (nil means not recorded yet).
func MeterRoomEntryFromParts(room *model.Room, tenantName string, prev, current *model.MeterReading) MeterRoomEntry {
	entry := MeterRoomEntry{
		RoomID:     room.ID,
		RoomNumber: room.Number,
		Floor:      room.Floor,
		Rent:       room.Rent,
		RoomStatus: room.Status,
		TenantName: tenantName,
	}
	if room.Building != nil {
		entry.BuildingCode = room.Building.Code
		entry.BuildingLabel = room.Building.Label
	}
	entry.RoomCode = model.RoomDisplayCode(entry.BuildingCode, entry.RoomNumber)
	if prev != nil {
		entry.WaterPrev = prev.Water
		entry.ElectricPrev = prev.Electric
	}
	if current != nil {
		water, electric := current.Water, current.Electric
		entry.WaterCurrent = &water
		entry.ElectricCurrent = &electric
		entry.Recorded = true
	}
	return entry
}

func MeterReadingFromModel(r *model.MeterReading) MeterReadingResponse {
	resp := MeterReadingResponse{
		ID:        r.ID,
		RoomID:    r.RoomID,
		Period:    r.Period,
		Water:     r.Water,
		Electric:  r.Electric,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	if r.Room != nil {
		resp.RoomNumber = r.Room.Number
		if r.Room.Building != nil {
			resp.BuildingCode = r.Room.Building.Code
		}
		resp.RoomCode = model.RoomDisplayCode(resp.BuildingCode, resp.RoomNumber)
	}
	return resp
}

// BillFromModel maps a bill with its room/contract preloaded. latestSlip
// may be nil. ref is the reference day (midnight): a bill is overdue when
// its due date is strictly before it and it is not paid.
func BillFromModel(b *model.Bill, latestSlip *model.PaymentSlip, ref time.Time) BillResponse {
	resp := BillResponse{
		ID:            b.ID,
		DormID:        b.DormID,
		RoomID:        b.RoomID,
		ContractID:    b.ContractID,
		Period:        b.Period,
		DueDate:       FormatDate(b.DueDate),
		Status:        b.Status,
		Rent:          b.Rent,
		WaterFee:      b.WaterFee,
		ElectricFee:   b.ElectricFee,
		CommonFee:     b.CommonFee,
		LateFee:       b.LateFee,
		Total:         b.Total,
		WaterUnits:    b.WaterUnits,
		ElectricUnits: b.ElectricUnits,
		PaidAt:        b.PaidAt,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
	if b.Room != nil {
		resp.RoomNumber = b.Room.Number
		if b.Room.Building != nil {
			resp.BuildingCode = b.Room.Building.Code
		}
		resp.RoomCode = model.RoomDisplayCode(resp.BuildingCode, resp.RoomNumber)
	}
	if b.Contract != nil {
		resp.TenantName = b.Contract.Name
	}
	resp.Overdue = b.Status != model.BillStatusPaid && b.DueDate.Before(ref)
	if latestSlip != nil {
		resp.LatestSlip = &BillSlipSummary{
			ID:            latestSlip.ID,
			Status:        latestSlip.Status,
			RejectReason:  latestSlip.RejectReason,
			TransferredAt: latestSlip.TransferredAt,
		}
	}
	return resp
}

// SlipFromModel maps a slip with its bill (room/contract preloaded) set on
// the association.
func SlipFromModel(s *model.PaymentSlip) SlipResponse {
	resp := SlipResponse{
		ID:            s.ID,
		BillID:        s.BillID,
		FileName:      s.OriginalName,
		TransferredAt: s.TransferredAt,
		Status:        s.Status,
		RejectReason:  s.RejectReason,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
	if s.Bill != nil {
		resp.BillPeriod = s.Bill.Period
		resp.BillStatus = s.Bill.Status
		resp.Amount = s.Bill.Total
		if s.Bill.Room != nil {
			buildingCode := ""
			resp.RoomID = s.Bill.RoomID
			resp.RoomNumber = s.Bill.Room.Number
			if s.Bill.Room.Building != nil {
				buildingCode = s.Bill.Room.Building.Code
			}
			resp.RoomCode = model.RoomDisplayCode(buildingCode, resp.RoomNumber)
		}
		if s.Bill.Contract != nil {
			resp.TenantName = s.Bill.Contract.Name
		}
	}
	return resp
}
