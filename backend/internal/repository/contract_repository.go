package repository

import (
	"context"
	"errors"

	"backend/internal/model"

	"gorm.io/gorm"
)

type ContractListFilter struct {
	DormID *uint
	Status string
	Offset int
	Limit  int
}

type ContractRepository interface {
	Create(ctx context.Context, contract *model.Contract) error
	FindByID(ctx context.Context, id uint) (*model.Contract, error)
	List(ctx context.Context, filter ContractListFilter) ([]model.Contract, int64, error)
	FindActiveByRoomID(ctx context.Context, roomID uint) (*model.Contract, error)
	FindActiveByUserID(ctx context.Context, userID uint) (*model.Contract, error)
	Save(ctx context.Context, contract *model.Contract) error
}

type contractRepo struct {
	db *gorm.DB
}

func NewContractRepository(db *gorm.DB) ContractRepository {
	return &contractRepo{db: db}
}

func (r *contractRepo) Create(ctx context.Context, contract *model.Contract) error {
	return dbFrom(ctx, r.db).Create(contract).Error
}

func (r *contractRepo) FindByID(ctx context.Context, id uint) (*model.Contract, error) {
	var contract model.Contract
	err := dbFrom(ctx, r.db).
		Preload("Room").
		Preload("Room.Building").
		First(&contract, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

func (r *contractRepo) List(ctx context.Context, filter ContractListFilter) ([]model.Contract, int64, error) {
	q := dbFrom(ctx, r.db).Model(&model.Contract{})
	if filter.DormID != nil {
		q = q.Where("dorm_id = ?", *filter.DormID)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		q = q.Offset(filter.Offset).Limit(filter.Limit)
	}
	var contracts []model.Contract
	if err := q.
		Preload("Room").
		Preload("Room.Building").
		Order("id ASC").
		Find(&contracts).Error; err != nil {
		return nil, 0, err
	}
	return contracts, total, nil
}

func (r *contractRepo) FindActiveByRoomID(ctx context.Context, roomID uint) (*model.Contract, error) {
	var contract model.Contract
	err := dbFrom(ctx, r.db).
		Where("room_id = ? AND status = ?", roomID, model.ContractStatusActive).
		First(&contract).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

func (r *contractRepo) FindActiveByUserID(ctx context.Context, userID uint) (*model.Contract, error) {
	var contract model.Contract
	err := dbFrom(ctx, r.db).
		Preload("Room").
		Preload("Room.Building").
		Where("user_id = ? AND status = ?", userID, model.ContractStatusActive).
		First(&contract).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

func (r *contractRepo) Save(ctx context.Context, contract *model.Contract) error {
	return dbFrom(ctx, r.db).Save(contract).Error
}
