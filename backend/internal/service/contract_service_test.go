package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"

	"github.com/go-sql-driver/mysql"
)

type contractUsers struct {
	byID    map[uint]*model.User
	byEmail map[string]*model.User
	saved   []*model.User
}

func copyContractUser(u *model.User) *model.User {
	cp := *u
	if u.Phone != nil {
		p := *u.Phone
		cp.Phone = &p
	}
	return &cp
}

func (r *contractUsers) Create(context.Context, *model.User) error { return nil }
func (r *contractUsers) FindByEmail(_ context.Context, email string) (*model.User, error) {
	u := r.byEmail[email]
	if u == nil {
		return nil, nil
	}
	return copyContractUser(u), nil
}
func (r *contractUsers) FindByID(_ context.Context, id uint) (*model.User, error) {
	u := r.byID[id]
	if u == nil {
		return nil, nil
	}
	return copyContractUser(u), nil
}
func (r *contractUsers) ExistsByEmail(context.Context, string) (bool, error) { return false, nil }
func (r *contractUsers) List(context.Context, repository.UserListFilter) ([]model.User, int64, error) {
	return nil, 0, nil
}
func (r *contractUsers) Save(_ context.Context, user *model.User) error {
	cp := copyContractUser(user)
	r.byID[user.ID] = cp
	if user.Email != "" {
		r.byEmail[user.Email] = cp
	}
	r.saved = append(r.saved, cp)
	return nil
}
func (r *contractUsers) UpdatePassword(context.Context, uint, string) error       { return nil }
func (r *contractUsers) SetActive(context.Context, uint, bool) error              { return nil }
func (r *contractUsers) CountActiveAdmins(context.Context) (int64, error)         { return 0, nil }
func (r *contractUsers) UpdateLastLoginAt(context.Context, uint, time.Time) error { return nil }

var _ repository.UserRepository = (*contractUsers)(nil)

func copyContract(c *model.Contract) *model.Contract {
	cp := *c
	if c.UserID != nil {
		v := *c.UserID
		cp.UserID = &v
	}
	if c.NationalID != nil {
		v := *c.NationalID
		cp.NationalID = &v
	}
	if c.EmergencyName != nil {
		v := *c.EmergencyName
		cp.EmergencyName = &v
	}
	if c.EmergencyPhone != nil {
		v := *c.EmergencyPhone
		cp.EmergencyPhone = &v
	}
	if c.EndedAt != nil {
		v := *c.EndedAt
		cp.EndedAt = &v
	}
	if c.EndNote != nil {
		v := *c.EndNote
		cp.EndNote = &v
	}
	if c.Room != nil {
		room := *c.Room
		if c.Room.Building != nil {
			b := *c.Room.Building
			room.Building = &b
		}
		cp.Room = &room
	}
	return &cp
}

type contractStore struct {
	byID      map[uint]*model.Contract
	nextID    uint
	created   *model.Contract
	saved     []*model.Contract
	list      []model.Contract
	total     int64
	filter    repository.ContractListFilter
	createErr error
	saveErr   error
}

func (r *contractStore) Create(_ context.Context, contract *model.Contract) error {
	if r.createErr != nil {
		return r.createErr
	}
	if r.nextID == 0 {
		r.nextID = 1
	}
	contract.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Contract{}
	}
	cp := copyContract(contract)
	r.byID[contract.ID] = cp
	r.created = contract
	return nil
}
func (r *contractStore) FindByID(_ context.Context, id uint) (*model.Contract, error) {
	c := r.byID[id]
	if c == nil {
		return nil, nil
	}
	return copyContract(c), nil
}
func (r *contractStore) List(_ context.Context, filter repository.ContractListFilter) ([]model.Contract, int64, error) {
	r.filter = filter
	out := r.list
	if out == nil {
		out = []model.Contract{}
	}
	return out, r.total, nil
}
func (r *contractStore) FindActiveByRoomID(_ context.Context, roomID uint) (*model.Contract, error) {
	for _, c := range r.byID {
		if c.RoomID == roomID && c.Status == model.ContractStatusActive {
			return copyContract(c), nil
		}
	}
	return nil, nil
}
func (r *contractStore) FindActiveByUserID(_ context.Context, userID uint) (*model.Contract, error) {
	for _, c := range r.byID {
		if c.UserID != nil && *c.UserID == userID && c.Status == model.ContractStatusActive {
			return copyContract(c), nil
		}
	}
	return nil, nil
}
func (r *contractStore) Save(_ context.Context, contract *model.Contract) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	cp := copyContract(contract)
	r.byID[contract.ID] = cp
	r.saved = append(r.saved, cp)
	return nil
}

var _ repository.ContractRepository = (*contractStore)(nil)

type contractFixtureParts struct {
	users     *contractUsers
	dorms     *dormStore
	settings  *settingsStore
	buildings *buildingStore
	rooms     *roomStore
	contracts *contractStore
}

func contractFixture() contractFixtureParts {
	building := &model.Building{ID: 1, DormID: 1, Code: "A", Label: "ตึก A"}
	otherBuilding := &model.Building{ID: 2, DormID: 2, Code: "A", Label: "ตึก A หออื่น"}
	return contractFixtureParts{
		users: &contractUsers{
			byID:    map[uint]*model.User{10: ownerUser(10)},
			byEmail: map[string]*model.User{},
		},
		dorms:     &dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		settings:  &settingsStore{byDorm: map[uint]*model.DormSettings{1: {DormID: 1, NoticeDays: 30}}},
		buildings: &buildingStore{byID: map[uint]*model.Building{1: building, 2: otherBuilding}},
		rooms: &roomStore{byID: map[uint]*model.Room{
			1: {ID: 1, BuildingID: 1, Number: "101", Floor: 1, Rent: 380000, Status: model.RoomStatusVacant, Building: building},
			2: {ID: 2, BuildingID: 1, Number: "102", Floor: 1, Rent: 380000, Status: model.RoomStatusReserved, Building: building},
			3: {ID: 3, BuildingID: 1, Number: "103", Floor: 1, Rent: 380000, Status: model.RoomStatusOccupied, Building: building},
			4: {ID: 4, BuildingID: 1, Number: "104", Floor: 1, Rent: 380000, Status: model.RoomStatusMaintenance, Building: building},
			9: {ID: 9, BuildingID: 2, Number: "101", Floor: 1, Rent: 380000, Status: model.RoomStatusVacant, Building: otherBuilding},
		}},
		contracts: &contractStore{byID: map[uint]*model.Contract{}},
	}
}

func (f contractFixtureParts) service() *ContractService {
	return NewContractService(f.users, f.dorms, f.settings, f.buildings, f.rooms, f.contracts, nopTx{}, newLegacyTestAccess(f.users))
}

func validCreateInput(roomID uint) CreateContractInput {
	return CreateContractInput{
		RoomID:    roomID,
		Name:      " สมชาย ใจดี ",
		Phone:     " 081-234-5678 ",
		Deposit:   900000,
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
	}
}

func TestCreateContractHappyPath(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	svc := f.service()

	contract, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(1))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if contract.Status != model.ContractStatusActive || contract.DormID != 1 || contract.RoomID != 1 {
		t.Fatalf("contract: %+v", contract)
	}
	if contract.Name != "สมชาย ใจดี" || contract.Phone != "081-234-5678" {
		t.Fatalf("normalized fields: %+v", contract)
	}
	if contract.UserID != nil {
		t.Fatalf("unlinked contract should have no user, got %d", *contract.UserID)
	}
	if f.rooms.byID[1].Status != model.RoomStatusOccupied {
		t.Fatalf("room should be occupied, got %q", f.rooms.byID[1].Status)
	}
	if f.rooms.byID[1].Number != "101" || f.rooms.byID[1].Rent != 380000 {
		t.Fatalf("room identity should be kept: %+v", f.rooms.byID[1])
	}
	if contract.Room == nil || contract.Room.Number != "101" || contract.Room.Building == nil || contract.Room.Building.Code != "A" {
		t.Fatalf("created contract should carry room/building: %+v", contract.Room)
	}
	if f.contracts.created == nil || f.contracts.created.ID != contract.ID {
		t.Fatalf("store contract: %+v", f.contracts.created)
	}

	// A reserved room can also be assigned; it becomes occupied too.
	if _, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(2)); err != nil {
		t.Fatalf("reserved room: %v", err)
	}
	if f.rooms.byID[2].Status != model.RoomStatusOccupied {
		t.Fatalf("reserved room should become occupied, got %q", f.rooms.byID[2].Status)
	}
}

func TestCreateContractRoomNotVacant(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	svc := f.service()

	for _, roomID := range []uint{3, 4} {
		_, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(roomID))
		if !errors.Is(err, ErrRoomNotVacant) {
			t.Fatalf("room %d: got %v", roomID, err)
		}
	}
	if f.contracts.created != nil {
		t.Fatal("no contract should be created")
	}
}

func TestCreateContractRoomHasActiveContract(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.byID[7] = &model.Contract{ID: 7, DormID: 1, RoomID: 1, Status: model.ContractStatusActive}
	svc := f.service()

	_, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(1))
	if !errors.Is(err, ErrRoomHasActiveContract) {
		t.Fatalf("got %v", err)
	}

	// An ended contract for the same room does not block a new one.
	f.contracts.byID[7].Status = model.ContractStatusEnded
	if _, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(1)); err != nil {
		t.Fatalf("ended contract should not block: %v", err)
	}
}

func TestCreateContractRoomInOtherDorm(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	svc := f.service()

	_, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(9))
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateContractAccessDenied(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.users.byID[20] = &model.User{ID: 20, Role: model.RoleTenant, IsActive: true}
	svc := f.service()

	if _, err := svc.CreateContract(context.Background(), 20, 1, validCreateInput(1)); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.ListContracts(context.Background(), 20, 1, "", 1, 20); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("list: %v", err)
	}
	if _, err := svc.GetContract(context.Background(), 20, 1, 7); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("get: %v", err)
	}
}

func TestCreateContractDuplicateKeyMapsToLinked(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.createErr = &mysql.MySQLError{Number: mysqlERDupEntry, Message: "duplicate"}
	svc := f.service()

	_, err := svc.CreateContract(context.Background(), 10, 1, validCreateInput(1))
	if !errors.Is(err, ErrUserAlreadyLinked) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateContractValidation(t *testing.T) {
	t.Parallel()
	email := "tenant@example.com"
	cases := []struct {
		name string
		mut  func(in *CreateContractInput)
		want error
	}{
		{"blank name", func(in *CreateContractInput) { in.Name = "   " }, ErrInvalidContractName},
		{"long name", func(in *CreateContractInput) { in.Name = strings.Repeat("ก", 256) }, ErrInvalidContractName},
		{"blank phone", func(in *CreateContractInput) { in.Phone = "" }, ErrInvalidContractPhone},
		{"long phone", func(in *CreateContractInput) { in.Phone = strings.Repeat("0", 33) }, ErrInvalidContractPhone},
		{"deposit cap", func(in *CreateContractInput) { in.Deposit = MaxMoneySatang + 1 }, ErrInvalidContractDeposit},
		{"end before start", func(in *CreateContractInput) { in.EndDate = in.StartDate.AddDate(0, 0, -1) }, ErrInvalidContractDates},
		{"missing end", func(in *CreateContractInput) { in.EndDate = time.Time{} }, ErrInvalidContractDates},
		{"short national id", func(in *CreateContractInput) {
			v := "123456789012"
			in.NationalID = &v
		}, ErrInvalidContractNationalID},
		{"non digit national id", func(in *CreateContractInput) {
			v := "123456789012a"
			in.NationalID = &v
		}, ErrInvalidContractNationalID},
		{"email without at", func(in *CreateContractInput) {
			v := "tenant.example.com"
			in.Email = &v
		}, ErrInvalidLinkEmail},
		{"email too long", func(in *CreateContractInput) {
			v := strings.Repeat("a", 250) + "@x.com"
			in.Email = &v
		}, ErrInvalidLinkEmail},
		{"email not found", func(in *CreateContractInput) {
			in.Email = &email
		}, ErrInvalidLinkEmail},
	}

	for _, tc := range cases {
		f := contractFixture()
		svc := f.service()
		in := validCreateInput(1)
		tc.mut(&in)
		_, err := svc.CreateContract(context.Background(), 10, 1, in)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, err, tc.want)
		}
		if f.contracts.created != nil {
			t.Fatalf("%s: no contract should be created", tc.name)
		}
	}
}

func TestCreateContractEmailLinkRejectedForPrivilegedRoles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		role   string
		active bool
	}{
		{"owner role", model.RoleOwner, true},
		{"admin role", model.RoleAdmin, true},
		{"inactive user", model.RoleUser, false},
	} {
		f := contractFixture()
		f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: tc.role, IsActive: tc.active}
		f.users.byEmail["tenant@example.com"] = f.users.byID[9]
		svc := f.service()

		email := "tenant@example.com"
		in := validCreateInput(1)
		in.Email = &email
		_, err := svc.CreateContract(context.Background(), 10, 1, in)
		if !errors.Is(err, ErrInvalidLinkEmail) {
			t.Fatalf("%s: got %v", tc.name, err)
		}
		if f.users.byID[9].Role != tc.role {
			t.Fatalf("%s: user role must not change", tc.name)
		}
	}
}

func TestCreateContractUserAlreadyLinked(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	linked := uint(9)
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	f.contracts.byID[7] = &model.Contract{ID: 7, DormID: 1, RoomID: 3, UserID: &linked, Status: model.ContractStatusActive}
	svc := f.service()

	email := "tenant@example.com"
	in := validCreateInput(1)
	in.Email = &email
	_, err := svc.CreateContract(context.Background(), 10, 1, in)
	if !errors.Is(err, ErrUserAlreadyLinked) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateContractLinksUserAndPromotesRole(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleUser, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	svc := f.service()

	email := "  Tenant@Example.COM "
	in := validCreateInput(1)
	in.Email = &email
	contract, err := svc.CreateContract(context.Background(), 10, 1, in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if contract.UserID == nil || *contract.UserID != 9 {
		t.Fatalf("user_id: %v", contract.UserID)
	}
	if f.users.byID[9].Role != model.RoleTenant {
		t.Fatalf("role: %q", f.users.byID[9].Role)
	}
	if f.rooms.byID[1].Status != model.RoomStatusOccupied {
		t.Fatalf("room: %q", f.rooms.byID[1].Status)
	}
}

func TestGetContractWrongDormIsNotFound(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.byID[7] = &model.Contract{ID: 7, DormID: 2, RoomID: 1, Status: model.ContractStatusActive}
	svc := f.service()

	_, err := svc.GetContract(context.Background(), 10, 1, 7)
	if !errors.Is(err, ErrContractNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := svc.GetContract(context.Background(), 10, 1, 404); !errors.Is(err, ErrContractNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestGetContractInDorm(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.byID[7] = &model.Contract{ID: 7, DormID: 1, RoomID: 1, Status: model.ContractStatusActive, Room: &model.Room{
		ID: 1, BuildingID: 1, Number: "101", Building: &model.Building{ID: 1, DormID: 1, Code: "A", Label: "ตึก A"},
	}}
	svc := f.service()

	contract, err := svc.GetContract(context.Background(), 10, 1, 7)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if contract.ID != 7 || contract.Room.Number != "101" || contract.Room.Building.Code != "A" {
		t.Fatalf("contract: %+v", contract)
	}
}

func TestListContractsFilterAndPagination(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.list = []model.Contract{{ID: 7, DormID: 1}}
	f.contracts.total = 11
	svc := f.service()

	result, err := svc.ListContracts(context.Background(), 10, 1, model.ContractStatusActive, 2, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if f.contracts.filter.DormID == nil || *f.contracts.filter.DormID != 1 {
		t.Fatalf("dorm filter: %+v", f.contracts.filter)
	}
	if f.contracts.filter.Status != model.ContractStatusActive {
		t.Fatalf("status filter: %+v", f.contracts.filter)
	}
	if f.contracts.filter.Offset != 10 || f.contracts.filter.Limit != 10 {
		t.Fatalf("offset/limit: %+v", f.contracts.filter)
	}
	if result.Total != 11 || result.Page != 2 || result.PageSize != 10 || len(result.Contracts) != 1 {
		t.Fatalf("result: %+v", result)
	}

	if _, err := svc.ListContracts(context.Background(), 10, 1, "paused", 1, 20); !errors.Is(err, ErrInvalidContractStatus) {
		t.Fatalf("invalid status: %v", err)
	}

	// Empty status must not filter.
	if _, err := svc.ListContracts(context.Background(), 10, 1, "", 1, 20); err != nil {
		t.Fatalf("no status: %v", err)
	}
	if f.contracts.filter.Status != "" {
		t.Fatalf("status should be empty: %+v", f.contracts.filter)
	}
}

func TestUpdateContract(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.byID[7] = &model.Contract{
		ID: 7, DormID: 1, RoomID: 1, Name: "เก่า", Phone: "081-111-1111",
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
		Status:    model.ContractStatusActive,
	}
	svc := f.service()

	if _, err := svc.UpdateContract(context.Background(), 10, 1, 7, UpdateContractInput{}); !errors.Is(err, ErrNoUpdates) {
		t.Fatalf("no updates: %v", err)
	}

	early := time.Date(2026, time.May, 31, 0, 0, 0, 0, time.UTC)
	if _, err := svc.UpdateContract(context.Background(), 10, 1, 7, UpdateContractInput{EndDate: &early}); !errors.Is(err, ErrInvalidContractDates) {
		t.Fatalf("end before start: %v", err)
	}

	name := " สมชาย ใจดี "
	phone := " 082-222-2222 "
	nationalID := "1234567890123"
	emergencyName := "สมศรี ใจดี"
	emergencyPhone := " 084-567-8901 "
	endDate := time.Date(2027, time.June, 30, 0, 0, 0, 0, time.UTC)
	blank := "  "
	got, err := svc.UpdateContract(context.Background(), 10, 1, 7, UpdateContractInput{
		Name:           &name,
		Phone:          &phone,
		NationalID:     &nationalID,
		EmergencyName:  &emergencyName,
		EmergencyPhone: &emergencyPhone,
		EndDate:        &endDate,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.Name != "สมชาย ใจดี" || got.Phone != "082-222-2222" {
		t.Fatalf("normalized: %+v", got)
	}
	if got.NationalID == nil || *got.NationalID != "1234567890123" {
		t.Fatalf("national id: %v", got.NationalID)
	}
	if got.EmergencyName == nil || *got.EmergencyName != "สมศรี ใจดี" {
		t.Fatalf("emergency name: %v", got.EmergencyName)
	}
	if got.EmergencyPhone == nil || *got.EmergencyPhone != "084-567-8901" {
		t.Fatalf("emergency phone: %v", got.EmergencyPhone)
	}
	if !got.EndDate.Equal(endDate) {
		t.Fatalf("end date: %v", got.EndDate)
	}
	if len(f.contracts.saved) != 1 {
		t.Fatalf("saves: %d", len(f.contracts.saved))
	}

	// Blank optional fields clear the stored value.
	if _, err := svc.UpdateContract(context.Background(), 10, 1, 7, UpdateContractInput{NationalID: &blank, EmergencyName: &blank, EmergencyPhone: &blank}); err != nil {
		t.Fatalf("clear: %v", err)
	}
	stored := f.contracts.byID[7]
	if stored.NationalID != nil || stored.EmergencyName != nil || stored.EmergencyPhone != nil {
		t.Fatalf("cleared fields: %+v", stored)
	}
}

func TestUpdateContractInvalidNationalID(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.contracts.byID[7] = &model.Contract{ID: 7, DormID: 1, RoomID: 1, Status: model.ContractStatusActive}
	svc := f.service()

	bad := "123"
	if _, err := svc.UpdateContract(context.Background(), 10, 1, 7, UpdateContractInput{NationalID: &bad}); !errors.Is(err, ErrInvalidContractNationalID) {
		t.Fatalf("got %v", err)
	}
}

func TestEndContract(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	linked := uint(9)
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	f.rooms.byID[1].Status = model.RoomStatusOccupied
	f.contracts.byID[7] = &model.Contract{
		ID: 7, DormID: 1, RoomID: 1, UserID: &linked, Name: "สมชาย ใจดี",
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
		Status:    model.ContractStatusActive,
		Room: &model.Room{
			ID: 1, BuildingID: 1, Number: "101", Status: model.RoomStatusOccupied,
			Building: &model.Building{ID: 1, DormID: 1, Code: "A", Label: "ตึก A"},
		},
	}
	svc := f.service()

	endDate := time.Date(2026, time.December, 18, 0, 0, 0, 0, time.UTC)
	got, err := svc.EndContract(context.Background(), 10, 1, 7, EndContractInput{EndDate: endDate, Note: " ย้ายออกก่อนกำหนด "})
	if err != nil {
		t.Fatalf("end: %v", err)
	}
	if got.Status != model.ContractStatusEnded {
		t.Fatalf("status: %q", got.Status)
	}
	if got.EndedAt == nil {
		t.Fatal("ended_at should be set")
	}
	if got.EndNote == nil || *got.EndNote != "ย้ายออกก่อนกำหนด" {
		t.Fatalf("end note: %v", got.EndNote)
	}
	if !got.EndDate.Equal(endDate) {
		t.Fatalf("end date: %v", got.EndDate)
	}
	if f.rooms.byID[1].Status != model.RoomStatusVacant {
		t.Fatalf("room should be vacant, got %q", f.rooms.byID[1].Status)
	}
	if f.users.byID[9].Role != model.RoleUser {
		t.Fatalf("user should be demoted, got %q", f.users.byID[9].Role)
	}
	if got.UserID != nil {
		t.Fatalf("ended contract should clear the account link, got user %d", *got.UserID)
	}
	if f.contracts.byID[7].UserID != nil {
		t.Fatal("stored ended contract should clear the account link")
	}

	// Ending again is rejected.
	if _, err := svc.EndContract(context.Background(), 10, 1, 7, EndContractInput{}); !errors.Is(err, ErrContractNotActive) {
		t.Fatalf("second end: %v", err)
	}
}

func TestEndContractThenRelinkSameUser(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	linked := uint(9)
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	f.rooms.byID[1].Status = model.RoomStatusOccupied
	f.contracts.byID[7] = &model.Contract{
		ID: 7, DormID: 1, RoomID: 1, UserID: &linked, Name: "สมชาย ใจดี",
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
		Status:    model.ContractStatusActive,
	}
	svc := f.service()

	if _, err := svc.EndContract(context.Background(), 10, 1, 7, EndContractInput{}); err != nil {
		t.Fatalf("end: %v", err)
	}

	// The same account can be linked to a new contract for another room:
	// the ended row no longer holds user_id, so uq_contracts_user passes.
	email := "tenant@example.com"
	in := validCreateInput(2)
	in.Email = &email
	contract, err := svc.CreateContract(context.Background(), 10, 1, in)
	if err != nil {
		t.Fatalf("relink create: %v", err)
	}
	if contract.UserID == nil || *contract.UserID != 9 {
		t.Fatalf("user_id: %v", contract.UserID)
	}
	if f.users.byID[9].Role != model.RoleTenant {
		t.Fatalf("role should be re-promoted, got %q", f.users.byID[9].Role)
	}
}

func TestEndContractDefaultsEndDateToTodayAndKeepsRolesOfOthers(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.rooms.byID[1].Status = model.RoomStatusOccupied
	f.contracts.byID[7] = &model.Contract{
		ID: 7, DormID: 1, RoomID: 1,
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
		Status:    model.ContractStatusActive,
	}
	// An owner account shares the dorm but is not linked to the contract.
	f.users.byID[10].Role = model.RoleOwner
	svc := f.service()

	got, err := svc.EndContract(context.Background(), 10, 1, 7, EndContractInput{})
	if err != nil {
		t.Fatalf("end: %v", err)
	}
	if got.EndNote != nil {
		t.Fatalf("end note should stay nil, got %q", *got.EndNote)
	}
	if got.EndedAt == nil {
		t.Fatal("ended_at should be set")
	}
	now := time.Now()
	want := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !got.EndDate.Equal(want) && !got.EndDate.Equal(want.AddDate(0, 0, -1)) {
		t.Fatalf("default end date: %v", got.EndDate)
	}
	if f.rooms.byID[1].Status != model.RoomStatusVacant {
		t.Fatalf("room: %q", f.rooms.byID[1].Status)
	}
	if len(f.users.saved) != 0 {
		t.Fatalf("no user should be touched for an unlinked contract, saved %+v", f.users.saved)
	}
}

func TestMyContractNotFound(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	ended := &model.Contract{ID: 7, DormID: 1, RoomID: 1, UserID: ptrToUint(9), Status: model.ContractStatusEnded}
	f.contracts.byID[7] = ended
	svc := f.service()

	if _, err := svc.MyContract(context.Background(), 9); !errors.Is(err, ErrContractNotFound) {
		t.Fatalf("got %v", err)
	}
	// Users without an active contract (e.g. role user) also get not found.
	if _, err := svc.MyContract(context.Background(), 10); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("owner: %v", err)
	}
}

func ptrToUint(v uint) *uint { return &v }

func TestMyContractLoadsDormRoomAndSettings(t *testing.T) {
	t.Parallel()
	f := contractFixture()
	linked := uint(9)
	f.users.byID[9] = &model.User{ID: 9, Email: "tenant@example.com", Role: model.RoleTenant, IsActive: true}
	f.users.byEmail["tenant@example.com"] = f.users.byID[9]
	f.contracts.byID[7] = &model.Contract{
		ID: 7, DormID: 1, RoomID: 1, UserID: &linked, Name: "สมชาย ใจดี", Deposit: 900000,
		StartDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC),
		Status:    model.ContractStatusActive,
	}
	svc := f.service()

	result, err := svc.MyContract(context.Background(), 9)
	if err != nil {
		t.Fatalf("my contract: %v", err)
	}
	if result.Contract.ID != 7 || result.Contract.Status != model.ContractStatusActive {
		t.Fatalf("contract: %+v", result.Contract)
	}
	if result.Contract.Room == nil || result.Contract.Room.Number != "101" {
		t.Fatalf("room: %+v", result.Contract.Room)
	}
	if result.Contract.Room.Building == nil || result.Contract.Room.Building.Code != "A" || result.Contract.Room.Building.Label != "ตึก A" {
		t.Fatalf("building: %+v", result.Contract.Room.Building)
	}
	if result.Dorm == nil || result.Dorm.ID != 1 {
		t.Fatalf("dorm: %+v", result.Dorm)
	}
	if result.Settings == nil || result.Settings.NoticeDays != 30 {
		t.Fatalf("settings: %+v", result.Settings)
	}
}
