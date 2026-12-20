package repository

import (
	"context"
	"errors"

	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MeterReadingRepository interface {
	Upsert(ctx context.Context, reading *model.MeterReading) error
	FindByRoomAndPeriod(ctx context.Context, roomID uint, period string) (*model.MeterReading, error)
	ListByDormAndPeriod(ctx context.Context, dormID uint, period string) ([]model.MeterReading, error)
	FindLatestBeforePeriod(ctx context.Context, roomID uint, period string) (*model.MeterReading, error)
}

type meterReadingRepo struct {
	db *gorm.DB
}

func NewMeterReadingRepository(db *gorm.DB) MeterReadingRepository {
	return &meterReadingRepo{db: db}
}

// Upsert inserts a reading or updates water/electric for the same
// (room_id, period). The caller re-reads the row when it needs the id and
// timestamps of the surviving row.
func (r *meterReadingRepo) Upsert(ctx context.Context, reading *model.MeterReading) error {
	return dbFrom(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "room_id"}, {Name: "period"}},
		DoUpdates: clause.AssignmentColumns([]string{"water", "electric", "updated_at"}),
	}).Create(reading).Error
}

func (r *meterReadingRepo) FindByRoomAndPeriod(ctx context.Context, roomID uint, period string) (*model.MeterReading, error) {
	var reading model.MeterReading
	err := dbFrom(ctx, r.db).
		Where("room_id = ? AND period = ?", roomID, period).
		First(&reading).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &reading, nil
}

func (r *meterReadingRepo) ListByDormAndPeriod(ctx context.Context, dormID uint, period string) ([]model.MeterReading, error) {
	var readings []model.MeterReading
	err := dbFrom(ctx, r.db).
		Joins("JOIN rooms ON rooms.id = meter_readings.room_id").
		Joins("JOIN buildings ON buildings.id = rooms.building_id").
		Where("buildings.dorm_id = ? AND meter_readings.period = ?", dormID, period).
		Order("meter_readings.room_id ASC").
		Find(&readings).Error
	if err != nil {
		return nil, err
	}
	return readings, nil
}

func (r *meterReadingRepo) FindLatestBeforePeriod(ctx context.Context, roomID uint, period string) (*model.MeterReading, error) {
	var reading model.MeterReading
	err := dbFrom(ctx, r.db).
		Where("room_id = ? AND period < ?", roomID, period).
		Order("period DESC").
		First(&reading).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &reading, nil
}

type BillListFilter struct {
	DormID     *uint
	Period     string
	Status     string
	RoomID     *uint
	ContractID *uint
	Offset     int
	Limit      int
}

type BillRepository interface {
	Create(ctx context.Context, bill *model.Bill) error
	FindByID(ctx context.Context, id uint) (*model.Bill, error)
	List(ctx context.Context, filter BillListFilter) ([]model.Bill, int64, error)
	FindByRoomAndPeriod(ctx context.Context, roomID uint, period string) (*model.Bill, error)
	FindByContractID(ctx context.Context, contractID uint, offset, limit int) ([]model.Bill, int64, error)
	Save(ctx context.Context, bill *model.Bill) error
}

type billRepo struct {
	db *gorm.DB
}

func NewBillRepository(db *gorm.DB) BillRepository {
	return &billRepo{db: db}
}

func (r *billRepo) Create(ctx context.Context, bill *model.Bill) error {
	return dbFrom(ctx, r.db).Create(bill).Error
}

func (r *billRepo) FindByID(ctx context.Context, id uint) (*model.Bill, error) {
	var bill model.Bill
	err := dbFrom(ctx, r.db).
		Preload("Room").
		Preload("Room.Building").
		Preload("Contract").
		First(&bill, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &bill, nil
}

func (r *billRepo) List(ctx context.Context, filter BillListFilter) ([]model.Bill, int64, error) {
	q := dbFrom(ctx, r.db).Model(&model.Bill{})
	if filter.DormID != nil {
		q = q.Where("dorm_id = ?", *filter.DormID)
	}
	if filter.Period != "" {
		q = q.Where("period = ?", filter.Period)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.RoomID != nil {
		q = q.Where("room_id = ?", *filter.RoomID)
	}
	if filter.ContractID != nil {
		q = q.Where("contract_id = ?", *filter.ContractID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		q = q.Offset(filter.Offset).Limit(filter.Limit)
	}
	var bills []model.Bill
	if err := q.
		Preload("Room").
		Preload("Room.Building").
		Preload("Contract").
		Order("period DESC, id DESC").
		Find(&bills).Error; err != nil {
		return nil, 0, err
	}
	return bills, total, nil
}

func (r *billRepo) FindByRoomAndPeriod(ctx context.Context, roomID uint, period string) (*model.Bill, error) {
	var bill model.Bill
	err := dbFrom(ctx, r.db).
		Where("room_id = ? AND period = ?", roomID, period).
		First(&bill).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &bill, nil
}

// FindByContractID lists the bills of one contract, newest period first,
// with the total count so the caller can page through them.
func (r *billRepo) FindByContractID(ctx context.Context, contractID uint, offset, limit int) ([]model.Bill, int64, error) {
	return r.List(ctx, BillListFilter{ContractID: &contractID, Offset: offset, Limit: limit})
}

func (r *billRepo) Save(ctx context.Context, bill *model.Bill) error {
	return dbFrom(ctx, r.db).Save(bill).Error
}

type SlipListFilter struct {
	DormID *uint
	Status string
	Offset int
	Limit  int
}

type SlipRepository interface {
	Create(ctx context.Context, slip *model.PaymentSlip) error
	FindByID(ctx context.Context, id uint) (*model.PaymentSlip, error)
	FindLatestByBillID(ctx context.Context, billID uint) (*model.PaymentSlip, error)
	List(ctx context.Context, filter SlipListFilter) ([]model.PaymentSlip, int64, error)
	Save(ctx context.Context, slip *model.PaymentSlip) error
}

type slipRepo struct {
	db *gorm.DB
}

func NewSlipRepository(db *gorm.DB) SlipRepository {
	return &slipRepo{db: db}
}

func (r *slipRepo) Create(ctx context.Context, slip *model.PaymentSlip) error {
	return dbFrom(ctx, r.db).Create(slip).Error
}

func (r *slipRepo) FindByID(ctx context.Context, id uint) (*model.PaymentSlip, error) {
	var slip model.PaymentSlip
	err := dbFrom(ctx, r.db).
		Preload("Bill").
		Preload("Bill.Room").
		Preload("Bill.Room.Building").
		Preload("Bill.Contract").
		First(&slip, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &slip, nil
}

func (r *slipRepo) FindLatestByBillID(ctx context.Context, billID uint) (*model.PaymentSlip, error) {
	var slip model.PaymentSlip
	err := dbFrom(ctx, r.db).
		Where("bill_id = ?", billID).
		Order("id DESC").
		First(&slip).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &slip, nil
}

func (r *slipRepo) List(ctx context.Context, filter SlipListFilter) ([]model.PaymentSlip, int64, error) {
	q := dbFrom(ctx, r.db).
		Model(&model.PaymentSlip{}).
		Joins("JOIN bills ON bills.id = payment_slips.bill_id")
	if filter.DormID != nil {
		q = q.Where("bills.dorm_id = ?", *filter.DormID)
	}
	if filter.Status != "" {
		q = q.Where("payment_slips.status = ?", filter.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		q = q.Offset(filter.Offset).Limit(filter.Limit)
	}
	var slips []model.PaymentSlip
	if err := q.
		Preload("Bill").
		Preload("Bill.Room").
		Preload("Bill.Room.Building").
		Preload("Bill.Contract").
		Order("payment_slips.id DESC").
		Find(&slips).Error; err != nil {
		return nil, 0, err
	}
	return slips, total, nil
}

func (r *slipRepo) Save(ctx context.Context, slip *model.PaymentSlip) error {
	return dbFrom(ctx, r.db).Save(slip).Error
}
