package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
)

var (
	ErrInvalidPeriod       = errors.New("invalid period")
	ErrMeterReversed       = errors.New("meter reading is lower than the previous reading")
	ErrInvalidBillStatus   = errors.New("invalid bill status")
	ErrInvalidSlipStatus   = errors.New("invalid slip status")
	ErrInvalidSlipAction   = errors.New("invalid slip review action")
	ErrInvalidRejectReason = errors.New("invalid reject reason")
	ErrInvalidFile         = errors.New("invalid slip file")
	ErrBillNotFound        = errors.New("bill not found")
	ErrSlipNotFound        = errors.New("slip not found")
	ErrSlipStatusConflict  = errors.New("slip status conflict")
	ErrBillStatusConflict  = errors.New("bill status conflict")
	ErrBillAlreadyPaid     = errors.New("bill already paid")
	ErrSlipAlreadyPending  = errors.New("a slip is already pending for this bill")
	ErrEmptyReadings       = errors.New("readings must not be empty")
	ErrTooManyReadings     = errors.New("too many readings")
	ErrEmptyRoomIDs        = errors.New("room_ids must not be empty")
	ErrTooManyRoomIDs      = errors.New("too many room ids")
	ErrRoomNotInDorm       = errors.New("room does not belong to this dorm")
)

const (
	// MaxMeterReadings and MaxIssueRoomIDs cap one bulk request so a single
	// call cannot lock hundreds of rows or scan the whole dorm.
	MaxMeterReadings   = 200
	MaxIssueRoomIDs    = 200
	MaxSlipFileSize    = 5 << 20 // 5 MB
	MaxSlipNameLen     = 255
	MaxRejectReasonLen = 255

	// Skip reasons reported by IssueBills.
	SkipReasonNoActiveContract = "no_active_contract"
	SkipReasonMeterNotRecorded = "meter_not_recorded"
	SkipReasonBillExists       = "bill_already_exists"
)

// BillingService covers the meter -> bill -> payment slip flow for owners
// and the read/submit flow for tenants. Methods are split across
// billing_meter.go, billing_bill.go, and billing_slip.go.
type BillingService struct {
	users     repository.UserRepository
	dorms     repository.DormRepository
	settings  repository.DormSettingsRepository
	buildings repository.BuildingRepository
	rooms     repository.RoomRepository
	contracts repository.ContractRepository
	meters    repository.MeterReadingRepository
	bills     repository.BillRepository
	slips     repository.SlipRepository
	tx        repository.TxManager
	store     storage.Store
	access    authz.Access
}

func NewBillingService(
	users repository.UserRepository,
	dorms repository.DormRepository,
	settings repository.DormSettingsRepository,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	contracts repository.ContractRepository,
	meters repository.MeterReadingRepository,
	bills repository.BillRepository,
	slips repository.SlipRepository,
	tx repository.TxManager,
	store storage.Store,
	access authz.Access,
) *BillingService {
	return &BillingService{
		users:     users,
		dorms:     dorms,
		settings:  settings,
		buildings: buildings,
		rooms:     rooms,
		contracts: contracts,
		meters:    meters,
		bills:     bills,
		slips:     slips,
		tx:        tx,
		store:     store,
		access:    access,
	}
}

func (s *BillingService) requirePermission(ctx context.Context, userID uint, permission string) (*authz.Actor, error) {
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

func (s *BillingService) requireAccessibleDorm(ctx context.Context, actorID, dormID uint, permission string) (*authz.Actor, *model.Dorm, error) {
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

// requireActiveContract resolves the caller's active contract for the
// tenant-side endpoints. Without one there is nothing to bill.
func (s *BillingService) requireActiveContract(ctx context.Context, userID uint, permission string) (*model.Contract, error) {
	actor, err := s.requirePermission(ctx, userID, permission)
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
	return contract, nil
}

// billingRoomInDorm resolves a room and requires it to belong to the dorm.
// Bulk meter/bill saves report a foreign or unknown room as a validation
// error instead of the 404 used by the single-resource lookups.
func (s *BillingService) billingRoomInDorm(ctx context.Context, dormID, roomID uint) (*model.Room, error) {
	room, err := s.rooms.FindByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotInDorm
	}
	if room.Building == nil {
		building, err := s.buildings.FindByID(ctx, room.BuildingID)
		if err != nil {
			return nil, err
		}
		room.Building = building
	}
	if room.Building == nil || room.Building.DormID != dormID {
		return nil, ErrRoomNotInDorm
	}
	return room, nil
}

func roomCode(room *model.Room) string {
	if room == nil {
		return ""
	}
	if room.Building != nil {
		return model.RoomDisplayCode(room.Building.Code, room.Number)
	}
	return room.Number
}

// validatePeriod accepts 'YYYY-MM' with a real month and returns the
// trimmed value. Lexicographic order on this format is chronological, which
// the repository relies on for "period <" comparisons.
func validatePeriod(value string) (string, error) {
	period := strings.TrimSpace(value)
	if len(period) != 7 || period[4] != '-' {
		return "", ErrInvalidPeriod
	}
	for i := 0; i < len(period); i++ {
		if i == 4 {
			continue
		}
		if period[i] < '0' || period[i] > '9' {
			return "", ErrInvalidPeriod
		}
	}
	month := int(period[5]-'0')*10 + int(period[6]-'0')
	if month < 1 || month > 12 {
		return "", ErrInvalidPeriod
	}
	return period, nil
}

// defaultDueDate is the 5th day of the month after the period:
// "2026-12" -> 2027-01-05.
func defaultDueDate(period string) time.Time {
	year := int(period[0]-'0')*1000 + int(period[1]-'0')*100 + int(period[2]-'0')*10 + int(period[3]-'0')
	month := time.Month(int(period[5]-'0')*10 + int(period[6]-'0'))
	return time.Date(year, month+1, 5, 0, 0, 0, 0, time.Local)
}

// dedupeIDs keeps the first occurrence of every id, preserving order.
func dedupeIDs(ids []uint) []uint {
	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
