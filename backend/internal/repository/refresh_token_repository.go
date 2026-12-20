package repository

import (
	"context"
	"errors"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

type RefreshTokenStore interface {
	Create(ctx context.Context, token *model.RefreshToken) error
	FindValidByHash(ctx context.Context, hash string, now time.Time) (*model.RefreshToken, error)
	RevokeByID(ctx context.Context, id uint, at time.Time) error
	RevokeAllForUser(ctx context.Context, userID uint, at time.Time) error
	RevokeAllForUserExcept(ctx context.Context, userID uint, exceptHash string, at time.Time) error
}

type RefreshTokenRepository struct {
	db *gorm.DB
}

var _ RefreshTokenStore = (*RefreshTokenRepository)(nil)

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *model.RefreshToken) error {
	return dbFrom(ctx, r.db).Create(token).Error
}

func (r *RefreshTokenRepository) FindValidByHash(ctx context.Context, hash string, now time.Time) (*model.RefreshToken, error) {
	var token model.RefreshToken
	//	find the valid refresh token by the hash
	err := dbFrom(ctx, r.db).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hash, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

func (r *RefreshTokenRepository) RevokeByID(ctx context.Context, id uint, at time.Time) error {
	//	revoke the refresh token by the id
	return dbFrom(ctx, r.db).Model(&model.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", at).Error
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uint, at time.Time) error {
	//	revoke all refresh tokens for the user
	return dbFrom(ctx, r.db).Model(&model.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", at).Error
}

func (r *RefreshTokenRepository) RevokeAllForUserExcept(ctx context.Context, userID uint, exceptHash string, at time.Time) error {
	q := dbFrom(ctx, r.db).Model(&model.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID)
	if exceptHash != "" {
		q = q.Where("token_hash <> ?", exceptHash)
	}
	return q.Update("revoked_at", at).Error
}
