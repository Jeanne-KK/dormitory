package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrDormNotFound          = errors.New("dorm not found")
	ErrBuildingNotFound      = errors.New("building not found")
	ErrRoomNotFound          = errors.New("room not found")
	ErrSettingsNotFound      = errors.New("settings not found")
	ErrOwnerRequired         = errors.New("owner_id is required")
	ErrInvalidOwner          = errors.New("owner_id must be an active user able to access their dorm")
	ErrInvalidDormName       = errors.New("invalid dorm name")
	ErrInvalidShortName      = errors.New("invalid short name")
	ErrInvalidMoney          = errors.New("invalid money amount")
	ErrInvalidPromptPay      = errors.New("invalid promptpay id")
	ErrInvalidPromptPayName  = errors.New("invalid promptpay name")
	ErrInvalidNoticeDays     = errors.New("invalid notice days")
	ErrInvalidContractTerms  = errors.New("invalid contract terms")
	ErrInvalidBuildingCode   = errors.New("invalid building code")
	ErrInvalidBuildingLabel  = errors.New("invalid building label")
	ErrInvalidRoomNumber     = errors.New("invalid room number")
	ErrInvalidFloor          = errors.New("invalid floor")
	ErrInvalidRoomStatus     = errors.New("invalid room status")
	ErrOccupiedNotAssignable = errors.New("occupied cannot be set manually")
	ErrBuildingCodeTaken     = errors.New("building code already exists")
	ErrRoomNumberTaken       = errors.New("room number already exists")
	ErrBuildingHasRooms      = errors.New("building still has rooms")
	ErrRoomNotVacant         = errors.New("room is not vacant")
	ErrRoomHasHistory        = errors.New("room has history")
	ErrBuildingHasHistory    = errors.New("building has history")
)

const (
	MaxMoneySatang      = 1_000_000_000 // 10 million baht
	MinDormNameLen      = 1
	MaxDormNameLen      = 255
	MinShortNameLen     = 1
	MaxShortNameLen     = 64
	MaxPromptPayNameLen = 255
	MaxContractTermsLen = 20000
	MaxBuildingCodeLen  = 8
	MaxBuildingLabelLen = 64
	MaxRoomNumberLen    = 16
	MinFloor            = 1
	MaxFloor            = 100
	MaxNoticeDays       = 365

	mysqlERDupEntry        = 1062
	mysqlERRowIsReferenced = 1451
)

type DormService struct {
	users     repository.UserRepository
	dorms     repository.DormRepository
	settings  repository.DormSettingsRepository
	buildings repository.BuildingRepository
	rooms     repository.RoomRepository
	tx        repository.TxManager
	access    authz.Access
}

func NewDormService(
	users repository.UserRepository,
	dorms repository.DormRepository,
	settings repository.DormSettingsRepository,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	tx repository.TxManager,
	access authz.Access,
) *DormService {
	return &DormService{
		users:     users,
		dorms:     dorms,
		settings:  settings,
		buildings: buildings,
		rooms:     rooms,
		tx:        tx,
		access:    access,
	}
}

type DormListResult struct {
	Dorms    []model.Dorm
	Total    int64
	Page     int
	PageSize int
}

func DefaultDormSettings(dormID uint) model.DormSettings {
	return model.DormSettings{
		DormID:          dormID,
		WaterPerUnit:    uint(model.BahtToSatang(20)),
		ElectricPerUnit: uint(model.BahtToSatang(5)),
		CommonFee:       uint(model.BahtToSatang(200)),
		LateFeePerDay:   uint(model.BahtToSatang(50)),
		PromptPayID:     "",
		PromptPayName:   "",
		NoticeDays:      30,
		ContractTerms:   "",
	}
}

func (s *DormService) ListDorms(ctx context.Context, actorID uint, page, pageSize int) (*DormListResult, error) {
	actor, err := s.requirePermission(ctx, actorID, authz.DormRead)
	if err != nil {
		return nil, err
	}

	page, pageSize = normalizePagination(page, pageSize)
	filter := repository.DormListFilter{
		Offset: (page - 1) * pageSize,
		Limit:  pageSize,
	}
	if !actor.Can(authz.DormScopeAll) {
		id := actorID
		filter.OwnerID = &id
	}

	dorms, total, err := s.dorms.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if dorms == nil {
		dorms = []model.Dorm{}
	}
	return &DormListResult{Dorms: dorms, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *DormService) GetDorm(ctx context.Context, actorID, dormID uint) (*model.Dorm, error) {
	_, dorm, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.DormRead)
	return dorm, err
}

type CreateDormInput struct {
	Name      string
	ShortName string
	OwnerID   *uint
}

func (s *DormService) CreateDorm(ctx context.Context, actorID uint, in CreateDormInput) (*model.Dorm, error) {
	actor, err := s.requirePermission(ctx, actorID, authz.DormCreate)
	if err != nil {
		return nil, err
	}

	name, err := normalizeDormName(in.Name)
	if err != nil {
		return nil, err
	}
	shortName, err := normalizeShortName(in.ShortName)
	if err != nil {
		return nil, err
	}

	ownerID := actor.UserID
	if actor.Can(authz.DormScopeAll) {
		if in.OwnerID == nil || *in.OwnerID == 0 {
			return nil, ErrOwnerRequired
		}
		owner, err := s.access.Actor(ctx, *in.OwnerID)
		if err != nil {
			return nil, err
		}
		if owner == nil || !owner.Active || !owner.Can(authz.DormRead) {
			return nil, ErrInvalidOwner
		}
		ownerID = owner.UserID
	}

	var created *model.Dorm
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		dorm := &model.Dorm{Name: name, ShortName: shortName, OwnerID: ownerID}
		if err := s.dorms.Create(ctx, dorm); err != nil {
			return err
		}
		settings := DefaultDormSettings(dorm.ID)
		if err := s.settings.Create(ctx, &settings); err != nil {
			return err
		}
		created = dorm
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

type UpdateDormInput struct {
	Name      *string
	ShortName *string
}

func (s *DormService) UpdateDorm(ctx context.Context, actorID, dormID uint, in UpdateDormInput) (*model.Dorm, error) {
	if in.Name == nil && in.ShortName == nil {
		return nil, ErrNoUpdates
	}
	_, dorm, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.DormUpdate)
	if err != nil {
		return nil, err
	}
	if in.Name != nil {
		name, err := normalizeDormName(*in.Name)
		if err != nil {
			return nil, err
		}
		dorm.Name = name
	}
	if in.ShortName != nil {
		shortName, err := normalizeShortName(*in.ShortName)
		if err != nil {
			return nil, err
		}
		dorm.ShortName = shortName
	}
	if err := s.dorms.Save(ctx, dorm); err != nil {
		return nil, err
	}
	return dorm, nil
}

func (s *DormService) GetSettings(ctx context.Context, actorID, dormID uint) (*model.DormSettings, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.DormRead); err != nil {
		return nil, err
	}
	settings, err := s.settings.FindByDormID(ctx, dormID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return nil, ErrSettingsNotFound
	}
	return settings, nil
}

type UpdateSettingsInput struct {
	WaterPerUnit    uint
	ElectricPerUnit uint
	CommonFee       uint
	LateFeePerDay   uint
	PromptPayID     string
	PromptPayName   string
	NoticeDays      uint
	ContractTerms   string
}

func (s *DormService) UpdateSettings(ctx context.Context, actorID, dormID uint, in UpdateSettingsInput) (*model.DormSettings, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.DormUpdate); err != nil {
		return nil, err
	}
	for _, amount := range []uint{in.WaterPerUnit, in.ElectricPerUnit, in.CommonFee, in.LateFeePerDay} {
		if err := validateMoney(amount); err != nil {
			return nil, err
		}
	}
	if in.NoticeDays > MaxNoticeDays {
		return nil, ErrInvalidNoticeDays
	}
	promptPayID := model.NormalizePromptPay(in.PromptPayID)
	if !model.IsValidPromptPay(promptPayID) {
		return nil, ErrInvalidPromptPay
	}
	promptPayName := strings.TrimSpace(in.PromptPayName)
	if promptPayName == "" || utf8.RuneCountInString(promptPayName) > MaxPromptPayNameLen {
		return nil, ErrInvalidPromptPayName
	}
	terms := strings.TrimSpace(in.ContractTerms)
	if utf8.RuneCountInString(terms) > MaxContractTermsLen {
		return nil, ErrInvalidContractTerms
	}

	settings, err := s.settings.FindByDormID(ctx, dormID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return nil, ErrSettingsNotFound
	}
	settings.WaterPerUnit = in.WaterPerUnit
	settings.ElectricPerUnit = in.ElectricPerUnit
	settings.CommonFee = in.CommonFee
	settings.LateFeePerDay = in.LateFeePerDay
	settings.PromptPayID = promptPayID
	settings.PromptPayName = promptPayName
	settings.NoticeDays = in.NoticeDays
	settings.ContractTerms = terms
	if err := s.settings.Save(ctx, settings); err != nil {
		return nil, err
	}
	return settings, nil
}

func (s *DormService) ListBuildings(ctx context.Context, actorID, dormID uint) ([]model.Building, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.PropertiesRead); err != nil {
		return nil, err
	}
	buildings, err := s.buildings.ListByDormID(ctx, dormID)
	if err != nil {
		return nil, err
	}
	if buildings == nil {
		buildings = []model.Building{}
	}
	return buildings, nil
}

type CreateBuildingInput struct {
	Code      string
	Label     string
	SortOrder int
}

func (s *DormService) CreateBuilding(ctx context.Context, actorID, dormID uint, in CreateBuildingInput) (*model.Building, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.PropertiesManage); err != nil {
		return nil, err
	}
	code, err := normalizeBuildingCode(in.Code)
	if err != nil {
		return nil, err
	}
	label, err := normalizeBuildingLabel(in.Label)
	if err != nil {
		return nil, err
	}
	existing, err := s.buildings.FindByDormIDAndCode(ctx, dormID, code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrBuildingCodeTaken
	}
	building := &model.Building{DormID: dormID, Code: code, Label: label, SortOrder: in.SortOrder}
	if err := s.buildings.Create(ctx, building); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrBuildingCodeTaken
		}
		return nil, err
	}
	return building, nil
}

type UpdateBuildingInput struct {
	Code      *string
	Label     *string
	SortOrder *int
}

func (s *DormService) UpdateBuilding(ctx context.Context, actorID, dormID, buildingID uint, in UpdateBuildingInput) (*model.Building, error) {
	if in.Code == nil && in.Label == nil && in.SortOrder == nil {
		return nil, ErrNoUpdates
	}
	building, err := s.requireBuildingInDorm(ctx, actorID, dormID, buildingID, authz.PropertiesManage)
	if err != nil {
		return nil, err
	}
	if in.Code != nil {
		code, err := normalizeBuildingCode(*in.Code)
		if err != nil {
			return nil, err
		}
		if code != building.Code {
			existing, err := s.buildings.FindByDormIDAndCode(ctx, dormID, code)
			if err != nil {
				return nil, err
			}
			if existing != nil && existing.ID != building.ID {
				return nil, ErrBuildingCodeTaken
			}
			building.Code = code
		}
	}
	if in.Label != nil {
		label, err := normalizeBuildingLabel(*in.Label)
		if err != nil {
			return nil, err
		}
		building.Label = label
	}
	if in.SortOrder != nil {
		building.SortOrder = *in.SortOrder
	}
	if err := s.buildings.Save(ctx, building); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrBuildingCodeTaken
		}
		return nil, err
	}
	return building, nil
}

func (s *DormService) DeleteBuilding(ctx context.Context, actorID, dormID, buildingID uint) error {
	building, err := s.requireBuildingInDorm(ctx, actorID, dormID, buildingID, authz.PropertiesManage)
	if err != nil {
		return err
	}
	count, err := s.rooms.CountByBuildingID(ctx, building.ID)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrBuildingHasRooms
	}
	if err := s.buildings.Delete(ctx, building.ID); err != nil {
		if isForeignKeyRestricted(err) {
			return ErrBuildingHasHistory
		}
		return err
	}
	return nil
}

type RoomListInput struct {
	BuildingID *uint
	Floor      *uint8
	Status     string
}

func (s *DormService) ListRooms(ctx context.Context, actorID, dormID uint, in RoomListInput) ([]model.Room, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.PropertiesRead); err != nil {
		return nil, err
	}
	if in.BuildingID != nil {
		if _, err := s.buildingInDorm(ctx, dormID, *in.BuildingID); err != nil {
			return nil, err
		}
	}
	status := strings.TrimSpace(in.Status)
	if status != "" && !model.IsValidRoomStatus(status) {
		return nil, ErrInvalidRoomStatus
	}
	rooms, err := s.rooms.List(ctx, repository.RoomListFilter{
		DormID:     &dormID,
		BuildingID: in.BuildingID,
		Floor:      in.Floor,
		Status:     status,
	})
	if err != nil {
		return nil, err
	}
	if rooms == nil {
		rooms = []model.Room{}
	}
	return rooms, nil
}

func (s *DormService) GetRoom(ctx context.Context, actorID, dormID, roomID uint) (*model.Room, error) {
	return s.requireRoomInDorm(ctx, actorID, dormID, roomID, authz.PropertiesRead)
}

type CreateRoomInput struct {
	BuildingID uint
	Number     string
	Floor      uint8
	Rent       uint
	Status     string
}

func (s *DormService) CreateRoom(ctx context.Context, actorID, dormID uint, in CreateRoomInput) (*model.Room, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.PropertiesManage); err != nil {
		return nil, err
	}
	building, err := s.buildingInDorm(ctx, dormID, in.BuildingID)
	if err != nil {
		return nil, err
	}
	number, err := normalizeRoomNumber(in.Number)
	if err != nil {
		return nil, err
	}
	if err := validateFloor(in.Floor); err != nil {
		return nil, err
	}
	if err := validateMoney(in.Rent); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = model.RoomStatusVacant
	}
	if err := validateAssignableStatus(status); err != nil {
		return nil, err
	}

	existing, err := s.rooms.FindByBuildingIDAndNumber(ctx, building.ID, number)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrRoomNumberTaken
	}

	room := &model.Room{
		BuildingID: building.ID,
		Number:     number,
		Floor:      in.Floor,
		Rent:       in.Rent,
		Status:     status,
		Building:   building,
	}
	if err := s.rooms.Create(ctx, room); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrRoomNumberTaken
		}
		return nil, err
	}
	return room, nil
}

type UpdateRoomInput struct {
	Number *string
	Floor  *uint8
	Rent   *uint
	Status *string
}

func (s *DormService) UpdateRoom(ctx context.Context, actorID, dormID, roomID uint, in UpdateRoomInput) (*model.Room, error) {
	if in.Number == nil && in.Floor == nil && in.Rent == nil && in.Status == nil {
		return nil, ErrNoUpdates
	}
	room, err := s.requireRoomInDorm(ctx, actorID, dormID, roomID, authz.PropertiesManage)
	if err != nil {
		return nil, err
	}
	if in.Number != nil {
		number, err := normalizeRoomNumber(*in.Number)
		if err != nil {
			return nil, err
		}
		if number != room.Number {
			existing, err := s.rooms.FindByBuildingIDAndNumber(ctx, room.BuildingID, number)
			if err != nil {
				return nil, err
			}
			if existing != nil && existing.ID != room.ID {
				return nil, ErrRoomNumberTaken
			}
			room.Number = number
		}
	}
	if in.Floor != nil {
		if err := validateFloor(*in.Floor); err != nil {
			return nil, err
		}
		room.Floor = *in.Floor
	}
	if in.Rent != nil {
		if err := validateMoney(*in.Rent); err != nil {
			return nil, err
		}
		room.Rent = *in.Rent
	}
	if in.Status != nil {
		if err := validateAssignableStatus(strings.TrimSpace(*in.Status)); err != nil {
			return nil, err
		}
		room.Status = strings.TrimSpace(*in.Status)
	}
	if err := s.rooms.Save(ctx, room); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrRoomNumberTaken
		}
		return nil, err
	}
	return room, nil
}

func (s *DormService) DeleteRoom(ctx context.Context, actorID, dormID, roomID uint) error {
	room, err := s.requireRoomInDorm(ctx, actorID, dormID, roomID, authz.PropertiesManage)
	if err != nil {
		return err
	}
	if room.Status != model.RoomStatusVacant {
		return ErrRoomNotVacant
	}
	if err := s.rooms.Delete(ctx, room.ID); err != nil {
		if isForeignKeyRestricted(err) {
			return ErrRoomHasHistory
		}
		return err
	}
	return nil
}

func (s *DormService) requirePermission(ctx context.Context, userID uint, permission string) (*authz.Actor, error) {
	actor, err := s.access.Actor(ctx, userID)
	if err != nil {
		return nil, err
	}
	if actor == nil {
		return nil, ErrUserNotFound
	}
	if !actor.Active {
		return nil, ErrAccountInactive
	}
	if !actor.Can(permission) {
		return nil, authz.ErrForbidden
	}
	return actor, nil
}

func (s *DormService) requireAccessibleDorm(ctx context.Context, actorID, dormID uint, permission string) (*authz.Actor, *model.Dorm, error) {
	actor, err := s.requirePermission(ctx, actorID, permission)
	if err != nil {
		return nil, nil, err
	}
	dorm, err := s.dorms.FindByID(ctx, dormID)
	if err != nil {
		return nil, nil, err
	}
	if dorm == nil || !authz.CanAccessDorm(*actor, dorm.OwnerID) {
		return nil, nil, ErrDormNotFound
	}
	return actor, dorm, nil
}

func (s *DormService) requireBuildingInDorm(ctx context.Context, actorID, dormID, buildingID uint, permission string) (*model.Building, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, permission); err != nil {
		return nil, err
	}
	return s.buildingInDorm(ctx, dormID, buildingID)
}

func (s *DormService) buildingInDorm(ctx context.Context, dormID, buildingID uint) (*model.Building, error) {
	building, err := s.buildings.FindByID(ctx, buildingID)
	if err != nil {
		return nil, err
	}
	if building == nil || building.DormID != dormID {
		return nil, ErrBuildingNotFound
	}
	return building, nil
}

func (s *DormService) requireRoomInDorm(ctx context.Context, actorID, dormID, roomID uint, permission string) (*model.Room, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, permission); err != nil {
		return nil, err
	}
	room, err := s.rooms.FindByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	building := room.Building
	if building == nil {
		building, err = s.buildings.FindByID(ctx, room.BuildingID)
		if err != nil {
			return nil, err
		}
		room.Building = building
	}
	if building == nil || building.DormID != dormID {
		return nil, ErrRoomNotFound
	}
	return room, nil
}

func normalizeDormName(value string) (string, error) {
	name := strings.TrimSpace(value)
	n := utf8.RuneCountInString(name)
	if n < MinDormNameLen || n > MaxDormNameLen {
		return "", ErrInvalidDormName
	}
	return name, nil
}

func normalizeShortName(value string) (string, error) {
	name := strings.TrimSpace(value)
	n := utf8.RuneCountInString(name)
	if n < MinShortNameLen || n > MaxShortNameLen {
		return "", ErrInvalidShortName
	}
	return name, nil
}

func normalizeBuildingCode(value string) (string, error) {
	code := strings.TrimSpace(value)
	n := utf8.RuneCountInString(code)
	if n < 1 || n > MaxBuildingCodeLen {
		return "", ErrInvalidBuildingCode
	}
	return code, nil
}

func normalizeBuildingLabel(value string) (string, error) {
	label := strings.TrimSpace(value)
	n := utf8.RuneCountInString(label)
	if n < 1 || n > MaxBuildingLabelLen {
		return "", ErrInvalidBuildingLabel
	}
	return label, nil
}

func normalizeRoomNumber(value string) (string, error) {
	number := strings.TrimSpace(value)
	n := utf8.RuneCountInString(number)
	if n < 1 || n > MaxRoomNumberLen {
		return "", ErrInvalidRoomNumber
	}
	return number, nil
}

func validateFloor(floor uint8) error {
	if floor < MinFloor || floor > MaxFloor {
		return ErrInvalidFloor
	}
	return nil
}

func validateMoney(amount uint) error {
	if amount > MaxMoneySatang {
		return ErrInvalidMoney
	}
	return nil
}

func validateAssignableStatus(status string) error {
	if !model.IsValidRoomStatus(status) {
		return ErrInvalidRoomStatus
	}
	if status == model.RoomStatusOccupied {
		return ErrOccupiedNotAssignable
	}
	return nil
}

func isDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlERDupEntry
}

func isForeignKeyRestricted(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlERRowIsReferenced
}
