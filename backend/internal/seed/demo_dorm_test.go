package seed

import (
	"testing"

	"backend/internal/model"
)

func TestDemoRoomsMatchOwnerData(t *testing.T) {
	t.Parallel()

	rooms := DemoRooms()
	if len(rooms) != 30 {
		t.Fatalf("expected 30 rooms, got %d", len(rooms))
	}

	want := map[string]struct {
		floor  uint8
		rent   uint
		status string
	}{
		"A-101": {1, 380000, model.RoomStatusVacant},
		"A-104": {1, 380000, model.RoomStatusMaintenance},
		"A-201": {2, 420000, model.RoomStatusOccupied}, // overdue in the mock
		"A-203": {2, 420000, model.RoomStatusVacant},
		"A-305": {3, 450000, model.RoomStatusOccupied},
		"B-102": {1, 380000, model.RoomStatusOccupied}, // overdue in the mock
		"B-205": {2, 420000, model.RoomStatusReserved},
		"B-301": {3, 450000, model.RoomStatusVacant},
		"B-303": {3, 450000, model.RoomStatusMaintenance},
		"B-101": {1, 380000, model.RoomStatusVacant}, // index 0 default
	}

	byKey := map[string]DemoRoom{}
	for _, room := range rooms {
		key := room.BuildingCode + "-" + room.Number
		byKey[key] = room
		if !model.IsValidRoomStatus(room.Status) {
			t.Fatalf("%s has invalid status %q", key, room.Status)
		}
		if room.Status == "overdue" {
			t.Fatalf("%s should not store overdue", key)
		}
	}

	for key, expect := range want {
		got, ok := byKey[key]
		if !ok {
			t.Fatalf("missing room %s", key)
		}
		if got.Floor != expect.floor || got.Rent != expect.rent || got.Status != expect.status {
			t.Fatalf("%s: got floor=%d rent=%d status=%q, want floor=%d rent=%d status=%q",
				key, got.Floor, got.Rent, got.Status, expect.floor, expect.rent, expect.status)
		}
	}
}

func TestDemoSettingsUseSatang(t *testing.T) {
	t.Parallel()

	settings := DemoSettings(1)
	if settings.WaterPerUnit != 2000 || settings.ElectricPerUnit != 500 || settings.CommonFee != 20000 || settings.LateFeePerDay != 5000 {
		t.Fatalf("unexpected fee values: %+v", settings)
	}
	if settings.NoticeDays != 30 {
		t.Fatalf("notice days: %d", settings.NoticeDays)
	}
	if settings.ContractTerms == "" {
		t.Fatal("contract terms should not be empty")
	}
}
