package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

type UserListFilter struct {
	Query    string
	Role     string
	IsActive *bool
	Offset   int
	Limit    int
}

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	List(ctx context.Context, filter UserListFilter) ([]model.User, int64, error)
	Save(ctx context.Context, user *model.User) error
	UpdatePassword(ctx context.Context, id uint, hash string) error
	SetActive(ctx context.Context, id uint, active bool) error
	UpdateLastLoginAt(ctx context.Context, id uint, at time.Time) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	return dbFrom(ctx, r.db).Create(user).Error
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := dbFrom(ctx, r.db).Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) FindByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := dbFrom(ctx, r.db).First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := dbFrom(ctx, r.db).Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

func (r *userRepo) List(ctx context.Context, filter UserListFilter) ([]model.User, int64, error) {
	q := dbFrom(ctx, r.db).Model(&model.User{})
	if query := strings.TrimSpace(filter.Query); query != "" {
		pattern := likeContains(query)
		q = q.Where("name LIKE ? OR email LIKE ?", pattern, pattern)
	}
	if filter.Role != "" {
		// Role filters match any assigned RBAC role, not the transitional
		// single-role mirror column.
		q = q.Where("EXISTS (SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = users.id AND r.role_key = ?)", filter.Role)
	}
	if filter.IsActive != nil {
		q = q.Where("is_active = ?", *filter.IsActive)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []model.User
	err := q.Order("id ASC").Offset(filter.Offset).Limit(filter.Limit).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *userRepo) Save(ctx context.Context, user *model.User) error {
	return dbFrom(ctx, r.db).Save(user).Error
}

func (r *userRepo) UpdatePassword(ctx context.Context, id uint, hash string) error {
	return dbFrom(ctx, r.db).Model(&model.User{}).
		Where("id = ?", id).
		Update("password", hash).Error
}

func (r *userRepo) SetActive(ctx context.Context, id uint, active bool) error {
	return dbFrom(ctx, r.db).Model(&model.User{}).
		Where("id = ?", id).
		Update("is_active", active).Error
}

func (r *userRepo) UpdateLastLoginAt(ctx context.Context, id uint, at time.Time) error {
	return dbFrom(ctx, r.db).Model(&model.User{}).
		Where("id = ?", id).
		Update("last_login_at", at).Error
}

func likeContains(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(s) + "%"
}
