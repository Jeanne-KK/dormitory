package dto

import (
	"time"

	"backend/internal/model"
)

// DateFormat is the wire format for contract dates (YYYY-MM-DD).
const DateFormat = "2006-01-02"

// FormatDate renders a date column as YYYY-MM-DD. time.Time is used in the
// model; the DTO carries strings.
func FormatDate(t time.Time) string {
	return t.Format(DateFormat)
}

type ContractResponse struct {
	ID             uint       `json:"id"`
	DormID         uint       `json:"dorm_id"`
	RoomID         uint       `json:"room_id"`
	RoomCode       string     `json:"room_code"`
	RoomNumber     string     `json:"room_number"`
	BuildingCode   string     `json:"building_code"`
	BuildingLabel  string     `json:"building_label"`
	UserID         *uint      `json:"user_id"`
	Name           string     `json:"name"`
	Phone          string     `json:"phone"`
	NationalID     *string    `json:"national_id"`
	EmergencyName  *string    `json:"emergency_name"`
	EmergencyPhone *string    `json:"emergency_phone"`
	Deposit        uint       `json:"deposit"`
	StartDate      string     `json:"start_date"`
	EndDate        string     `json:"end_date"`
	Status         string     `json:"status"`
	EndedAt        *time.Time `json:"ended_at"`
	EndNote        *string    `json:"end_note"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type FindContractsResponse struct {
	Contracts []ContractResponse `json:"contracts"`
	Page      int                `json:"page"`
	PageSize  int                `json:"page_size"`
	Total     int64              `json:"total"`
}

type CreateContractRequest struct {
	RoomID         uint    `json:"room_id" binding:"required"`
	Name           string  `json:"name" binding:"required"`
	Phone          string  `json:"phone" binding:"required"`
	NationalID     *string `json:"national_id"`
	EmergencyName  *string `json:"emergency_name"`
	EmergencyPhone *string `json:"emergency_phone"`
	Deposit        uint    `json:"deposit"`
	StartDate      string  `json:"start_date" binding:"required"`
	EndDate        string  `json:"end_date" binding:"required"`
	Email          *string `json:"email"`
}

type UpdateContractRequest struct {
	Name           *string `json:"name"`
	Phone          *string `json:"phone"`
	NationalID     *string `json:"national_id"`
	EmergencyName  *string `json:"emergency_name"`
	EmergencyPhone *string `json:"emergency_phone"`
	EndDate        *string `json:"end_date"`
}

type EndContractRequest struct {
	EndDate string `json:"end_date"`
	Note    string `json:"note"`
}

type MyContractDorm struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
}

type MyContractRoom struct {
	ID            uint   `json:"id"`
	Code          string `json:"code"`
	Number        string `json:"number"`
	Floor         uint8  `json:"floor"`
	Rent          uint   `json:"rent"`
	BuildingCode  string `json:"building_code"`
	BuildingLabel string `json:"building_label"`
}

type MyContractSettings struct {
	NoticeDays    uint   `json:"notice_days"`
	ContractTerms string `json:"contract_terms"`
	PromptPayID   string `json:"promptpay_id"`
	PromptPayName string `json:"promptpay_name"`
}

type MyContractResponse struct {
	Contract ContractResponse   `json:"contract"`
	Dorm     MyContractDorm     `json:"dorm"`
	Room     MyContractRoom     `json:"room"`
	Settings MyContractSettings `json:"settings"`
}

func ContractFromModel(c *model.Contract) ContractResponse {
	roomNumber, buildingCode, buildingLabel := "", "", ""
	if c.Room != nil {
		roomNumber = c.Room.Number
		if c.Room.Building != nil {
			buildingCode = c.Room.Building.Code
			buildingLabel = c.Room.Building.Label
		}
	}
	return ContractResponse{
		ID:             c.ID,
		DormID:         c.DormID,
		RoomID:         c.RoomID,
		RoomCode:       model.RoomDisplayCode(buildingCode, roomNumber),
		RoomNumber:     roomNumber,
		BuildingCode:   buildingCode,
		BuildingLabel:  buildingLabel,
		UserID:         c.UserID,
		Name:           c.Name,
		Phone:          c.Phone,
		NationalID:     c.NationalID,
		EmergencyName:  c.EmergencyName,
		EmergencyPhone: c.EmergencyPhone,
		Deposit:        c.Deposit,
		StartDate:      FormatDate(c.StartDate),
		EndDate:        FormatDate(c.EndDate),
		Status:         c.Status,
		EndedAt:        c.EndedAt,
		EndNote:        c.EndNote,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}

func MyContractFromModel(c *model.Contract, dorm *model.Dorm, settings *model.DormSettings) MyContractResponse {
	resp := MyContractResponse{Contract: ContractFromModel(c)}
	if dorm != nil {
		resp.Dorm = MyContractDorm{ID: dorm.ID, Name: dorm.Name, ShortName: dorm.ShortName}
	}
	if c.Room != nil {
		room := MyContractRoom{
			ID:     c.Room.ID,
			Number: c.Room.Number,
			Floor:  c.Room.Floor,
			Rent:   c.Room.Rent,
		}
		if c.Room.Building != nil {
			room.BuildingCode = c.Room.Building.Code
			room.BuildingLabel = c.Room.Building.Label
		}
		room.Code = model.RoomDisplayCode(room.BuildingCode, room.Number)
		resp.Room = room
	}
	if settings != nil {
		resp.Settings = MyContractSettings{
			NoticeDays:    settings.NoticeDays,
			ContractTerms: settings.ContractTerms,
			PromptPayID:   settings.PromptPayID,
			PromptPayName: settings.PromptPayName,
		}
	}
	return resp
}
