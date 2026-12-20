package seed

import (
	"fmt"
	"strings"

	"backend/internal/model"
)

const (
	DemoDormName      = "หอพักโดมิ"
	DemoDormShortName = "โดมิ"
)

// Demo settings match frontend/lib/owner-data.ts and mock-data.ts,
// with money stored in satang. PromptPay values are sample demo data,
// not a production account.
func DemoSettings(dormID uint) model.DormSettings {
	return model.DormSettings{
		DormID:          dormID,
		WaterPerUnit:    uint(model.BahtToSatang(20)),
		ElectricPerUnit: uint(model.BahtToSatang(5)),
		CommonFee:       uint(model.BahtToSatang(200)),
		LateFeePerDay:   uint(model.BahtToSatang(50)),
		PromptPayID:     "0812345678",
		PromptPayName:   "หอพักโดมิ",
		NoticeDays:      30,
		ContractTerms: strings.Join([]string{
			"ชำระค่าเช่า ค่าน้ำ และค่าไฟภายในวันที่ 5 ของเดือนถัดไป",
			"แจ้งย้ายออกล่วงหน้า 30 วัน",
			"มัดจำคืนหลังตรวจสภาพห้อง เมื่อไม่มีความเสียหายค้างชำระ",
		}, "\n"),
	}
}

type DemoBuilding struct {
	Code      string
	Label     string
	SortOrder int
}

func DemoBuildings() []DemoBuilding {
	return []DemoBuilding{
		{Code: "A", Label: "ตึก A", SortOrder: 0},
		{Code: "B", Label: "ตึก B", SortOrder: 1},
	}
}

type DemoRoom struct {
	BuildingCode string
	Number       string
	Floor        uint8
	Rent         uint
	Status       string
}

var statusOverrides = map[string]string{
	"A-305": "occupied",
	"A-201": "overdue",
	"B-102": "overdue",
	"A-104": "maintenance",
	"B-303": "maintenance",
	"B-205": "reserved",
	"A-101": "vacant",
	"B-301": "vacant",
	"A-203": "vacant",
}

var rentByFloor = map[uint8]int{
	1: 3800,
	2: 4200,
	3: 4500,
}

// DemoRooms mirrors frontend/lib/owner-data.ts buildRooms, including
// the default vacant/maintenance/occupied pattern. "overdue" is stored as occupied.
func DemoRooms() []DemoRoom {
	var rooms []DemoRoom
	for _, building := range DemoBuildings() {
		index := 0
		for floor := uint8(1); floor <= 3; floor++ {
			for i := 0; i < 5; i++ {
				number := fmt.Sprintf("%d%02d", floor, i+1)
				status := statusOverrides[building.Code+"-"+number]
				if status == "" {
					switch {
					case index%7 == 0:
						status = model.RoomStatusVacant
					case index%11 == 0:
						status = model.RoomStatusMaintenance
					default:
						status = model.RoomStatusOccupied
					}
				}
				mapped := model.MapSeedRoomStatus(status)
				rooms = append(rooms, DemoRoom{
					BuildingCode: building.Code,
					Number:       number,
					Floor:        floor,
					Rent:         uint(model.BahtToSatang(rentByFloor[floor])),
					Status:       mapped,
				})
				index++
			}
		}
	}
	return rooms
}
