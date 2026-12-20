package dto

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	"backend/internal/model"
)

func jsonKeys(t *testing.T, payload any) []string {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v (%s)", err, raw)
	}
	keys := make([]string, 0, len(decoded))
	for key := range decoded {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func equalKeys(t *testing.T, got, want []string, context string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s keys: got %v want %v", context, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s keys: got %v want %v", context, got, want)
		}
	}
}

func TestMeterRoomEntryWireKeys(t *testing.T) {
	room := &model.Room{ID: 1, Number: "101", Floor: 2, Rent: 450000, Status: model.RoomStatusOccupied,
		Building: &model.Building{Code: "A", Label: "ตึก A"}}
	prev := &model.MeterReading{Water: 1000, Electric: 500}
	entry := MeterRoomEntryFromParts(room, "", prev, nil)

	equalKeys(t, jsonKeys(t, entry), []string{
		"building_code", "building_label", "electric_current", "electric_prev",
		"floor", "recorded", "rent", "room_code", "room_id", "room_number",
		"room_status", "tenant_name", "water_current", "water_prev",
	}, "MeterRoomEntry")

	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded["water_current"] != nil {
		t.Fatalf("unrecorded current should be null: %s", raw)
	}
	if decoded["recorded"] != false {
		t.Fatalf("recorded should be false: %s", raw)
	}
	if decoded["room_code"] != "A-101" {
		t.Fatalf("room_code: %s", raw)
	}
}

func TestMeterReadingResponseWireKeys(t *testing.T) {
	reading := &model.MeterReading{ID: 3, RoomID: 1, Period: "2026-12", Water: 1009, Electric: 560,
		Room: &model.Room{Number: "101", Building: &model.Building{Code: "A"}}}
	equalKeys(t, jsonKeys(t, MeterReadingFromModel(reading)), []string{
		"building_code", "created_at", "electric", "id", "period", "room_code",
		"room_id", "room_number", "updated_at", "water",
	}, "MeterReadingResponse")
}

func TestBillResponseWireKeys(t *testing.T) {
	due := time.Date(2027, time.January, 5, 0, 0, 0, 0, time.UTC)
	bill := &model.Bill{
		ID: 1, DormID: 1, RoomID: 1, ContractID: 7, Period: "2026-12", DueDate: due,
		Status: model.BillStatusIssued, Rent: 450000, WaterFee: 18000, ElectricFee: 30000,
		CommonFee: 20000, LateFee: 0, WaterUnits: 9, ElectricUnits: 60, Total: 518000,
		Room:     &model.Room{Number: "101", Building: &model.Building{Code: "A"}},
		Contract: &model.Contract{Name: "สมชาย ใจดี"},
	}
	resp := BillFromModel(bill, nil, time.Date(2026, time.December, 18, 0, 0, 0, 0, time.UTC))

	equalKeys(t, jsonKeys(t, resp), []string{
		"building_code", "common_fee", "contract_id", "created_at", "dorm_id",
		"due_date", "electric_fee", "electric_units", "id", "late_fee",
		"latest_slip", "overdue", "paid_at", "period", "rent", "room_code",
		"room_id", "room_number", "status", "tenant_name", "total",
		"updated_at", "water_fee", "water_units",
	}, "BillResponse")

	raw, _ := json.Marshal(resp)
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded["due_date"] != "2027-01-05" {
		t.Fatalf("due_date: %v", decoded["due_date"])
	}
	if decoded["latest_slip"] != nil {
		t.Fatalf("latest_slip should be null: %s", raw)
	}
	if decoded["overdue"] != false {
		t.Fatalf("overdue: %v", decoded["overdue"])
	}
}

func TestBillResponseLatestSlipWireKeys(t *testing.T) {
	reason := "ยอดไม่ตรง"
	bill := &model.Bill{ID: 1, DueDate: time.Date(2020, time.January, 5, 0, 0, 0, 0, time.UTC), Status: model.BillStatusIssued}
	resp := BillFromModel(bill, &model.PaymentSlip{ID: 9, Status: model.SlipStatusRejected, RejectReason: &reason}, time.Now())
	equalKeys(t, jsonKeys(t, resp.LatestSlip), []string{"id", "reject_reason", "status", "transferred_at"}, "BillSlipSummary")
	if !resp.Overdue {
		t.Fatal("past due unpaid bill should be overdue")
	}
}

func TestSlipResponseWireKeys(t *testing.T) {
	userID := uint(9)
	bill := &model.Bill{
		ID: 1, Period: "2026-12", Status: model.BillStatusPendingSlip, Total: 518000,
		Room:     &model.Room{ID: 1, Number: "101", Building: &model.Building{Code: "A"}},
		Contract: &model.Contract{Name: "สมชาย ใจดี"},
	}
	slip := &model.PaymentSlip{ID: 4, BillID: 1, UserID: &userID, FilePath: "a.png",
		OriginalName: "receipt.png", Status: model.SlipStatusPending, Bill: bill}

	equalKeys(t, jsonKeys(t, SlipFromModel(slip)), []string{
		"amount", "bill_id", "bill_period", "bill_status", "created_at",
		"file_name", "id", "reject_reason", "room_code", "room_id",
		"room_number", "status", "tenant_name", "transferred_at", "updated_at",
	}, "SlipResponse")

	resp := SlipFromModel(slip)
	if resp.Amount != 518000 || resp.FileName != "receipt.png" || resp.RoomCode != "A-101" {
		t.Fatalf("mapping: %+v", resp)
	}
}

func TestBillingRequestWireKeys(t *testing.T) {
	equalKeys(t, jsonKeys(t, SaveMetersRequest{}), []string{"period", "readings"}, "SaveMetersRequest")
	equalKeys(t, jsonKeys(t, MeterReadingInput{}), []string{"electric", "room_id", "water"}, "MeterReadingInput")
	equalKeys(t, jsonKeys(t, IssueBillsRequest{}), []string{"due_date", "period", "room_ids"}, "IssueBillsRequest")
	equalKeys(t, jsonKeys(t, ReviewSlipRequest{}), []string{"action", "reject_reason"}, "ReviewSlipRequest")
	equalKeys(t, jsonKeys(t, IssueBillsResponse{}), []string{"bills", "period", "skipped"}, "IssueBillsResponse")
	equalKeys(t, jsonKeys(t, SkippedRoomResponse{}), []string{"reason", "room_code", "room_id"}, "SkippedRoomResponse")
	equalKeys(t, jsonKeys(t, FindBillsResponse{}), []string{"bills", "page", "page_size", "total"}, "FindBillsResponse")
	equalKeys(t, jsonKeys(t, FindSlipsResponse{}), []string{"page", "page_size", "slips", "total"}, "FindSlipsResponse")
	equalKeys(t, jsonKeys(t, SaveMetersResponse{}), []string{"readings"}, "SaveMetersResponse")
	equalKeys(t, jsonKeys(t, MeterStatusResponse{}), []string{"period", "rooms"}, "MeterStatusResponse")
}
