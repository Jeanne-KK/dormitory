package repository

import (
	"context"
	"errors"

	"backend/internal/model"

	"gorm.io/gorm"
)

type DormListFilter struct {
	OwnerID *uint
	Offset  int
	Limit   int
}

type DormRepository interface {
	Create(ctx context.Context, dorm *model.Dorm) error
	FindByID(ctx context.Context, id uint) (*model.Dorm, error)
	FindByOwnerIDAndName(ctx context.Context, ownerID uint, name string) (*model.Dorm, error)
	List(ctx context.Context, filter DormListFilter) ([]model.Dorm, int64, error)
	Save(ctx context.Context, dorm *model.Dorm) error
}

type dormRepo struct {
	db *gorm.DB
}

func NewDormRepository(db *gorm.DB) DormRepository {
	return &dormRepo{db: db}
}

func (r *dormRepo) Create(ctx context.Context, dorm *model.Dorm) error {
	return dbFrom(ctx, r.db).Create(dorm).Error
}

func (r *dormRepo) FindByID(ctx context.Context, id uint) (*model.Dorm, error) {
	var dorm model.Dorm
	err := dbFrom(ctx, r.db).First(&dorm, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dorm, nil
}

func (r *dormRepo) FindByOwnerIDAndName(ctx context.Context, ownerID uint, name string) (*model.Dorm, error) {
	var dorm model.Dorm
	err := dbFrom(ctx, r.db).Where("owner_id = ? AND name = ?", ownerID, name).First(&dorm).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dorm, nil
}

func (r *dormRepo) List(ctx context.Context, filter DormListFilter) ([]model.Dorm, int64, error) {
	q := dbFrom(ctx, r.db).Model(&model.Dorm{})
	if filter.OwnerID != nil {
		q = q.Where("owner_id = ?", *filter.OwnerID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		q = q.Offset(filter.Offset).Limit(filter.Limit)
	}
	var dorms []model.Dorm
	if err := q.Order("id ASC").Find(&dorms).Error; err != nil {
		return nil, 0, err
	}
	return dorms, total, nil
}

func (r *dormRepo) Save(ctx context.Context, dorm *model.Dorm) error {
	return dbFrom(ctx, r.db).Save(dorm).Error
}

type DormSettingsRepository interface {
	FindByDormID(ctx context.Context, dormID uint) (*model.DormSettings, error)
	Create(ctx context.Context, settings *model.DormSettings) error
	Save(ctx context.Context, settings *model.DormSettings) error
}

type dormSettingsRepo struct {
	db *gorm.DB
}

func NewDormSettingsRepository(db *gorm.DB) DormSettingsRepository {
	return &dormSettingsRepo{db: db}
}

func (r *dormSettingsRepo) FindByDormID(ctx context.Context, dormID uint) (*model.DormSettings, error) {
	var settings model.DormSettings
	err := dbFrom(ctx, r.db).First(&settings, dormID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &settings, nil
}

func (r *dormSettingsRepo) Create(ctx context.Context, settings *model.DormSettings) error {
	return dbFrom(ctx, r.db).Create(settings).Error
}

func (r *dormSettingsRepo) Save(ctx context.Context, settings *model.DormSettings) error {
	return dbFrom(ctx, r.db).Save(settings).Error
}

type BuildingRepository interface {
	Create(ctx context.Context, building *model.Building) error
	FindByID(ctx context.Context, id uint) (*model.Building, error)
	FindByDormIDAndCode(ctx context.Context, dormID uint, code string) (*model.Building, error)
	ListByDormID(ctx context.Context, dormID uint) ([]model.Building, error)
	Save(ctx context.Context, building *model.Building) error
	Delete(ctx context.Context, id uint) error
}

type buildingRepo struct {
	db *gorm.DB
}

func NewBuildingRepository(db *gorm.DB) BuildingRepository {
	return &buildingRepo{db: db}
}

func (r *buildingRepo) Create(ctx context.Context, building *model.Building) error {
	return dbFrom(ctx, r.db).Create(building).Error
}

func (r *buildingRepo) FindByID(ctx context.Context, id uint) (*model.Building, error) {
	var building model.Building
	err := dbFrom(ctx, r.db).First(&building, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &building, nil
}

func (r *buildingRepo) FindByDormIDAndCode(ctx context.Context, dormID uint, code string) (*model.Building, error) {
	var building model.Building
	err := dbFrom(ctx, r.db).Where("dorm_id = ? AND code = ?", dormID, code).First(&building).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &building, nil
}

func (r *buildingRepo) ListByDormID(ctx context.Context, dormID uint) ([]model.Building, error) {
	var buildings []model.Building
	err := dbFrom(ctx, r.db).Where("dorm_id = ?", dormID).Order("sort_order ASC, id ASC").Find(&buildings).Error
	if err != nil {
		return nil, err
	}
	return buildings, nil
}

func (r *buildingRepo) Save(ctx context.Context, building *model.Building) error {
	return dbFrom(ctx, r.db).Save(building).Error
}

func (r *buildingRepo) Delete(ctx context.Context, id uint) error {
	return dbFrom(ctx, r.db).Delete(&model.Building{}, id).Error
}

type RoomListFilter struct {
	DormID     *uint
	BuildingID *uint
	Floor      *uint8
	Status     string
}

type RoomRepository interface {
	Create(ctx context.Context, room *model.Room) error
	FindByID(ctx context.Context, id uint) (*model.Room, error)
	FindByBuildingIDAndNumber(ctx context.Context, buildingID uint, number string) (*model.Room, error)
	List(ctx context.Context, filter RoomListFilter) ([]model.Room, error)
	Save(ctx context.Context, room *model.Room) error
	Delete(ctx context.Context, id uint) error
	CountByBuildingID(ctx context.Context, buildingID uint) (int64, error)
}

type roomRepo struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) RoomRepository {
	return &roomRepo{db: db}
}

func (r *roomRepo) Create(ctx context.Context, room *model.Room) error {
	return dbFrom(ctx, r.db).Create(room).Error
}

func (r *roomRepo) FindByID(ctx context.Context, id uint) (*model.Room, error) {
	var room model.Room
	err := dbFrom(ctx, r.db).Preload("Building").First(&room, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}

func (r *roomRepo) FindByBuildingIDAndNumber(ctx context.Context, buildingID uint, number string) (*model.Room, error) {
	var room model.Room
	err := dbFrom(ctx, r.db).Where("building_id = ? AND number = ?", buildingID, number).First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}

func (r *roomRepo) List(ctx context.Context, filter RoomListFilter) ([]model.Room, error) {
	q := dbFrom(ctx, r.db).Model(&model.Room{})
	if filter.DormID != nil {
		q = q.Joins("JOIN buildings ON buildings.id = rooms.building_id").
			Where("buildings.dorm_id = ?", *filter.DormID)
	}
	if filter.BuildingID != nil {
		q = q.Where("rooms.building_id = ?", *filter.BuildingID)
	}
	if filter.Floor != nil {
		q = q.Where("rooms.floor = ?", *filter.Floor)
	}
	if filter.Status != "" {
		q = q.Where("rooms.status = ?", filter.Status)
	}

	var rooms []model.Room
	if err := q.Preload("Building").Order("rooms.building_id ASC, rooms.number ASC").Find(&rooms).Error; err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *roomRepo) Save(ctx context.Context, room *model.Room) error {
	return dbFrom(ctx, r.db).Save(room).Error
}

func (r *roomRepo) Delete(ctx context.Context, id uint) error {
	return dbFrom(ctx, r.db).Delete(&model.Room{}, id).Error
}

func (r *roomRepo) CountByBuildingID(ctx context.Context, buildingID uint) (int64, error) {
	var count int64
	err := dbFrom(ctx, r.db).Model(&model.Room{}).Where("building_id = ?", buildingID).Count(&count).Error
	return count, err
}
