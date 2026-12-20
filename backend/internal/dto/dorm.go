package dto

import (
	"time"

	"backend/internal/model"
)

type DormResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	ShortName string    `json:"short_name"`
	OwnerID   uint      `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FindDormsResponse struct {
	Dorms    []DormResponse `json:"dorms"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int64          `json:"total"`
}

type CreateDormRequest struct {
	Name      string `json:"name" binding:"required"`
	ShortName string `json:"short_name" binding:"required"`
	OwnerID   *uint  `json:"owner_id"`
}

type UpdateDormRequest struct {
	Name      *string `json:"name"`
	ShortName *string `json:"short_name"`
}

type DormSettingsResponse struct {
	DormID          uint      `json:"dorm_id"`
	WaterPerUnit    uint      `json:"water_per_unit"`
	ElectricPerUnit uint      `json:"electric_per_unit"`
	CommonFee       uint      `json:"common_fee"`
	LateFeePerDay   uint      `json:"late_fee_per_day"`
	PromptPayID     string    `json:"promptpay_id"`
	PromptPayName   string    `json:"promptpay_name"`
	NoticeDays      uint      `json:"notice_days"`
	ContractTerms   string    `json:"contract_terms"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdateDormSettingsRequest struct {
	WaterPerUnit    uint   `json:"water_per_unit"`
	ElectricPerUnit uint   `json:"electric_per_unit"`
	CommonFee       uint   `json:"common_fee"`
	LateFeePerDay   uint   `json:"late_fee_per_day"`
	PromptPayID     string `json:"promptpay_id"`
	PromptPayName   string `json:"promptpay_name"`
	NoticeDays      uint   `json:"notice_days"`
	ContractTerms   string `json:"contract_terms"`
}

type BuildingResponse struct {
	ID        uint      `json:"id"`
	DormID    uint      `json:"dorm_id"`
	Code      string    `json:"code"`
	Label     string    `json:"label"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateBuildingRequest struct {
	Code      string `json:"code" binding:"required"`
	Label     string `json:"label" binding:"required"`
	SortOrder *int   `json:"sort_order"`
}

type UpdateBuildingRequest struct {
	Code      *string `json:"code"`
	Label     *string `json:"label"`
	SortOrder *int    `json:"sort_order"`
}

type RoomResponse struct {
	ID           uint      `json:"id"`
	BuildingID   uint      `json:"building_id"`
	BuildingCode string    `json:"building_code"`
	Code         string    `json:"code"`
	Number       string    `json:"number"`
	Floor        uint8     `json:"floor"`
	Rent         uint      `json:"rent"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateRoomRequest struct {
	BuildingID uint   `json:"building_id" binding:"required"`
	Number     string `json:"number" binding:"required"`
	Floor      uint8  `json:"floor" binding:"required"`
	Rent       uint   `json:"rent"`
	Status     string `json:"status"`
}

type UpdateRoomRequest struct {
	Number *string `json:"number"`
	Floor  *uint8  `json:"floor"`
	Rent   *uint   `json:"rent"`
	Status *string `json:"status"`
}

func DormFromModel(d *model.Dorm) DormResponse {
	return DormResponse{
		ID:        d.ID,
		Name:      d.Name,
		ShortName: d.ShortName,
		OwnerID:   d.OwnerID,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func DormSettingsFromModel(s *model.DormSettings) DormSettingsResponse {
	return DormSettingsResponse{
		DormID:          s.DormID,
		WaterPerUnit:    s.WaterPerUnit,
		ElectricPerUnit: s.ElectricPerUnit,
		CommonFee:       s.CommonFee,
		LateFeePerDay:   s.LateFeePerDay,
		PromptPayID:     s.PromptPayID,
		PromptPayName:   s.PromptPayName,
		NoticeDays:      s.NoticeDays,
		ContractTerms:   s.ContractTerms,
		UpdatedAt:       s.UpdatedAt,
	}
}

func BuildingFromModel(b *model.Building) BuildingResponse {
	return BuildingResponse{
		ID:        b.ID,
		DormID:    b.DormID,
		Code:      b.Code,
		Label:     b.Label,
		SortOrder: b.SortOrder,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}
}

func RoomFromModel(r *model.Room) RoomResponse {
	buildingCode := ""
	if r.Building != nil {
		buildingCode = r.Building.Code
	}
	return RoomResponse{
		ID:           r.ID,
		BuildingID:   r.BuildingID,
		BuildingCode: buildingCode,
		Code:         model.RoomDisplayCode(buildingCode, r.Number),
		Number:       r.Number,
		Floor:        r.Floor,
		Rent:         r.Rent,
		Status:       r.Status,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}
