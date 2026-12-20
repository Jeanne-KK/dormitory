package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"

	"github.com/go-sql-driver/mysql"
)

// --- fakes ---

func meterKey(roomID uint, period string) string {
	return fmt.Sprintf("%d|%s", roomID, period)
}

func copyMeterReading(r *model.MeterReading) *model.MeterReading {
	cp := *r
	if r.Room != nil {
		room := *r.Room
		if r.Room.Building != nil {
			b := *r.Room.Building
			room.Building = &b
		}
		cp.Room = &room
	}
	return &cp
}

type meterStore struct {
	byRoomPeriod map[string]*model.MeterReading
	byID         map[uint]*model.MeterReading
	dormOfRoom   map[uint]uint
	nextID       uint
	upserts      int
}

var _ repository.MeterReadingRepository = (*meterStore)(nil)

func (r *meterStore) add(roomID uint, period string, water, electric uint) *model.MeterReading {
	if r.nextID == 0 {
		r.nextID = 1
	}
	reading := &model.MeterReading{ID: r.nextID, RoomID: roomID, Period: period, Water: water, Electric: electric}
	r.nextID++
	r.byRoomPeriod[meterKey(roomID, period)] = reading
	r.byID[reading.ID] = reading
	return reading
}

func (r *meterStore) Upsert(_ context.Context, reading *model.MeterReading) error {
	r.upserts++
	existing, ok := r.byRoomPeriod[meterKey(reading.RoomID, reading.Period)]
	if ok {
		existing.Water = reading.Water
		existing.Electric = reading.Electric
		reading.ID = existing.ID
		reading.CreatedAt = existing.CreatedAt
		return nil
	}
	if r.nextID == 0 {
		r.nextID = 1
	}
	reading.ID = r.nextID
	r.nextID++
	r.byRoomPeriod[meterKey(reading.RoomID, reading.Period)] = copyMeterReading(reading)
	r.byID[reading.ID] = copyMeterReading(reading)
	return nil
}

func (r *meterStore) FindByRoomAndPeriod(_ context.Context, roomID uint, period string) (*model.MeterReading, error) {
	reading, ok := r.byRoomPeriod[meterKey(roomID, period)]
	if !ok {
		return nil, nil
	}
	return copyMeterReading(reading), nil
}

func (r *meterStore) ListByDormAndPeriod(_ context.Context, dormID uint, period string) ([]model.MeterReading, error) {
	var out []model.MeterReading
	for key, reading := range r.byRoomPeriod {
		if reading.Period != period {
			continue
		}
		roomID, _ := strconv.ParseUint(strings.SplitN(key, "|", 2)[0], 10, 64)
		if r.dormOfRoom[uint(roomID)] != dormID {
			continue
		}
		out = append(out, *copyMeterReading(reading))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RoomID < out[j].RoomID })
	return out, nil
}

func (r *meterStore) FindLatestBeforePeriod(_ context.Context, roomID uint, period string) (*model.MeterReading, error) {
	var best *model.MeterReading
	for _, reading := range r.byRoomPeriod {
		if reading.RoomID != roomID || reading.Period >= period {
			continue
		}
		if best == nil || reading.Period > best.Period {
			best = reading
		}
	}
	if best == nil {
		return nil, nil
	}
	return copyMeterReading(best), nil
}

func copyBill(b *model.Bill) *model.Bill {
	cp := *b
	if b.PaidAt != nil {
		v := *b.PaidAt
		cp.PaidAt = &v
	}
	if b.Room != nil {
		room := *b.Room
		if b.Room.Building != nil {
			bl := *b.Room.Building
			room.Building = &bl
		}
		cp.Room = &room
	}
	if b.Contract != nil {
		c := *b.Contract
		cp.Contract = &c
	}
	return &cp
}

type billStore struct {
	byID      map[uint]*model.Bill
	nextID    uint
	createErr error
	saved     []*model.Bill
	list      []model.Bill
	filter    repository.BillListFilter
}

var _ repository.BillRepository = (*billStore)(nil)

func (r *billStore) add(bill *model.Bill) *model.Bill {
	if r.nextID == 0 {
		r.nextID = 1
	}
	bill.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Bill{}
	}
	r.byID[bill.ID] = copyBill(bill)
	return bill
}

func (r *billStore) Create(_ context.Context, bill *model.Bill) error {
	if r.createErr != nil {
		return r.createErr
	}
	if r.nextID == 0 {
		r.nextID = 1
	}
	bill.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Bill{}
	}
	r.byID[bill.ID] = copyBill(bill)
	return nil
}

func (r *billStore) FindByID(_ context.Context, id uint) (*model.Bill, error) {
	bill, ok := r.byID[id]
	if !ok {
		return nil, nil
	}
	return copyBill(bill), nil
}

func (r *billStore) List(_ context.Context, filter repository.BillListFilter) ([]model.Bill, int64, error) {
	r.filter = filter
	var out []model.Bill
	if r.list != nil {
		out = append(out, r.list...)
	} else {
		for _, bill := range r.byID {
			if filter.DormID != nil && bill.DormID != *filter.DormID {
				continue
			}
			if filter.Period != "" && bill.Period != filter.Period {
				continue
			}
			if filter.Status != "" && bill.Status != filter.Status {
				continue
			}
			if filter.RoomID != nil && bill.RoomID != *filter.RoomID {
				continue
			}
			if filter.ContractID != nil && bill.ContractID != *filter.ContractID {
				continue
			}
			out = append(out, *copyBill(bill))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Period != out[j].Period {
			return out[i].Period > out[j].Period
		}
		return out[i].ID > out[j].ID
	})
	total := int64(len(out))
	if filter.Limit > 0 {
		start := filter.Offset
		if start > len(out) {
			start = len(out)
		}
		end := start + filter.Limit
		if end > len(out) {
			end = len(out)
		}
		out = out[start:end]
	}
	if out == nil {
		out = []model.Bill{}
	}
	return out, total, nil
}

func (r *billStore) FindByRoomAndPeriod(_ context.Context, roomID uint, period string) (*model.Bill, error) {
	for _, bill := range r.byID {
		if bill.RoomID == roomID && bill.Period == period {
			return copyBill(bill), nil
		}
	}
	return nil, nil
}

func (r *billStore) FindByContractID(ctx context.Context, contractID uint, offset, limit int) ([]model.Bill, int64, error) {
	return r.List(ctx, repository.BillListFilter{ContractID: &contractID, Offset: offset, Limit: limit})
}

func (r *billStore) Save(_ context.Context, bill *model.Bill) error {
	cp := copyBill(bill)
	r.byID[bill.ID] = cp
	r.saved = append(r.saved, cp)
	return nil
}

func copySlip(s *model.PaymentSlip) *model.PaymentSlip {
	cp := *s
	if s.UserID != nil {
		v := *s.UserID
		cp.UserID = &v
	}
	if s.TransferredAt != nil {
		v := *s.TransferredAt
		cp.TransferredAt = &v
	}
	if s.RejectReason != nil {
		v := *s.RejectReason
		cp.RejectReason = &v
	}
	if s.Bill != nil {
		cp.Bill = copyBill(s.Bill)
	}
	return &cp
}

type slipStore struct {
	byID      map[uint]*model.PaymentSlip
	nextID    uint
	createErr error
	saved     []*model.PaymentSlip
	list      []model.PaymentSlip
	filter    repository.SlipListFilter
	bills     *billStore
}

var _ repository.SlipRepository = (*slipStore)(nil)

func (r *slipStore) add(slip *model.PaymentSlip) *model.PaymentSlip {
	if r.nextID == 0 {
		r.nextID = 1
	}
	slip.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.PaymentSlip{}
	}
	r.byID[slip.ID] = copySlip(slip)
	return slip
}

func (r *slipStore) attach(cp *model.PaymentSlip) {
	if cp.Bill == nil && r.bills != nil {
		if bill, ok := r.bills.byID[cp.BillID]; ok {
			cp.Bill = copyBill(bill)
		}
	}
}

func (r *slipStore) Create(_ context.Context, slip *model.PaymentSlip) error {
	if r.createErr != nil {
		return r.createErr
	}
	if r.nextID == 0 {
		r.nextID = 1
	}
	slip.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.PaymentSlip{}
	}
	r.byID[slip.ID] = copySlip(slip)
	return nil
}

func (r *slipStore) FindByID(_ context.Context, id uint) (*model.PaymentSlip, error) {
	slip, ok := r.byID[id]
	if !ok {
		return nil, nil
	}
	cp := copySlip(slip)
	r.attach(cp)
	return cp, nil
}

func (r *slipStore) FindLatestByBillID(_ context.Context, billID uint) (*model.PaymentSlip, error) {
	var best *model.PaymentSlip
	for _, slip := range r.byID {
		if slip.BillID != billID {
			continue
		}
		if best == nil || slip.ID > best.ID {
			best = slip
		}
	}
	if best == nil {
		return nil, nil
	}
	return copySlip(best), nil
}

func (r *slipStore) List(_ context.Context, filter repository.SlipListFilter) ([]model.PaymentSlip, int64, error) {
	r.filter = filter
	var out []model.PaymentSlip
	if r.list != nil {
		for i := range r.list {
			out = append(out, *copySlip(&r.list[i]))
		}
	} else {
		for _, slip := range r.byID {
			if filter.Status != "" && slip.Status != filter.Status {
				continue
			}
			if filter.DormID != nil {
				bill, ok := r.bills.byID[slip.BillID]
				if !ok || bill.DormID != *filter.DormID {
					continue
				}
			}
			cp := copySlip(slip)
			r.attach(cp)
			out = append(out, *cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	total := int64(len(out))
	if filter.Limit > 0 {
		start := filter.Offset
		if start > len(out) {
			start = len(out)
		}
		end := start + filter.Limit
		if end > len(out) {
			end = len(out)
		}
		out = out[start:end]
	}
	if out == nil {
		out = []model.PaymentSlip{}
	}
	return out, total, nil
}

func (r *slipStore) Save(_ context.Context, slip *model.PaymentSlip) error {
	cp := copySlip(slip)
	r.byID[slip.ID] = cp
	r.saved = append(r.saved, cp)
	return nil
}

// fakeMultipartFile adapts bytes.Reader to multipart.File.
type fakeMultipartFile struct {
	*bytes.Reader
}

func (f fakeMultipartFile) Close() error { return nil }

// --- fixture ---

type billingFixtureParts struct {
	users     *contractUsers
	dorms     *dormStore
	settings  *settingsStore
	buildings *buildingStore
	rooms     *roomStore
	contracts *contractStore
	meters    *meterStore
	bills     *billStore
	slips     *slipStore
	// uploadDir backs the fixture's LocalStore; tests read it directly
	// to assert on stored files.
	uploadDir string
}

func billingFixture(t *testing.T) billingFixtureParts {
	buildingA := &model.Building{ID: 1, DormID: 1, Code: "A", Label: "ตึก A", SortOrder: 1}
	buildingB := &model.Building{ID: 2, DormID: 1, Code: "B", Label: "ตึก B", SortOrder: 2}
	otherBuilding := &model.Building{ID: 3, DormID: 2, Code: "A", Label: "ตึก A หออื่น", SortOrder: 1}
	tenant := uint(9)
	f := billingFixtureParts{
		users: &contractUsers{
			byID: map[uint]*model.User{
				10: ownerUser(10),
				9:  {ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true},
			},
			byEmail: map[string]*model.User{},
		},
		dorms: &dormStore{byID: map[uint]*model.Dorm{
			1: {ID: 1, OwnerID: 10},
			2: {ID: 2, OwnerID: 10},
		}},
		settings: &settingsStore{byDorm: map[uint]*model.DormSettings{
			1: {DormID: 1, WaterPerUnit: 2000, ElectricPerUnit: 500, CommonFee: 20000},
		}},
		buildings: &buildingStore{byID: map[uint]*model.Building{
			1: buildingA, 2: buildingB, 3: otherBuilding,
		}},
		rooms: &roomStore{byID: map[uint]*model.Room{
			1: {ID: 1, BuildingID: 1, Number: "101", Floor: 1, Rent: 450000, Status: model.RoomStatusOccupied, Building: buildingA},
			2: {ID: 2, BuildingID: 1, Number: "102", Floor: 1, Rent: 450000, Status: model.RoomStatusVacant, Building: buildingA},
			3: {ID: 3, BuildingID: 2, Number: "201", Floor: 2, Rent: 380000, Status: model.RoomStatusOccupied, Building: buildingB},
			9: {ID: 9, BuildingID: 3, Number: "101", Floor: 1, Rent: 380000, Status: model.RoomStatusVacant, Building: otherBuilding},
		}},
		contracts: &contractStore{byID: map[uint]*model.Contract{
			7: {ID: 7, DormID: 1, RoomID: 1, UserID: &tenant, Name: "สมชาย ใจดี", Status: model.ContractStatusActive},
			8: {ID: 8, DormID: 1, RoomID: 3, Name: "สมศรี ใจดี", Status: model.ContractStatusActive},
		}},
		meters: &meterStore{
			byRoomPeriod: map[string]*model.MeterReading{},
			byID:         map[uint]*model.MeterReading{},
			dormOfRoom:   map[uint]uint{1: 1, 2: 1, 3: 1, 9: 2},
		},
		bills:     &billStore{byID: map[uint]*model.Bill{}},
		uploadDir: t.TempDir(),
	}
	f.slips = &slipStore{byID: map[uint]*model.PaymentSlip{}, bills: f.bills}
	return f
}

func (f billingFixtureParts) service() *BillingService {
	return NewBillingService(f.users, f.dorms, f.settings, f.buildings, f.rooms, f.contracts, f.meters, f.bills, f.slips, nopTx{}, storage.NewLocalStore(f.uploadDir), newLegacyTestAccess(f.users))
}

// roomBill returns a stored bill of room 1 with room and contract attached,
// the shape the repositories preload for response mapping.
func (f *billingFixtureParts) roomBill(id uint, period, status string, dueDate time.Time) *model.Bill {
	room := f.rooms.byID[1]
	contract := f.contracts.byID[7]
	bill := &model.Bill{
		ID: id, DormID: 1, RoomID: 1, ContractID: 7, Period: period,
		DueDate: dueDate, Status: status,
		Rent: 450000, WaterFee: 18000, ElectricFee: 30000, CommonFee: 20000, LateFee: 0,
		WaterUnits: 9, ElectricUnits: 60, Total: 518000,
		Room:     room,
		Contract: contract,
	}
	f.bills.byID[id] = copyBill(bill)
	return bill
}

var pngMagic = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

func pngSlipBytes() []byte {
	return append(append([]byte{}, pngMagic...), bytes.Repeat([]byte{0x00}, 64)...)
}

// --- helpers ---

func TestValidatePeriod(t *testing.T) {
	t.Parallel()

	valid := []string{"2026-01", "2026-12", "0000-06", "9999-01", " 2026-11 "}
	for _, p := range valid {
		if _, err := validatePeriod(p); err != nil {
			t.Fatalf("%q: got %v", p, err)
		}
	}
	invalid := []string{"", "2026-1", "2026-00", "2026-13", "202-12", "2026/12", "2026-1a", "202612", "2026-123"}
	for _, p := range invalid {
		if _, err := validatePeriod(p); !errors.Is(err, ErrInvalidPeriod) {
			t.Fatalf("%q: got %v want ErrInvalidPeriod", p, err)
		}
	}
}

func TestDefaultDueDate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		period string
		want   string
	}{
		{"2026-12", "2027-01-05"},
		{"2026-01", "2026-02-05"},
		{"2026-11", "2026-12-05"},
	}
	for _, tc := range cases {
		got := defaultDueDate(tc.period)
		if got.Format("2006-01-02") != tc.want {
			t.Fatalf("%s: got %s want %s", tc.period, got.Format("2006-01-02"), tc.want)
		}
		if got.Day() != 5 || got.Hour() != 0 || got.Minute() != 0 {
			t.Fatalf("%s: got %v", tc.period, got)
		}
	}
}

// TestBillFormulaLocksFrontendMath pins the fee computation to the exact
// semantics of frontend/lib/owner-billing.ts.
func TestBillFormulaLocksFrontendMath(t *testing.T) {
	t.Parallel()

	if got := meterUnits(1000, 1009); got != 9 {
		t.Fatalf("water units: got %d", got)
	}
	if got := meterUnits(1009, 1000); got != 0 {
		t.Fatalf("reversed meters must yield 0 units, got %d", got)
	}
	if got := meterUnits(500, 500); got != 0 {
		t.Fatalf("equal meters: got %d", got)
	}
	if got := utilityCharge(9, 2000); got != 18000 {
		t.Fatalf("water fee: got %d", got)
	}
	if got := utilityCharge(60, 500); got != 30000 {
		t.Fatalf("electric fee: got %d", got)
	}
	if got := utilityCharge(0, 2000); got != 0 {
		t.Fatalf("zero units: got %d", got)
	}
	if got := utilityCharge(9, 0); got != 0 {
		t.Fatalf("zero rate: got %d", got)
	}
}

func TestDetectSlipImageExt(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data []byte
		ext  string
		ok   bool
	}{
		{"jpeg", append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, 0x00), "jpg", true},
		{"png", pngMagic, "png", true},
		{"webp", append(append([]byte("RIFF"), 0x00, 0x00, 0x00, 0x00), []byte("WEBPVP8 ")...), "webp", true},
		{"gif", []byte("GIF89a"), "", false},
		{"empty", nil, "", false},
		{"truncated riff", []byte("RIFF\x00\x00\x00"), "", false},
	}
	for _, tc := range cases {
		ext, ok := detectSlipImageExt(tc.data)
		if ok != tc.ok || ext != tc.ext {
			t.Fatalf("%s: got (%q, %v) want (%q, %v)", tc.name, ext, ok, tc.ext, tc.ok)
		}
	}
}

func TestSanitizeSlipName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want string
	}{
		{"receipt.png", "receipt.png"},
		{"../../etc/passwd", "passwd"},
		{`C:\temp\slip.png`, "slip.png"},
		{strings.Repeat("a", 300), strings.Repeat("a", 255)},
	}
	for _, tc := range cases {
		if got := sanitizeSlipName(tc.in); got != tc.want {
			t.Fatalf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

// --- meter status ---

func TestMeterStatus(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.contracts.list = []model.Contract{
		{ID: 7, DormID: 1, RoomID: 1, Name: "สมชาย ใจดี", Status: model.ContractStatusActive},
		{ID: 8, DormID: 1, RoomID: 3, Name: "สมศรี ใจดี", Status: model.ContractStatusActive},
	}
	f.meters.add(1, "2026-11", 1000, 500)
	f.meters.add(1, "2026-12", 1009, 560)
	f.meters.add(3, "2026-11", 200, 100)
	svc := f.service()

	resp, err := svc.MeterStatus(context.Background(), 10, 1, "2026-12")
	if err != nil {
		t.Fatalf("meter status: %v", err)
	}
	if resp.Period != "2026-12" {
		t.Fatalf("period: %q", resp.Period)
	}
	if len(resp.Rooms) != 3 {
		t.Fatalf("rooms: %d (%+v)", len(resp.Rooms), resp.Rooms)
	}
	// Building A (sort_order 1) comes before B (sort_order 2); rooms inside
	// a building are ordered by number. Room 9 belongs to another dorm.
	room1, room2, room3 := resp.Rooms[0], resp.Rooms[1], resp.Rooms[2]
	if room1.RoomID != 1 || room2.RoomID != 2 || room3.RoomID != 3 {
		t.Fatalf("order: %d %d %d", room1.RoomID, room2.RoomID, room3.RoomID)
	}

	if room1.RoomCode != "A-101" || room1.RoomNumber != "101" || room1.BuildingCode != "A" || room1.BuildingLabel != "ตึก A" {
		t.Fatalf("room 1 codes: %+v", room1)
	}
	if room1.TenantName != "สมชาย ใจดี" || room1.RoomStatus != model.RoomStatusOccupied || room1.Rent != 450000 || room1.Floor != 1 {
		t.Fatalf("room 1 fields: %+v", room1)
	}
	if room1.WaterPrev != 1000 || room1.ElectricPrev != 500 {
		t.Fatalf("room 1 prev: %+v", room1)
	}
	if room1.WaterCurrent == nil || *room1.WaterCurrent != 1009 || room1.ElectricCurrent == nil || *room1.ElectricCurrent != 560 {
		t.Fatalf("room 1 current: %+v", room1)
	}
	if !room1.Recorded {
		t.Fatal("room 1 should be recorded")
	}

	if room2.TenantName != "" || room2.WaterPrev != 0 || room2.ElectricPrev != 0 {
		t.Fatalf("room 2 defaults: %+v", room2)
	}
	if room2.WaterCurrent != nil || room2.ElectricCurrent != nil || room2.Recorded {
		t.Fatalf("room 2 current should be nil: %+v", room2)
	}

	if room3.RoomCode != "B-201" || room3.TenantName != "สมศรี ใจดี" {
		t.Fatalf("room 3: %+v", room3)
	}
	if room3.WaterPrev != 200 || room3.ElectricPrev != 100 || room3.WaterCurrent != nil || room3.Recorded {
		t.Fatalf("room 3 meters: %+v", room3)
	}
}

func TestMeterStatusValidation(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	svc := f.service()

	if _, err := svc.MeterStatus(context.Background(), 10, 1, "2026-13"); !errors.Is(err, ErrInvalidPeriod) {
		t.Fatalf("period: %v", err)
	}
	if _, err := svc.MeterStatus(context.Background(), 10, 1, ""); !errors.Is(err, ErrInvalidPeriod) {
		t.Fatalf("empty period: %v", err)
	}
	if _, err := svc.MeterStatus(context.Background(), 9, 1, "2026-12"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

// --- meter save ---

func TestSaveMeters(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-11", 1000, 500)
	svc := f.service()

	resp, err := svc.SaveMeters(context.Background(), 10, 1, SaveMetersInput{
		Period: "2026-12",
		Readings: []MeterReadingInput{
			{RoomID: 1, Water: 1009, Electric: 560},
		},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if len(resp.Readings) != 1 {
		t.Fatalf("readings: %+v", resp.Readings)
	}
	reading := resp.Readings[0]
	if reading.RoomID != 1 || reading.RoomCode != "A-101" || reading.BuildingCode != "A" || reading.Period != "2026-12" {
		t.Fatalf("reading: %+v", reading)
	}
	if reading.Water != 1009 || reading.Electric != 560 || reading.ID == 0 {
		t.Fatalf("reading values: %+v", reading)
	}

	// Saving the same period again updates the row instead of duplicating it.
	resp, err = svc.SaveMeters(context.Background(), 10, 1, SaveMetersInput{
		Period:   "2026-12",
		Readings: []MeterReadingInput{{RoomID: 1, Water: 1015, Electric: 600}},
	})
	if err != nil {
		t.Fatalf("resave: %v", err)
	}
	if resp.Readings[0].Water != 1015 || resp.Readings[0].ID != reading.ID {
		t.Fatalf("upsert should keep the row id: %+v vs %+v", resp.Readings[0], reading)
	}
	if f.meters.upserts != 2 {
		t.Fatalf("upserts: %d", f.meters.upserts)
	}
	if len(f.meters.byRoomPeriod) != 2 {
		t.Fatalf("stored rows: %d", len(f.meters.byRoomPeriod))
	}
}

func TestSaveMetersReversed(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-11", 1000, 500)
	svc := f.service()

	for _, in := range []SaveMetersInput{
		{Period: "2026-12", Readings: []MeterReadingInput{{RoomID: 1, Water: 999, Electric: 560}}},
		{Period: "2026-12", Readings: []MeterReadingInput{{RoomID: 1, Water: 1009, Electric: 499}}},
	} {
		_, err := svc.SaveMeters(context.Background(), 10, 1, in)
		if !errors.Is(err, ErrMeterReversed) {
			t.Fatalf("got %v want ErrMeterReversed", err)
		}
	}
	if f.meters.upserts != 0 {
		t.Fatalf("nothing should be stored, upserts: %d", f.meters.upserts)
	}
}

func TestSaveMetersValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		mut  func(f *billingFixtureParts, in *SaveMetersInput)
		want error
	}{
		{"bad period", func(f *billingFixtureParts, in *SaveMetersInput) { in.Period = "2026-13" }, ErrInvalidPeriod},
		{"blank period", func(f *billingFixtureParts, in *SaveMetersInput) { in.Period = "  " }, ErrInvalidPeriod},
		{"empty readings", func(f *billingFixtureParts, in *SaveMetersInput) { in.Readings = nil }, ErrEmptyReadings},
		{"too many readings", func(f *billingFixtureParts, in *SaveMetersInput) {
			in.Readings = make([]MeterReadingInput, MaxMeterReadings+1)
		}, ErrTooManyReadings},
		{"unknown room", func(f *billingFixtureParts, in *SaveMetersInput) { in.Readings[0].RoomID = 999 }, ErrRoomNotInDorm},
		{"foreign dorm room", func(f *billingFixtureParts, in *SaveMetersInput) { in.Readings[0].RoomID = 9 }, ErrRoomNotInDorm},
	}
	for _, tc := range cases {
		f := billingFixture(t)
		svc := f.service()
		in := SaveMetersInput{
			Period:   "2026-12",
			Readings: []MeterReadingInput{{RoomID: 1, Water: 1009, Electric: 560}},
		}
		tc.mut(&f, &in)
		_, err := svc.SaveMeters(context.Background(), 10, 1, in)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, err, tc.want)
		}
		if f.meters.upserts != 0 {
			t.Fatalf("%s: nothing should be stored", tc.name)
		}
	}

	f := billingFixture(t)
	svc := f.service()
	if _, err := svc.SaveMeters(context.Background(), 9, 1, SaveMetersInput{
		Period:   "2026-12",
		Readings: []MeterReadingInput{{RoomID: 1, Water: 1, Electric: 1}},
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

// --- issue bills ---

func TestIssueBillsHappyPath(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-11", 1000, 500)
	f.meters.add(1, "2026-12", 1009, 560)
	svc := f.service()

	resp, err := svc.IssueBills(context.Background(), 10, 1, IssueBillsInput{
		Period:  "2026-12",
		RoomIDs: []uint{1},
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if resp.Period != "2026-12" || len(resp.Skipped) != 0 {
		t.Fatalf("resp: %+v", resp)
	}
	if len(resp.Bills) != 1 {
		t.Fatalf("bills: %+v", resp.Bills)
	}
	bill := resp.Bills[0]
	if bill.RoomCode != "A-101" || bill.RoomNumber != "101" || bill.BuildingCode != "A" {
		t.Fatalf("codes: %+v", bill)
	}
	if bill.ContractID != 7 || bill.TenantName != "สมชาย ใจดี" || bill.DormID != 1 {
		t.Fatalf("identity: %+v", bill)
	}
	if bill.Status != model.BillStatusIssued {
		t.Fatalf("status: %q", bill.Status)
	}
	if bill.Rent != 450000 {
		t.Fatalf("rent: %d", bill.Rent)
	}
	if bill.WaterUnits != 9 || bill.WaterFee != 18000 {
		t.Fatalf("water: units %d fee %d", bill.WaterUnits, bill.WaterFee)
	}
	if bill.ElectricUnits != 60 || bill.ElectricFee != 30000 {
		t.Fatalf("electric: units %d fee %d", bill.ElectricUnits, bill.ElectricFee)
	}
	if bill.CommonFee != 20000 || bill.LateFee != 0 {
		t.Fatalf("common/late: %d/%d", bill.CommonFee, bill.LateFee)
	}
	if bill.Total != 518000 {
		t.Fatalf("total: %d", bill.Total)
	}
	if bill.DueDate != "2027-01-05" {
		t.Fatalf("due date: %q", bill.DueDate)
	}
	if bill.LatestSlip != nil {
		t.Fatalf("latest slip: %+v", bill.LatestSlip)
	}
	wantOverdue := time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local).Before(today())
	if bill.Overdue != wantOverdue {
		t.Fatalf("overdue: %v want %v", bill.Overdue, wantOverdue)
	}

	stored := f.bills.byID[bill.ID]
	if stored == nil || stored.Total != 518000 || stored.Status != model.BillStatusIssued || stored.WaterUnits != 9 {
		t.Fatalf("stored: %+v", stored)
	}
}

func TestIssueBillsSkips(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-12", 1009, 560)
	f.roomBill(50, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	svc := f.service()

	resp, err := svc.IssueBills(context.Background(), 10, 1, IssueBillsInput{
		Period:  "2026-12",
		RoomIDs: []uint{1, 2, 3},
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if len(resp.Bills) != 0 {
		t.Fatalf("bills: %+v", resp.Bills)
	}
	want := map[uint]string{
		1: SkipReasonBillExists,       // active contract + meter, bill already stored
		2: SkipReasonNoActiveContract, // no contract
		3: SkipReasonMeterNotRecorded, // contract but no meter for the period
	}
	if len(resp.Skipped) != len(want) {
		t.Fatalf("skipped: %+v", resp.Skipped)
	}
	for _, skip := range resp.Skipped {
		if skip.Reason != want[skip.RoomID] {
			t.Fatalf("room %d: reason %q", skip.RoomID, skip.Reason)
		}
	}
	if resp.Skipped[0].RoomCode == "" {
		t.Fatalf("skipped rows should carry room codes: %+v", resp.Skipped)
	}
	if len(f.bills.byID) != 1 {
		t.Fatalf("stored bills: %d", len(f.bills.byID))
	}
}

func TestIssueBillsDuplicateKeyTolerated(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-12", 1009, 560)
	// The pre-check finds nothing, but the insert loses a race.
	f.bills.createErr = &mysql.MySQLError{Number: mysqlERDupEntry, Message: "duplicate"}
	svc := f.service()

	resp, err := svc.IssueBills(context.Background(), 10, 1, IssueBillsInput{
		Period:  "2026-12",
		RoomIDs: []uint{1},
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if len(resp.Bills) != 0 || len(resp.Skipped) != 1 {
		t.Fatalf("resp: %+v", resp)
	}
	if resp.Skipped[0].Reason != SkipReasonBillExists || resp.Skipped[0].RoomID != 1 {
		t.Fatalf("skip: %+v", resp.Skipped[0])
	}
}

func TestIssueBillsDedupesRoomIDs(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-12", 1009, 560)
	svc := f.service()

	resp, err := svc.IssueBills(context.Background(), 10, 1, IssueBillsInput{
		Period:  "2026-12",
		RoomIDs: []uint{1, 1, 1},
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if len(resp.Bills) != 1 || len(resp.Skipped) != 0 {
		t.Fatalf("resp: %+v", resp)
	}
}

func TestIssueBillsExplicitDueDate(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.meters.add(1, "2026-12", 1009, 560)
	svc := f.service()

	due := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.Local)
	resp, err := svc.IssueBills(context.Background(), 10, 1, IssueBillsInput{
		Period:  "2026-12",
		RoomIDs: []uint{1},
		DueDate: &due,
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if resp.Bills[0].DueDate != "2026-12-25" {
		t.Fatalf("due date: %q", resp.Bills[0].DueDate)
	}
	if f.bills.byID[resp.Bills[0].ID].DueDate != due {
		t.Fatalf("stored due date: %v", f.bills.byID[resp.Bills[0].ID].DueDate)
	}
}

func TestIssueBillsValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		mut  func(f *billingFixtureParts, in *IssueBillsInput)
		want error
	}{
		{"bad period", func(f *billingFixtureParts, in *IssueBillsInput) { in.Period = "2026-1" }, ErrInvalidPeriod},
		{"empty room ids", func(f *billingFixtureParts, in *IssueBillsInput) { in.RoomIDs = nil }, ErrEmptyRoomIDs},
		{"too many room ids", func(f *billingFixtureParts, in *IssueBillsInput) {
			in.RoomIDs = make([]uint, MaxIssueRoomIDs+1)
		}, ErrTooManyRoomIDs},
		{"foreign room", func(f *billingFixtureParts, in *IssueBillsInput) { in.RoomIDs = []uint{9} }, ErrRoomNotInDorm},
		{"unknown room", func(f *billingFixtureParts, in *IssueBillsInput) { in.RoomIDs = []uint{999} }, ErrRoomNotInDorm},
		{"missing settings", func(f *billingFixtureParts, in *IssueBillsInput) {
			f.settings.byDorm = map[uint]*model.DormSettings{}
		}, ErrSettingsNotFound},
	}
	for _, tc := range cases {
		f := billingFixture(t)
		f.meters.add(1, "2026-12", 1009, 560)
		svc := f.service()
		in := IssueBillsInput{Period: "2026-12", RoomIDs: []uint{1}}
		tc.mut(&f, &in)
		_, err := svc.IssueBills(context.Background(), 10, 1, in)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, err, tc.want)
		}
		if len(f.bills.byID) != 0 {
			t.Fatalf("%s: nothing should be stored", tc.name)
		}
	}

	f := billingFixture(t)
	svc := f.service()
	if _, err := svc.IssueBills(context.Background(), 9, 1, IssueBillsInput{Period: "2026-12", RoomIDs: []uint{1}}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

// --- list bills ---

func TestListBills(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-11", model.BillStatusIssued, time.Date(2026, time.December, 5, 0, 0, 0, 0, time.Local))
	paid := f.roomBill(2, "2026-12", model.BillStatusPaid, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	paidAt := time.Date(2026, time.December, 10, 9, 0, 0, 0, time.Local)
	paid.PaidAt = &paidAt
	f.bills.byID[2] = copyBill(paid)
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other.DormID = 2
	f.bills.byID[3] = copyBill(other)
	f.slips.add(&model.PaymentSlip{BillID: 2, Status: model.SlipStatusApproved})
	svc := f.service()

	resp, err := svc.ListBills(context.Background(), 10, 1, "", "", 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if resp.Total != 2 || len(resp.Bills) != 2 || resp.Page != 1 || resp.PageSize != 20 {
		t.Fatalf("resp: %+v", resp)
	}
	// Newest period first; the other dorm's bill is out of scope.
	if resp.Bills[0].ID != 2 || resp.Bills[1].ID != 1 {
		t.Fatalf("order: %+v", resp.Bills)
	}
	first := resp.Bills[0]
	if first.Status != model.BillStatusPaid || first.PaidAt == nil || !first.PaidAt.Equal(paidAt) {
		t.Fatalf("paid bill: %+v", first)
	}
	if first.LatestSlip == nil || first.LatestSlip.Status != model.SlipStatusApproved {
		t.Fatalf("latest slip: %+v", first.LatestSlip)
	}

	resp, err = svc.ListBills(context.Background(), 10, 1, "2026-12", model.BillStatusPaid, 1, 20)
	if err != nil {
		t.Fatalf("filtered list: %v", err)
	}
	if resp.Total != 1 || resp.Bills[0].ID != 2 {
		t.Fatalf("filtered: %+v", resp)
	}
	if f.bills.filter.Period != "2026-12" || f.bills.filter.Status != model.BillStatusPaid {
		t.Fatalf("filter: %+v", f.bills.filter)
	}

	if _, err := svc.ListBills(context.Background(), 10, 1, "", "paused", 1, 20); !errors.Is(err, ErrInvalidBillStatus) {
		t.Fatalf("invalid status: %v", err)
	}
	if _, err := svc.ListBills(context.Background(), 10, 1, "2026-1", "", 1, 20); !errors.Is(err, ErrInvalidPeriod) {
		t.Fatalf("invalid period: %v", err)
	}
	if _, err := svc.ListBills(context.Background(), 9, 1, "", "", 1, 20); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

func TestBillOverdueFlag(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-10", model.BillStatusIssued, time.Date(2020, time.January, 5, 0, 0, 0, 0, time.Local))
	f.roomBill(2, "2026-11", model.BillStatusIssued, time.Date(2999, time.January, 5, 0, 0, 0, 0, time.Local))
	paidPast := f.roomBill(3, "2026-12", model.BillStatusPaid, time.Date(2020, time.January, 5, 0, 0, 0, 0, time.Local))
	paidAt := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	paidPast.PaidAt = &paidAt
	f.bills.byID[3] = copyBill(paidPast)
	svc := f.service()

	resp, err := svc.ListBills(context.Background(), 10, 1, "", "", 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	byID := map[uint]bool{}
	for _, bill := range resp.Bills {
		byID[bill.ID] = bill.Overdue
	}
	if !byID[1] {
		t.Fatal("past due unpaid bill should be overdue")
	}
	if byID[2] {
		t.Fatal("future due bill should not be overdue")
	}
	if byID[3] {
		t.Fatal("paid bill should not be overdue")
	}
}

// --- tenant bills ---

func TestMyBills(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-11", model.BillStatusIssued, time.Date(2026, time.December, 5, 0, 0, 0, 0, time.Local))
	f.roomBill(2, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	// Same dorm, different contract: not the caller's bill.
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other.RoomID = 3
	other.ContractID = 8
	f.bills.byID[3] = copyBill(other)
	f.slips.add(&model.PaymentSlip{BillID: 2, Status: model.SlipStatusPending})
	svc := f.service()

	resp, err := svc.MyBills(context.Background(), 9, 1, 20)
	if err != nil {
		t.Fatalf("my bills: %v", err)
	}
	if resp.Total != 2 || len(resp.Bills) != 2 {
		t.Fatalf("resp: %+v", resp)
	}
	if resp.Bills[0].ID != 2 || resp.Bills[1].ID != 1 {
		t.Fatalf("newest period first: %+v", resp.Bills)
	}
	if resp.Bills[0].TenantName != "สมชาย ใจดี" || resp.Bills[0].RoomCode != "A-101" {
		t.Fatalf("mapping: %+v", resp.Bills[0])
	}
	if resp.Bills[0].Total != 518000 {
		t.Fatalf("total: %d", resp.Bills[0].Total)
	}
	if resp.Bills[0].LatestSlip == nil || resp.Bills[0].LatestSlip.Status != model.SlipStatusPending {
		t.Fatalf("latest slip: %+v", resp.Bills[0].LatestSlip)
	}

	// The owner has no active contract, so there is nothing to bill.
	if _, err := svc.MyBills(context.Background(), 10, 1, 20); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("owner: %v", err)
	}
}

func TestMyBill(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other.RoomID = 3
	other.ContractID = 8
	f.bills.byID[3] = copyBill(other)
	f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
	svc := f.service()

	resp, err := svc.MyBill(context.Background(), 9, 1)
	if err != nil {
		t.Fatalf("my bill: %v", err)
	}
	if resp.ID != 1 || resp.Status != model.BillStatusPendingSlip || resp.LatestSlip == nil {
		t.Fatalf("resp: %+v", resp)
	}

	// Another contract's bill is indistinguishable from a missing one.
	if _, err := svc.MyBill(context.Background(), 9, 3); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("foreign bill: %v", err)
	}
	if _, err := svc.MyBill(context.Background(), 9, 404); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("missing bill: %v", err)
	}
}

// --- slips ---

func TestListSlips(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	other.DormID = 2
	f.bills.byID[3] = copyBill(other)
	f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending, OriginalName: "a.png"})
	f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusRejected, OriginalName: "b.png"})
	f.slips.add(&model.PaymentSlip{BillID: 3, Status: model.SlipStatusPending, OriginalName: "c.png"})
	svc := f.service()

	resp, err := svc.ListSlips(context.Background(), 10, 1, "", 1, 20)
	if err != nil {
		t.Fatalf("list slips: %v", err)
	}
	if resp.Total != 2 || len(resp.Slips) != 2 {
		t.Fatalf("resp: %+v", resp)
	}
	// Newest submission first, only this dorm's slips.
	if resp.Slips[0].FileName != "b.png" || resp.Slips[1].FileName != "a.png" {
		t.Fatalf("order: %+v", resp.Slips)
	}
	first := resp.Slips[0]
	if first.BillID != 1 || first.RoomCode != "A-101" || first.TenantName != "สมชาย ใจดี" {
		t.Fatalf("mapping: %+v", first)
	}
	if first.BillPeriod != "2026-12" || first.BillStatus != model.BillStatusPendingSlip || first.Amount != 518000 {
		t.Fatalf("bill fields: %+v", first)
	}

	if _, err := svc.ListSlips(context.Background(), 10, 1, model.SlipStatusPending, 1, 20); err != nil {
		t.Fatalf("status filter: %v", err)
	}
	if f.slips.filter.Status != model.SlipStatusPending || f.slips.filter.DormID == nil || *f.slips.filter.DormID != 1 {
		t.Fatalf("filter: %+v", f.slips.filter)
	}
	if _, err := svc.ListSlips(context.Background(), 10, 1, "cancelled", 1, 20); !errors.Is(err, ErrInvalidSlipStatus) {
		t.Fatalf("invalid status: %v", err)
	}
	if _, err := svc.ListSlips(context.Background(), 9, 1, "", 1, 20); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

func TestReviewSlipApprove(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	slip := f.slips.add(&model.PaymentSlip{BillID: 1, UserID: ptrToUint(9), Status: model.SlipStatusPending})
	svc := f.service()

	resp, err := svc.ReviewSlip(context.Background(), 10, 1, slip.ID, ReviewSlipInput{Action: "approve"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if resp.Status != model.SlipStatusApproved || resp.BillStatus != model.BillStatusPaid {
		t.Fatalf("resp: %+v", resp)
	}
	storedSlip := f.slips.byID[slip.ID]
	if storedSlip.Status != model.SlipStatusApproved {
		t.Fatalf("slip: %+v", storedSlip)
	}
	storedBill := f.bills.byID[1]
	if storedBill.Status != model.BillStatusPaid || storedBill.PaidAt == nil {
		t.Fatalf("bill: %+v", storedBill)
	}
	if len(f.slips.saved) != 1 || len(f.bills.saved) != 1 {
		t.Fatalf("saves: slips %d bills %d", len(f.slips.saved), len(f.bills.saved))
	}
}

func TestReviewSlipReject(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, time.January, 5, 0, 0, 0, 0, time.Local))
	slip := f.slips.add(&model.PaymentSlip{BillID: 1, UserID: ptrToUint(9), Status: model.SlipStatusPending})
	svc := f.service()

	resp, err := svc.ReviewSlip(context.Background(), 10, 1, slip.ID, ReviewSlipInput{Action: "reject", RejectReason: " ยอดไม่ตรง "})
	if err != nil {
		t.Fatalf("reject: %v", err)
	}
	if resp.Status != model.SlipStatusRejected || resp.BillStatus != model.BillStatusIssued {
		t.Fatalf("resp: %+v", resp)
	}
	if resp.RejectReason == nil || *resp.RejectReason != "ยอดไม่ตรง" {
		t.Fatalf("reason: %+v", resp.RejectReason)
	}
	storedSlip := f.slips.byID[slip.ID]
	if storedSlip.RejectReason == nil || *storedSlip.RejectReason != "ยอดไม่ตรง" {
		t.Fatalf("stored slip: %+v", storedSlip)
	}
	storedBill := f.bills.byID[1]
	if storedBill.Status != model.BillStatusIssued || storedBill.PaidAt != nil {
		t.Fatalf("bill: %+v", storedBill)
	}

	// A rejected slip does not block resubmission: SubmitSlip only needs the
	// bill back in issued state, which the reject restored.
	file := fakeMultipartFile{Reader: bytes.NewReader(pngSlipBytes())}
	header := &multipart.FileHeader{Filename: "again.png", Size: int64(len(pngSlipBytes()))}
	if _, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, nil); err != nil {
		t.Fatalf("resubmit after reject: %v", err)
	}
}

func TestReviewSlipValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		slip  func(f *billingFixtureParts) *model.PaymentSlip
		bill  func(f *billingFixtureParts)
		input ReviewSlipInput
		want  error
	}{
		{
			name: "missing reason",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "reject"},
			want:  ErrInvalidRejectReason,
		},
		{
			name: "blank reason",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "reject", RejectReason: "   "},
			want:  ErrInvalidRejectReason,
		},
		{
			name: "long reason",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "reject", RejectReason: strings.Repeat("a", MaxRejectReasonLen+1)},
			want:  ErrInvalidRejectReason,
		},
		{
			name: "invalid action",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "delete"},
			want:  ErrInvalidSlipAction,
		},
		{
			name: "slip not pending",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusApproved})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusPaid, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "approve"},
			want:  ErrSlipStatusConflict,
		},
		{
			name: "bill not waiting for review",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
			},
			input: ReviewSlipInput{Action: "approve"},
			want:  ErrBillStatusConflict,
		},
		{
			name: "slip of another dorm",
			slip: func(f *billingFixtureParts) *model.PaymentSlip {
				return f.slips.add(&model.PaymentSlip{BillID: 3, Status: model.SlipStatusPending})
			},
			bill: func(f *billingFixtureParts) {
				other := f.roomBill(3, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
				other.DormID = 2
				f.bills.byID[3] = copyBill(other)
			},
			input: ReviewSlipInput{Action: "approve"},
			want:  ErrSlipNotFound,
		},
	}
	for _, tc := range cases {
		f := billingFixture(t)
		tc.bill(&f)
		slip := tc.slip(&f)
		svc := f.service()
		_, err := svc.ReviewSlip(context.Background(), 10, 1, slip.ID, tc.input)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, err, tc.want)
		}
	}

	f := billingFixture(t)
	svc := f.service()
	if _, err := svc.ReviewSlip(context.Background(), 10, 1, 404, ReviewSlipInput{Action: "approve"}); !errors.Is(err, ErrSlipNotFound) {
		t.Fatalf("missing slip: %v", err)
	}
	if _, err := svc.ReviewSlip(context.Background(), 9, 1, 1, ReviewSlipInput{Action: "approve"}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

func TestSlipFile(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	other := f.roomBill(3, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	other.DormID = 2
	f.bills.byID[3] = copyBill(other)
	mine := f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending, FilePath: "abc.png"})
	foreign := f.slips.add(&model.PaymentSlip{BillID: 3, Status: model.SlipStatusPending, FilePath: "xyz.png"})
	svc := f.service()

	slip, err := svc.SlipFile(context.Background(), 10, 1, mine.ID)
	if err != nil {
		t.Fatalf("slip file: %v", err)
	}
	if slip.FilePath != "abc.png" {
		t.Fatalf("file path: %q", slip.FilePath)
	}
	if _, err := svc.SlipFile(context.Background(), 10, 1, foreign.ID); !errors.Is(err, ErrSlipNotFound) {
		t.Fatalf("foreign slip: %v", err)
	}
	if _, err := svc.SlipFile(context.Background(), 10, 1, 404); !errors.Is(err, ErrSlipNotFound) {
		t.Fatalf("missing slip: %v", err)
	}
	if _, err := svc.SlipFile(context.Background(), 9, 1, mine.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("access: %v", err)
	}
}

// --- submit slip ---

func TestSubmitSlipHappyPath(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	svc := f.service()

	data := pngSlipBytes()
	file := fakeMultipartFile{Reader: bytes.NewReader(data)}
	header := &multipart.FileHeader{Filename: "../../receipt ชำระค่าเช่า.png", Size: int64(len(data))}
	transferredAt := time.Date(2026, time.December, 17, 21, 30, 0, 0, time.Local)

	resp, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, &transferredAt)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if resp.Status != model.SlipStatusPending || resp.BillStatus != model.BillStatusPendingSlip {
		t.Fatalf("resp: %+v", resp)
	}
	if resp.FileName != "receipt ชำระค่าเช่า.png" {
		t.Fatalf("file name: %q", resp.FileName)
	}
	if resp.Amount != 518000 || resp.RoomCode != "A-101" || resp.TenantName != "สมชาย ใจดี" || resp.BillPeriod != "2026-12" {
		t.Fatalf("mapping: %+v", resp)
	}
	if resp.TransferredAt == nil || !resp.TransferredAt.Equal(transferredAt) {
		t.Fatalf("transferred at: %+v", resp.TransferredAt)
	}

	if f.bills.byID[1].Status != model.BillStatusPendingSlip {
		t.Fatalf("bill status: %q", f.bills.byID[1].Status)
	}
	if len(f.slips.byID) != 1 {
		t.Fatalf("slips: %d", len(f.slips.byID))
	}
	stored := f.slips.byID[1]
	if stored.UserID == nil || *stored.UserID != 9 {
		t.Fatalf("user id: %v", stored.UserID)
	}
	if stored.TransferredAt == nil || !stored.TransferredAt.Equal(transferredAt) {
		t.Fatalf("stored transferred at: %+v", stored.TransferredAt)
	}
	if ext := filepath.Ext(stored.FilePath); ext != ".png" {
		t.Fatalf("stored name: %q", stored.FilePath)
	}
	if len(strings.TrimSuffix(stored.FilePath, ".png")) != 32 {
		t.Fatalf("stored name should be 32 hex chars: %q", stored.FilePath)
	}

	full := filepath.Join(f.uploadDir, stored.FilePath)
	onDisk, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !bytes.Equal(onDisk, data) {
		t.Fatal("stored content should match the upload")
	}
}

func TestSubmitSlipValidation(t *testing.T) {
	t.Parallel()

	png := pngSlipBytes()
	cases := []struct {
		name string
		file func() (multipart.File, *multipart.FileHeader)
		want error
	}{
		{"bad magic bytes", func() (multipart.File, *multipart.FileHeader) {
			data := []byte("GIF89a not a slip")
			return fakeMultipartFile{Reader: bytes.NewReader(data)}, &multipart.FileHeader{Filename: "g.gif", Size: int64(len(data))}
		}, ErrInvalidFile},
		{"empty file", func() (multipart.File, *multipart.FileHeader) {
			return fakeMultipartFile{Reader: bytes.NewReader(nil)}, &multipart.FileHeader{Filename: "empty.png", Size: 0}
		}, ErrInvalidFile},
		{"oversize header", func() (multipart.File, *multipart.FileHeader) {
			return fakeMultipartFile{Reader: bytes.NewReader(png)}, &multipart.FileHeader{Filename: "big.png", Size: MaxSlipFileSize + 1}
		}, ErrInvalidFile},
		{"oversize content", func() (multipart.File, *multipart.FileHeader) {
			data := append(append([]byte{}, pngMagic...), bytes.Repeat([]byte{0x00}, MaxSlipFileSize)...)
			return fakeMultipartFile{Reader: bytes.NewReader(data)}, &multipart.FileHeader{Filename: "big.png", Size: 8}
		}, ErrInvalidFile},
		{"nil file", func() (multipart.File, *multipart.FileHeader) {
			return nil, &multipart.FileHeader{Filename: "x.png", Size: 8}
		}, ErrInvalidFile},
	}
	for _, tc := range cases {
		f := billingFixture(t)
		f.uploadDir = t.TempDir()
		f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
		svc := f.service()
		file, header := tc.file()
		_, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, nil)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, err, tc.want)
		}
		if len(f.slips.byID) != 0 {
			t.Fatalf("%s: no slip should be stored", tc.name)
		}
		entries, _ := os.ReadDir(f.uploadDir)
		if len(entries) != 0 {
			t.Fatalf("%s: no file should be written, got %d", tc.name, len(entries))
		}
	}
}

func TestSubmitSlipBillState(t *testing.T) {
	t.Parallel()
	png := pngSlipBytes()
	fileHeader := func() (multipart.File, *multipart.FileHeader) {
		return fakeMultipartFile{Reader: bytes.NewReader(png)}, &multipart.FileHeader{Filename: "slip.png", Size: int64(len(png))}
	}

	f := billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	svc := f.service()
	file, header := fileHeader()
	if _, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, nil); !errors.Is(err, ErrSlipAlreadyPending) {
		t.Fatalf("pending slip: %v", err)
	}

	f = billingFixture(t)
	f.uploadDir = t.TempDir()
	paid := f.roomBill(1, "2026-12", model.BillStatusPaid, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	paidAt := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	paid.PaidAt = &paidAt
	f.bills.byID[1] = copyBill(paid)
	svc = f.service()
	file, header = fileHeader()
	if _, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, nil); !errors.Is(err, ErrBillAlreadyPaid) {
		t.Fatalf("paid bill: %v", err)
	}

	f = billingFixture(t)
	f.uploadDir = t.TempDir()
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	other.RoomID = 3
	other.ContractID = 8
	f.bills.byID[3] = copyBill(other)
	svc = f.service()
	file, header = fileHeader()
	if _, err := svc.SubmitSlip(context.Background(), 9, 3, file, header, nil); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("foreign contract bill: %v", err)
	}

	f = billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	svc = f.service()
	file, header = fileHeader()
	if _, err := svc.SubmitSlip(context.Background(), 9, 404, file, header, nil); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("missing bill: %v", err)
	}

	f = billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	svc = f.service()
	file, header = fileHeader()
	if _, err := svc.SubmitSlip(context.Background(), 10, 1, file, header, nil); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("no active contract: %v", err)
	}
}

func TestSubmitSlipRemovesFileWhenTransactionFails(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.uploadDir = t.TempDir()
	f.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	f.slips.createErr = errors.New("db down")
	svc := f.service()

	png := pngSlipBytes()
	file := fakeMultipartFile{Reader: bytes.NewReader(png)}
	header := &multipart.FileHeader{Filename: "slip.png", Size: int64(len(png))}
	if _, err := svc.SubmitSlip(context.Background(), 9, 1, file, header, nil); err == nil {
		t.Fatal("expected the transaction failure to surface")
	}
	entries, err := os.ReadDir(f.uploadDir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("the written file should be removed, got %d entries", len(entries))
	}
	if f.bills.byID[1].Status != model.BillStatusIssued {
		t.Fatalf("bill should stay issued: %q", f.bills.byID[1].Status)
	}
}

func TestMySlipFile(t *testing.T) {
	t.Parallel()
	f := billingFixture(t)
	f.roomBill(1, "2026-12", model.BillStatusPendingSlip, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	other := f.roomBill(3, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	other.RoomID = 3
	other.ContractID = 8
	f.bills.byID[3] = copyBill(other)
	f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusRejected, FilePath: "old.png"})
	latest := f.slips.add(&model.PaymentSlip{BillID: 1, Status: model.SlipStatusPending, FilePath: "new.png"})
	svc := f.service()

	slip, err := svc.MySlipFile(context.Background(), 9, 1)
	if err != nil {
		t.Fatalf("my slip file: %v", err)
	}
	if slip.ID != latest.ID || slip.FilePath != "new.png" {
		t.Fatalf("slip: %+v", slip)
	}
	if _, err := svc.MySlipFile(context.Background(), 9, 3); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("foreign bill: %v", err)
	}
	if _, err := svc.MySlipFile(context.Background(), 9, 404); !errors.Is(err, ErrBillNotFound) {
		t.Fatalf("missing bill: %v", err)
	}

	// A bill without slips has nothing to download.
	f2 := billingFixture(t)
	f2.roomBill(1, "2026-12", model.BillStatusIssued, time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local))
	svc2 := f2.service()
	if _, err := svc2.MySlipFile(context.Background(), 9, 1); !errors.Is(err, ErrSlipNotFound) {
		t.Fatalf("no slip: %v", err)
	}
	if _, err := svc2.MySlipFile(context.Background(), 10, 1); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("no contract: %v", err)
	}
}
