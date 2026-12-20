package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"
)

var (
	ErrContractNotFound          = errors.New("contract not found")
	ErrRoomHasActiveContract     = errors.New("room already has an active contract")
	ErrInvalidLinkEmail          = errors.New("email cannot be linked to a contract")
	ErrUserAlreadyLinked         = errors.New("user already has an active contract")
	ErrContractNotActive         = errors.New("contract is not active")
	ErrInvalidContractStatus     = errors.New("invalid contract status")
	ErrInvalidContractName       = errors.New("invalid contract name")
	ErrInvalidContractPhone      = errors.New("invalid contract phone")
	ErrInvalidContractDates      = errors.New("invalid contract dates")
	ErrInvalidContractDeposit    = errors.New("invalid contract deposit")
	ErrInvalidContractNationalID = errors.New("invalid contract national id")
)

const (
	MinContractNameLen  = 1
	MaxContractNameLen  = 255
	MinContractPhoneLen = 1
	MaxContractPhoneLen = 32
	NationalIDLen       = 13
	MaxEmailLen         = 255
)

type ContractService struct {
	users     repository.UserRepository
	dorms     repository.DormRepository
	settings  repository.DormSettingsRepository
	buildings repository.BuildingRepository
	rooms     repository.RoomRepository
	contracts repository.ContractRepository
	tx        repository.TxManager
	access    authz.Access
}

func NewContractService(
	users repository.UserRepository,
	dorms repository.DormRepository,
	settings repository.DormSettingsRepository,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	contracts repository.ContractRepository,
	tx repository.TxManager,
	access authz.Access,
) *ContractService {
	return &ContractService{
		users:     users,
		dorms:     dorms,
		settings:  settings,
		buildings: buildings,
		rooms:     rooms,
		contracts: contracts,
		tx:        tx,
		access:    access,
	}
}

type ContractListResult struct {
	Contracts []model.Contract
	Total     int64
	Page      int
	PageSize  int
}

type MyContractResult struct {
	Contract *model.Contract
	Dorm     *model.Dorm
	Settings *model.DormSettings
}

func (s *ContractService) ListContracts(ctx context.Context, actorID, dormID uint, status string, page, pageSize int) (*ContractListResult, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.ContractsRead); err != nil {
		return nil, err
	}

	status = strings.TrimSpace(status)
	if status != "" && !model.IsValidContractStatus(status) {
		return nil, ErrInvalidContractStatus
	}

	page, pageSize = normalizePagination(page, pageSize)
	contracts, total, err := s.contracts.List(ctx, repository.ContractListFilter{
		DormID: &dormID,
		Status: status,
		Offset: (page - 1) * pageSize,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, err
	}
	if contracts == nil {
		contracts = []model.Contract{}
	}
	return &ContractListResult{Contracts: contracts, Total: total, Page: page, PageSize: pageSize}, nil
}

type CreateContractInput struct {
	RoomID         uint
	Name           string
	Phone          string
	NationalID     *string
	EmergencyName  *string
	EmergencyPhone *string
	Deposit        uint
	StartDate      time.Time
	EndDate        time.Time
	Email          *string
}

func (s *ContractService) CreateContract(ctx context.Context, actorID, dormID uint, in CreateContractInput) (*model.Contract, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.ContractsManage); err != nil {
		return nil, err
	}

	name, err := normalizeContractName(in.Name)
	if err != nil {
		return nil, err
	}
	phone, err := normalizeContractPhone(in.Phone)
	if err != nil {
		return nil, err
	}
	if in.Deposit > MaxMoneySatang {
		return nil, ErrInvalidContractDeposit
	}
	if in.StartDate.IsZero() || in.EndDate.IsZero() || in.EndDate.Before(in.StartDate) {
		return nil, ErrInvalidContractDates
	}
	nationalID, err := normalizeNationalID(in.NationalID)
	if err != nil {
		return nil, err
	}
	email, err := normalizeLinkEmail(in.Email)
	if err != nil {
		return nil, err
	}

	room, err := s.roomInDorm(ctx, dormID, in.RoomID)
	if err != nil {
		return nil, err
	}
	if room.Status != model.RoomStatusVacant && room.Status != model.RoomStatusReserved {
		return nil, ErrRoomNotVacant
	}

	active, err := s.contracts.FindActiveByRoomID(ctx, room.ID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return nil, ErrRoomHasActiveContract
	}

	var linkedUser *model.User
	if email != "" {
		user, err := s.users.FindByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		if user == nil || !user.IsActive {
			return nil, ErrInvalidLinkEmail
		}
		linkedActor, err := s.access.Actor(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		if linkedActor == nil || !linkedActor.Active || authz.IsDormOperator(*linkedActor) {
			return nil, ErrInvalidLinkEmail
		}
		existing, err := s.contracts.FindActiveByUserID(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, ErrUserAlreadyLinked
		}
		linkedUser = user
	}

	contract := &model.Contract{
		DormID:         dormID,
		RoomID:         room.ID,
		Name:           name,
		Phone:          phone,
		NationalID:     nationalID,
		EmergencyName:  normalizeOptionalText(in.EmergencyName),
		EmergencyPhone: normalizeOptionalText(in.EmergencyPhone),
		Deposit:        in.Deposit,
		StartDate:      in.StartDate,
		EndDate:        in.EndDate,
		Status:         model.ContractStatusActive,
		Room:           room,
	}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if linkedUser != nil {
			userID := linkedUser.ID
			contract.UserID = &userID
		}
		if err := s.contracts.Create(ctx, contract); err != nil {
			if isDuplicateKey(err) {
				return ErrUserAlreadyLinked
			}
			return err
		}
		room.Status = model.RoomStatusOccupied
		if err := s.rooms.Save(ctx, room); err != nil {
			return err
		}
		if linkedUser != nil {
			if err := s.access.GrantRole(ctx, linkedUser.ID, authz.SystemRoleTenant); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return contract, nil
}

func (s *ContractService) GetContract(ctx context.Context, actorID, dormID, contractID uint) (*model.Contract, error) {
	return s.requireContractInDorm(ctx, actorID, dormID, contractID, authz.ContractsRead)
}

type UpdateContractInput struct {
	Name           *string
	Phone          *string
	NationalID     *string
	EmergencyName  *string
	EmergencyPhone *string
	EndDate        *time.Time
}

func (s *ContractService) UpdateContract(ctx context.Context, actorID, dormID, contractID uint, in UpdateContractInput) (*model.Contract, error) {
	if in.Name == nil && in.Phone == nil && in.NationalID == nil &&
		in.EmergencyName == nil && in.EmergencyPhone == nil && in.EndDate == nil {
		return nil, ErrNoUpdates
	}

	contract, err := s.requireContractInDorm(ctx, actorID, dormID, contractID, authz.ContractsManage)
	if err != nil {
		return nil, err
	}

	if in.Name != nil {
		name, err := normalizeContractName(*in.Name)
		if err != nil {
			return nil, err
		}
		contract.Name = name
	}
	if in.Phone != nil {
		phone, err := normalizeContractPhone(*in.Phone)
		if err != nil {
			return nil, err
		}
		contract.Phone = phone
	}
	if in.NationalID != nil {
		nationalID, err := normalizeNationalID(in.NationalID)
		if err != nil {
			return nil, err
		}
		contract.NationalID = nationalID
	}
	if in.EmergencyName != nil {
		contract.EmergencyName = normalizeOptionalText(in.EmergencyName)
	}
	if in.EmergencyPhone != nil {
		contract.EmergencyPhone = normalizeOptionalText(in.EmergencyPhone)
	}
	if in.EndDate != nil {
		if in.EndDate.Before(contract.StartDate) {
			return nil, ErrInvalidContractDates
		}
		contract.EndDate = *in.EndDate
	}

	if err := s.contracts.Save(ctx, contract); err != nil {
		return nil, err
	}
	return contract, nil
}

type EndContractInput struct {
	EndDate time.Time
	Note    string
}

func (s *ContractService) EndContract(ctx context.Context, actorID, dormID, contractID uint, in EndContractInput) (*model.Contract, error) {
	contract, err := s.requireContractInDorm(ctx, actorID, dormID, contractID, authz.ContractsManage)
	if err != nil {
		return nil, err
	}
	if contract.Status != model.ContractStatusActive {
		return nil, ErrContractNotActive
	}

	endDate := in.EndDate
	if endDate.IsZero() {
		endDate = today()
	}
	note := strings.TrimSpace(in.Note)

	now := time.Now()
	linkedUserID := contract.UserID
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		contract.Status = model.ContractStatusEnded
		contract.EndedAt = &now
		contract.EndDate = endDate
		if note == "" {
			contract.EndNote = nil
		} else {
			contract.EndNote = &note
		}
		// Clear the account link before saving: uq_contracts_user is a global
		// unique index, so keeping user_id on the ended row would permanently
		// block this account from being linked to a future contract.
		contract.UserID = nil
		if err := s.contracts.Save(ctx, contract); err != nil {
			return err
		}

		room, err := s.rooms.FindByID(ctx, contract.RoomID)
		if err != nil {
			return err
		}
		if room != nil {
			room.Status = model.RoomStatusVacant
			if err := s.rooms.Save(ctx, room); err != nil {
				return err
			}
			if contract.Room != nil {
				contract.Room.Status = model.RoomStatusVacant
			}
		}

		if linkedUserID != nil {
			actor, err := s.access.Actor(ctx, *linkedUserID)
			if err != nil {
				return err
			}
			if actor != nil && actor.HasRoleKey(authz.SystemRoleTenant) {
				if err := s.access.RevokeRole(ctx, *linkedUserID, authz.SystemRoleTenant); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return contract, nil
}

func (s *ContractService) MyContract(ctx context.Context, userID uint) (*MyContractResult, error) {
	actor, err := s.requirePermission(ctx, userID, authz.TenantContractRead)
	if err != nil {
		return nil, err
	}

	contract, err := s.contracts.FindActiveByUserID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if contract == nil {
		return nil, ErrContractNotFound
	}

	room, err := s.rooms.FindByID(ctx, contract.RoomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	if room.Building == nil {
		building, err := s.buildings.FindByID(ctx, room.BuildingID)
		if err != nil {
			return nil, err
		}
		room.Building = building
	}
	contract.Room = room

	dorm, err := s.dorms.FindByID(ctx, contract.DormID)
	if err != nil {
		return nil, err
	}
	if dorm == nil {
		return nil, ErrDormNotFound
	}

	settings, err := s.settings.FindByDormID(ctx, contract.DormID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		settings = &model.DormSettings{}
	}

	return &MyContractResult{Contract: contract, Dorm: dorm, Settings: settings}, nil
}

func (s *ContractService) requirePermission(ctx context.Context, userID uint, permission string) (*authz.Actor, error) {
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

func (s *ContractService) requireAccessibleDorm(ctx context.Context, actorID, dormID uint, permission string) (*authz.Actor, *model.Dorm, error) {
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

func (s *ContractService) requireContractInDorm(ctx context.Context, actorID, dormID, contractID uint, permission string) (*model.Contract, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, permission); err != nil {
		return nil, err
	}
	contract, err := s.contracts.FindByID(ctx, contractID)
	if err != nil {
		return nil, err
	}
	if contract == nil || contract.DormID != dormID {
		return nil, ErrContractNotFound
	}
	return contract, nil
}

func (s *ContractService) roomInDorm(ctx context.Context, dormID, roomID uint) (*model.Room, error) {
	room, err := s.rooms.FindByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	if room.Building == nil {
		building, err := s.buildings.FindByID(ctx, room.BuildingID)
		if err != nil {
			return nil, err
		}
		room.Building = building
	}
	if room.Building == nil || room.Building.DormID != dormID {
		return nil, ErrRoomNotFound
	}
	return room, nil
}

func today() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

func normalizeContractName(value string) (string, error) {
	name := strings.TrimSpace(value)
	n := utf8.RuneCountInString(name)
	if n < MinContractNameLen || n > MaxContractNameLen {
		return "", ErrInvalidContractName
	}
	return name, nil
}

func normalizeContractPhone(value string) (string, error) {
	phone := strings.TrimSpace(value)
	n := utf8.RuneCountInString(phone)
	if n < MinContractPhoneLen || n > MaxContractPhoneLen {
		return "", ErrInvalidContractPhone
	}
	return phone, nil
}

func normalizeNationalID(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	nationalID := strings.TrimSpace(*value)
	if nationalID == "" {
		return nil, nil
	}
	if len(nationalID) != NationalIDLen {
		return nil, ErrInvalidContractNationalID
	}
	for _, r := range nationalID {
		if r < '0' || r > '9' {
			return nil, ErrInvalidContractNationalID
		}
	}
	id := nationalID
	return &id, nil
}

func normalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}

func normalizeLinkEmail(value *string) (string, error) {
	if value == nil {
		return "", nil
	}
	email := strings.ToLower(strings.TrimSpace(*value))
	if email == "" {
		return "", nil
	}
	if !strings.Contains(email, "@") || utf8.RuneCountInString(email) > MaxEmailLen {
		return "", ErrInvalidLinkEmail
	}
	return email, nil
}
