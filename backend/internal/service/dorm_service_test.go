package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"github.com/go-sql-driver/mysql"
)

type dormUsers struct {
	byID map[uint]*model.User
}

func (r *dormUsers) Create(context.Context, *model.User) error { return nil }
func (r *dormUsers) FindByEmail(context.Context, string) (*model.User, error) {
	return nil, nil
}
func (r *dormUsers) FindByID(_ context.Context, id uint) (*model.User, error) {
	u := r.byID[id]
	if u == nil {
		return nil, nil
	}
	cp := *u
	return &cp, nil
}
func (r *dormUsers) ExistsByEmail(context.Context, string) (bool, error) { return false, nil }
func (r *dormUsers) List(context.Context, repository.UserListFilter) ([]model.User, int64, error) {
	return nil, 0, nil
}
func (r *dormUsers) Save(context.Context, *model.User) error                  { return nil }
func (r *dormUsers) UpdatePassword(context.Context, uint, string) error       { return nil }
func (r *dormUsers) SetActive(context.Context, uint, bool) error              { return nil }
func (r *dormUsers) CountActiveAdmins(context.Context) (int64, error)         { return 0, nil }
func (r *dormUsers) UpdateLastLoginAt(context.Context, uint, time.Time) error { return nil }

var _ repository.UserRepository = (*dormUsers)(nil)

type dormStore struct {
	byID    map[uint]*model.Dorm
	nextID  uint
	list    []model.Dorm
	total   int64
	filter  repository.DormListFilter
	created *model.Dorm
}

func (r *dormStore) Create(_ context.Context, dorm *model.Dorm) error {
	if r.nextID == 0 {
		r.nextID = 1
	}
	dorm.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Dorm{}
	}
	cp := *dorm
	r.byID[dorm.ID] = &cp
	r.created = dorm
	return nil
}
func (r *dormStore) FindByID(_ context.Context, id uint) (*model.Dorm, error) {
	d := r.byID[id]
	if d == nil {
		return nil, nil
	}
	cp := *d
	return &cp, nil
}
func (r *dormStore) FindByOwnerIDAndName(context.Context, uint, string) (*model.Dorm, error) {
	return nil, nil
}
func (r *dormStore) List(_ context.Context, filter repository.DormListFilter) ([]model.Dorm, int64, error) {
	r.filter = filter
	out := r.list
	if out == nil {
		out = []model.Dorm{}
	}
	return out, r.total, nil
}
func (r *dormStore) Save(_ context.Context, dorm *model.Dorm) error {
	cp := *dorm
	r.byID[dorm.ID] = &cp
	return nil
}

var _ repository.DormRepository = (*dormStore)(nil)

type settingsStore struct {
	byDorm  map[uint]*model.DormSettings
	created *model.DormSettings
}

func (r *settingsStore) FindByDormID(_ context.Context, dormID uint) (*model.DormSettings, error) {
	s := r.byDorm[dormID]
	if s == nil {
		return nil, nil
	}
	cp := *s
	return &cp, nil
}
func (r *settingsStore) Create(_ context.Context, settings *model.DormSettings) error {
	if r.byDorm == nil {
		r.byDorm = map[uint]*model.DormSettings{}
	}
	cp := *settings
	r.byDorm[settings.DormID] = &cp
	r.created = settings
	return nil
}
func (r *settingsStore) Save(_ context.Context, settings *model.DormSettings) error {
	cp := *settings
	r.byDorm[settings.DormID] = &cp
	return nil
}

var _ repository.DormSettingsRepository = (*settingsStore)(nil)

type buildingStore struct {
	byID    map[uint]*model.Building
	nextID  uint
	deleted uint
	saveErr error
}

func (r *buildingStore) Create(_ context.Context, building *model.Building) error {
	if r.nextID == 0 {
		r.nextID = 1
	}
	building.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Building{}
	}
	cp := *building
	r.byID[building.ID] = &cp
	return nil
}
func (r *buildingStore) FindByID(_ context.Context, id uint) (*model.Building, error) {
	b := r.byID[id]
	if b == nil {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}
func (r *buildingStore) FindByDormIDAndCode(_ context.Context, dormID uint, code string) (*model.Building, error) {
	for _, b := range r.byID {
		if b.DormID == dormID && b.Code == code {
			cp := *b
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *buildingStore) ListByDormID(_ context.Context, dormID uint) ([]model.Building, error) {
	var out []model.Building
	for _, b := range r.byID {
		if b.DormID == dormID {
			out = append(out, *b)
		}
	}
	return out, nil
}
func (r *buildingStore) Save(_ context.Context, building *model.Building) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	cp := *building
	r.byID[building.ID] = &cp
	return nil
}
func (r *buildingStore) Delete(_ context.Context, id uint) error {
	r.deleted = id
	delete(r.byID, id)
	return nil
}

var _ repository.BuildingRepository = (*buildingStore)(nil)

type roomStore struct {
	byID      map[uint]*model.Room
	nextID    uint
	deleted   uint
	deleteErr error
	filter    repository.RoomListFilter
}

func (r *roomStore) Create(_ context.Context, room *model.Room) error {
	if r.nextID == 0 {
		r.nextID = 1
	}
	room.ID = r.nextID
	r.nextID++
	if r.byID == nil {
		r.byID = map[uint]*model.Room{}
	}
	cp := *room
	if room.Building != nil {
		b := *room.Building
		cp.Building = &b
	}
	r.byID[room.ID] = &cp
	return nil
}
func (r *roomStore) FindByID(_ context.Context, id uint) (*model.Room, error) {
	room := r.byID[id]
	if room == nil {
		return nil, nil
	}
	cp := *room
	if room.Building != nil {
		b := *room.Building
		cp.Building = &b
	}
	return &cp, nil
}
func (r *roomStore) FindByBuildingIDAndNumber(_ context.Context, buildingID uint, number string) (*model.Room, error) {
	for _, room := range r.byID {
		if room.BuildingID == buildingID && room.Number == number {
			cp := *room
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *roomStore) List(_ context.Context, filter repository.RoomListFilter) ([]model.Room, error) {
	r.filter = filter
	var out []model.Room
	for _, room := range r.byID {
		if filter.BuildingID != nil && room.BuildingID != *filter.BuildingID {
			continue
		}
		if filter.Floor != nil && room.Floor != *filter.Floor {
			continue
		}
		if filter.Status != "" && room.Status != filter.Status {
			continue
		}
		out = append(out, *room)
	}
	return out, nil
}
func (r *roomStore) Save(_ context.Context, room *model.Room) error {
	cp := *room
	if room.Building != nil {
		b := *room.Building
		cp.Building = &b
	}
	r.byID[room.ID] = &cp
	return nil
}
func (r *roomStore) Delete(_ context.Context, id uint) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.deleted = id
	delete(r.byID, id)
	return nil
}
func (r *roomStore) CountByBuildingID(_ context.Context, buildingID uint) (int64, error) {
	var n int64
	for _, room := range r.byID {
		if room.BuildingID == buildingID {
			n++
		}
	}
	return n, nil
}

var _ repository.RoomRepository = (*roomStore)(nil)

func testDormService(users *dormUsers, dorms *dormStore, settings *settingsStore, buildings *buildingStore, rooms *roomStore) *DormService {
	if users == nil {
		users = &dormUsers{byID: map[uint]*model.User{}}
	}
	if dorms == nil {
		dorms = &dormStore{byID: map[uint]*model.Dorm{}}
	}
	if settings == nil {
		settings = &settingsStore{byDorm: map[uint]*model.DormSettings{}}
	}
	if buildings == nil {
		buildings = &buildingStore{byID: map[uint]*model.Building{}}
	}
	if rooms == nil {
		rooms = &roomStore{byID: map[uint]*model.Room{}}
	}
	return NewDormService(users, dorms, settings, buildings, rooms, nopTx{}, newLegacyTestAccess(users))
}

func ownerUser(id uint) *model.User {
	return &model.User{ID: id, Role: model.RoleOwner, IsActive: true}
}

func adminUser(id uint) *model.User {
	return &model.User{ID: id, Role: model.RoleAdmin, IsActive: true}
}

func TestListDormsOwnerSeesOnlyOwn(t *testing.T) {
	t.Parallel()
	dorms := &dormStore{byID: map[uint]*model.Dorm{}, list: []model.Dorm{{ID: 1, OwnerID: 10}}, total: 1}
	svc := testDormService(&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}}, dorms, nil, nil, nil)

	result, err := svc.ListDorms(context.Background(), 10, 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if dorms.filter.OwnerID == nil || *dorms.filter.OwnerID != 10 {
		t.Fatal("owner list should filter by owner id")
	}
	if result.Total != 1 || result.Page != 1 || result.PageSize != 20 {
		t.Fatalf("pagination: %+v", result)
	}
}

func TestListDormsAdminSeesAll(t *testing.T) {
	t.Parallel()
	dorms := &dormStore{byID: map[uint]*model.Dorm{}, total: 3}
	svc := testDormService(&dormUsers{byID: map[uint]*model.User{1: adminUser(1)}}, dorms, nil, nil, nil)

	if _, err := svc.ListDorms(context.Background(), 1, 2, 10); err != nil {
		t.Fatalf("list: %v", err)
	}
	if dorms.filter.OwnerID != nil {
		t.Fatal("admin list should not filter by owner")
	}
	if dorms.filter.Offset != 10 || dorms.filter.Limit != 10 {
		t.Fatalf("offset/limit: %+v", dorms.filter)
	}
}

func TestGetDormHidesOtherOwnersAsNotFound(t *testing.T) {
	t.Parallel()
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{2: {ID: 2, OwnerID: 11}}},
		nil, nil, nil,
	)
	_, err := svc.GetDorm(context.Background(), 10, 2)
	if !errors.Is(err, ErrDormNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestGetDormAdminCanAccessAny(t *testing.T) {
	t.Parallel()
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{1: adminUser(1)}},
		&dormStore{byID: map[uint]*model.Dorm{2: {ID: 2, OwnerID: 11, Name: "หอ"}}},
		nil, nil, nil,
	)
	dorm, err := svc.GetDorm(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if dorm.ID != 2 {
		t.Fatalf("id %d", dorm.ID)
	}
}

func TestCreateDormOwnerBecomesOwnerAndSettingsCreated(t *testing.T) {
	t.Parallel()
	users := &dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}}
	dorms := &dormStore{byID: map[uint]*model.Dorm{}, nextID: 5}
	settings := &settingsStore{byDorm: map[uint]*model.DormSettings{}}
	svc := testDormService(users, dorms, settings, nil, nil)

	other := uint(99)
	dorm, err := svc.CreateDorm(context.Background(), 10, CreateDormInput{
		Name: " หอพักโดมิ ", ShortName: " โดมิ ", OwnerID: &other,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if dorm.OwnerID != 10 {
		t.Fatalf("owner should be the actor, got %d", dorm.OwnerID)
	}
	if settings.created == nil || settings.created.DormID != dorm.ID {
		t.Fatal("expected default settings in the same transaction")
	}
	if settings.created.NoticeDays != 30 || settings.created.WaterPerUnit != 2000 {
		t.Fatalf("defaults: %+v", settings.created)
	}
}

func TestCreateDormAdminRequiresActiveOwner(t *testing.T) {
	t.Parallel()
	users := &dormUsers{byID: map[uint]*model.User{
		1:  adminUser(1),
		8:  {ID: 8, Role: model.RoleOwner, IsActive: false},
		9:  {ID: 9, Role: model.RoleTenant, IsActive: true},
		10: ownerUser(10),
	}}
	svc := testDormService(users, &dormStore{byID: map[uint]*model.Dorm{}}, &settingsStore{}, nil, nil)

	_, err := svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ"})
	if !errors.Is(err, ErrOwnerRequired) {
		t.Fatalf("missing owner_id: %v", err)
	}
	zero := uint(0)
	_, err = svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ", OwnerID: &zero})
	if !errors.Is(err, ErrOwnerRequired) {
		t.Fatalf("zero owner_id: %v", err)
	}
	missing := uint(404)
	_, err = svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ", OwnerID: &missing})
	if !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("missing user: %v", err)
	}
	inactive := uint(8)
	_, err = svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ", OwnerID: &inactive})
	if !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("inactive: %v", err)
	}
	tenant := uint(9)
	_, err = svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ", OwnerID: &tenant})
	if !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("tenant: %v", err)
	}

	ok := uint(10)
	dorm, err := svc.CreateDorm(context.Background(), 1, CreateDormInput{Name: "หอ", ShortName: "หอ", OwnerID: &ok})
	if err != nil {
		t.Fatalf("valid owner: %v", err)
	}
	if dorm.OwnerID != 10 {
		t.Fatalf("assigned %d", dorm.OwnerID)
	}
}

func TestUpdateDormValidation(t *testing.T) {
	t.Parallel()
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10, Name: "เก่า", ShortName: "เก่า"}}},
		nil, nil, nil,
	)
	_, err := svc.UpdateDorm(context.Background(), 10, 1, UpdateDormInput{})
	if !errors.Is(err, ErrNoUpdates) {
		t.Fatalf("no updates: %v", err)
	}
	empty := " "
	_, err = svc.UpdateDorm(context.Background(), 10, 1, UpdateDormInput{Name: &empty})
	if !errors.Is(err, ErrInvalidDormName) {
		t.Fatalf("blank name: %v", err)
	}
}

func TestUpdateSettingsValidation(t *testing.T) {
	t.Parallel()
	settings := &settingsStore{byDorm: map[uint]*model.DormSettings{1: {DormID: 1}}}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		settings, nil, nil,
	)

	base := UpdateSettingsInput{
		WaterPerUnit: 2000, ElectricPerUnit: 500, CommonFee: 20000, LateFeePerDay: 5000,
		PromptPayID: "081-234-5678", PromptPayName: "หอพักโดมิ", NoticeDays: 30,
	}
	got, err := svc.UpdateSettings(context.Background(), 10, 1, base)
	if err != nil {
		t.Fatalf("valid: %v", err)
	}
	if got.PromptPayID != "0812345678" {
		t.Fatalf("normalized promptpay: %q", got.PromptPayID)
	}

	tooMuch := base
	tooMuch.CommonFee = MaxMoneySatang + 1
	if _, err := svc.UpdateSettings(context.Background(), 10, 1, tooMuch); !errors.Is(err, ErrInvalidMoney) {
		t.Fatalf("cap: %v", err)
	}
	badPay := base
	badPay.PromptPayID = "123"
	if _, err := svc.UpdateSettings(context.Background(), 10, 1, badPay); !errors.Is(err, ErrInvalidPromptPay) {
		t.Fatalf("promptpay: %v", err)
	}
	days := base
	days.NoticeDays = 366
	if _, err := svc.UpdateSettings(context.Background(), 10, 1, days); !errors.Is(err, ErrInvalidNoticeDays) {
		t.Fatalf("notice: %v", err)
	}
	if _, err := svc.UpdateSettings(context.Background(), 10, 99, base); !errors.Is(err, ErrDormNotFound) {
		t.Fatalf("cross-dorm settings: %v", err)
	}
}

func TestCreateBuildingDuplicateCode(t *testing.T) {
	t.Parallel()
	buildings := &buildingStore{byID: map[uint]*model.Building{
		1: {ID: 1, DormID: 1, Code: "A", Label: "ตึก A"},
	}, nextID: 2}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		nil, buildings, nil,
	)
	_, err := svc.CreateBuilding(context.Background(), 10, 1, CreateBuildingInput{Code: "A", Label: "ซ้ำ"})
	if !errors.Is(err, ErrBuildingCodeTaken) {
		t.Fatalf("got %v", err)
	}
	got, err := svc.CreateBuilding(context.Background(), 10, 1, CreateBuildingInput{Code: "B", Label: "ตึก B", SortOrder: 1})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.Code != "B" || got.DormID != 1 {
		t.Fatalf("%+v", got)
	}
}

func TestDeleteBuildingWithRooms(t *testing.T) {
	t.Parallel()
	buildings := &buildingStore{byID: map[uint]*model.Building{1: {ID: 1, DormID: 1, Code: "A"}}}
	rooms := &roomStore{byID: map[uint]*model.Room{1: {ID: 1, BuildingID: 1, Number: "101", Status: model.RoomStatusVacant}}}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		nil, buildings, rooms,
	)
	if err := svc.DeleteBuilding(context.Background(), 10, 1, 1); !errors.Is(err, ErrBuildingHasRooms) {
		t.Fatalf("got %v", err)
	}
	if buildings.deleted != 0 {
		t.Fatal("should not delete a building that still has rooms")
	}
}

func TestDeleteBuildingWrongDorm(t *testing.T) {
	t.Parallel()
	buildings := &buildingStore{byID: map[uint]*model.Building{
		1: {ID: 1, DormID: 1, Code: "A"},
		2: {ID: 2, DormID: 2, Code: "A"},
	}}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{
			1: {ID: 1, OwnerID: 10},
			2: {ID: 2, OwnerID: 10},
		}},
		nil, buildings, &roomStore{byID: map[uint]*model.Room{}},
	)
	if err := svc.DeleteBuilding(context.Background(), 10, 1, 2); !errors.Is(err, ErrBuildingNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateRoomDuplicateAndOccupied(t *testing.T) {
	t.Parallel()
	building := &model.Building{ID: 1, DormID: 1, Code: "A"}
	rooms := &roomStore{byID: map[uint]*model.Room{
		1: {ID: 1, BuildingID: 1, Number: "101", Building: building},
	}, nextID: 2}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		nil,
		&buildingStore{byID: map[uint]*model.Building{1: building}},
		rooms,
	)
	_, err := svc.CreateRoom(context.Background(), 10, 1, CreateRoomInput{BuildingID: 1, Number: "101", Floor: 1, Rent: 380000})
	if !errors.Is(err, ErrRoomNumberTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	_, err = svc.CreateRoom(context.Background(), 10, 1, CreateRoomInput{BuildingID: 1, Number: "102", Floor: 1, Rent: 380000, Status: model.RoomStatusOccupied})
	if !errors.Is(err, ErrOccupiedNotAssignable) {
		t.Fatalf("occupied: %v", err)
	}
	got, err := svc.CreateRoom(context.Background(), 10, 1, CreateRoomInput{BuildingID: 1, Number: "102", Floor: 1, Rent: 380000})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.Status != model.RoomStatusVacant || got.Building.Code != "A" {
		t.Fatalf("%+v", got)
	}
}

func TestUpdateRoomCannotSetOccupied(t *testing.T) {
	t.Parallel()
	building := &model.Building{ID: 1, DormID: 1, Code: "A"}
	status := model.RoomStatusOccupied
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		nil,
		&buildingStore{byID: map[uint]*model.Building{1: building}},
		&roomStore{byID: map[uint]*model.Room{1: {ID: 1, BuildingID: 1, Number: "101", Status: model.RoomStatusVacant, Building: building}}},
	)
	_, err := svc.UpdateRoom(context.Background(), 10, 1, 1, UpdateRoomInput{Status: &status})
	if !errors.Is(err, ErrOccupiedNotAssignable) {
		t.Fatalf("got %v", err)
	}
}

func TestGetRoomWrongDormIsNotFound(t *testing.T) {
	t.Parallel()
	building := &model.Building{ID: 2, DormID: 2, Code: "B"}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{
			1: {ID: 1, OwnerID: 10},
			2: {ID: 2, OwnerID: 10},
		}},
		nil,
		&buildingStore{byID: map[uint]*model.Building{2: building}},
		&roomStore{byID: map[uint]*model.Room{9: {ID: 9, BuildingID: 2, Number: "101", Building: building}}},
	)
	_, err := svc.GetRoom(context.Background(), 10, 1, 9)
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestDeleteRoomNotVacantAndHistory(t *testing.T) {
	t.Parallel()
	building := &model.Building{ID: 1, DormID: 1, Code: "A"}
	rooms := &roomStore{byID: map[uint]*model.Room{
		1: {ID: 1, BuildingID: 1, Number: "101", Status: model.RoomStatusOccupied, Building: building},
		2: {ID: 2, BuildingID: 1, Number: "102", Status: model.RoomStatusVacant, Building: building},
	}}
	rooms.deleteErr = &mysql.MySQLError{Number: mysqlERRowIsReferenced, Message: "fk"}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}}},
		nil,
		&buildingStore{byID: map[uint]*model.Building{1: building}},
		rooms,
	)
	if err := svc.DeleteRoom(context.Background(), 10, 1, 1); !errors.Is(err, ErrRoomNotVacant) {
		t.Fatalf("occupied: %v", err)
	}
	if err := svc.DeleteRoom(context.Background(), 10, 1, 2); !errors.Is(err, ErrRoomHasHistory) {
		t.Fatalf("fk restrict: %v", err)
	}
}

func TestListRoomsInvalidStatusAndBuildingFilter(t *testing.T) {
	t.Parallel()
	building := &model.Building{ID: 1, DormID: 1, Code: "A"}
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{1: {ID: 1, OwnerID: 10}, 2: {ID: 2, OwnerID: 10}}},
		nil,
		&buildingStore{byID: map[uint]*model.Building{1: building, 2: {ID: 2, DormID: 2, Code: "A"}}},
		&roomStore{byID: map[uint]*model.Room{}},
	)
	if _, err := svc.ListRooms(context.Background(), 10, 1, RoomListInput{Status: "overdue"}); !errors.Is(err, ErrInvalidRoomStatus) {
		t.Fatalf("status: %v", err)
	}
	other := uint(2)
	if _, err := svc.ListRooms(context.Background(), 10, 1, RoomListInput{BuildingID: &other}); !errors.Is(err, ErrBuildingNotFound) {
		t.Fatalf("building of another dorm: %v", err)
	}
}

func TestCreateDormInvalidName(t *testing.T) {
	t.Parallel()
	svc := testDormService(
		&dormUsers{byID: map[uint]*model.User{10: ownerUser(10)}},
		&dormStore{byID: map[uint]*model.Dorm{}},
		&settingsStore{}, nil, nil,
	)
	_, err := svc.CreateDorm(context.Background(), 10, CreateDormInput{Name: "", ShortName: "หอ"})
	if !errors.Is(err, ErrInvalidDormName) {
		t.Fatalf("got %v", err)
	}
}
