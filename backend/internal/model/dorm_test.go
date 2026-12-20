package model

import "testing"

func TestIsValidRoomStatus(t *testing.T) {
	t.Parallel()

	for _, status := range []string{RoomStatusVacant, RoomStatusOccupied, RoomStatusMaintenance, RoomStatusReserved} {
		if !IsValidRoomStatus(status) {
			t.Fatalf("expected %q to be valid", status)
		}
	}

	for _, status := range []string{"", "overdue", "OCCUPIED", "Vacant", "closed"} {
		if IsValidRoomStatus(status) {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}

func TestMapSeedRoomStatus(t *testing.T) {
	t.Parallel()

	if got := MapSeedRoomStatus("overdue"); got != RoomStatusOccupied {
		t.Fatalf("overdue: got %q", got)
	}
	if got := MapSeedRoomStatus("vacant"); got != RoomStatusVacant {
		t.Fatalf("vacant: got %q", got)
	}
	if got := MapSeedRoomStatus("unknown"); got != "" {
		t.Fatalf("unknown: got %q", got)
	}
}

func TestBahtToSatang(t *testing.T) {
	t.Parallel()

	if got := BahtToSatang(20); got != 2000 {
		t.Fatalf("20 baht: got %d", got)
	}
	if got := BahtToSatang(4500); got != 450000 {
		t.Fatalf("4500 baht: got %d", got)
	}
	if got := BahtToSatang(0); got != 0 {
		t.Fatalf("0 baht: got %d", got)
	}
	if got := BahtToSatang(-1); got != 0 {
		t.Fatalf("negative should not go below zero, got %d", got)
	}
}

func TestNormalizeAndIsValidPromptPay(t *testing.T) {
	t.Parallel()

	if got := NormalizePromptPay("081-234-5678"); got != "0812345678" {
		t.Fatalf("phone hyphens: %q", got)
	}
	if got := NormalizePromptPay("1 2345 67890 12 3"); got != "1234567890123" {
		t.Fatalf("id spaces: %q", got)
	}
	if !IsValidPromptPay("081-234-5678") {
		t.Fatal("10-digit phone should be valid")
	}
	if !IsValidPromptPay("1234567890123") {
		t.Fatal("13-digit id should be valid")
	}
	for _, value := range []string{"", "081234567", "08123456789", "0812345678a", "abcdefghij"} {
		if IsValidPromptPay(value) {
			t.Fatalf("expected %q to be invalid", value)
		}
	}
}

func TestRoomDisplayCode(t *testing.T) {
	t.Parallel()
	if got := RoomDisplayCode("A", "305"); got != "A-305" {
		t.Fatalf("got %q", got)
	}
	if got := RoomDisplayCode("", "305"); got != "305" {
		t.Fatalf("empty building: %q", got)
	}
}
