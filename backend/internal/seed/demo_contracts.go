package seed

import (
	"time"
)

// Demo contract term: a one-year lease starting 2026-06-01. Local midnight
// keeps the DATE columns on the same calendar day regardless of server zone.
var (
	DemoContractStart = time.Date(2026, time.June, 1, 0, 0, 0, 0, time.Local)
	DemoContractEnd   = time.Date(2027, time.May, 31, 0, 0, 0, 0, time.Local)
)

type DemoContract struct {
	BuildingCode   string
	RoomNumber     string
	Name           string
	Phone          string
	NationalID     string
	EmergencyName  string
	EmergencyPhone string
}

// DemoContracts mirrors the occupied rooms of DemoRooms (A-305 occupied,
// A-201 and B-102 stored as occupied from the frontend "overdue" overlay).
func DemoContracts() []DemoContract {
	return []DemoContract{
		{
			BuildingCode:   "A",
			RoomNumber:     "305",
			Name:           "สมชาย ใจดี",
			Phone:          "081-234-5678",
			NationalID:     "1234567890123",
			EmergencyName:  "สมศรี ใจดี",
			EmergencyPhone: "084-567-8901",
		},
		{
			BuildingCode:   "A",
			RoomNumber:     "201",
			Name:           "สมหญิง รักเรียน",
			Phone:          "082-345-6789",
			NationalID:     "2345678901234",
			EmergencyName:  "สมศรี รักเรียน",
			EmergencyPhone: "085-678-9012",
		},
		{
			BuildingCode:   "B",
			RoomNumber:     "102",
			Name:           "ธนกร มั่นคง",
			Phone:          "083-456-7890",
			NationalID:     "3456789012345",
			EmergencyName:  "ธนวรรณ มั่นคง",
			EmergencyPhone: "086-789-0123",
		},
	}
}

// DemoContractDeposit is two months of rent in satang.
func DemoContractDeposit(rent uint) uint {
	return rent * 2
}
