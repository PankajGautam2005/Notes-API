package repository

import (
	"context"
	"time"

	"notes-api/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *model.RefreshToken) error

	// Consume revokes a usable token and returns it. It returns ErrNotFound
	// if the token is unknown, expired or already revoked.
	Consume(ctx context.Context, tokenHash string) (*model.RefreshToken, error)

	// Revoke is not an error for an unknown or already revoked token.
	Revoke(ctx context.Context, tokenHash string) error
}

type GormRefreshTokenRepository struct {
	db *gorm.DB
}

func NewGormRefreshTokenRepository(db *gorm.DB) *GormRefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}

func (r *GormRefreshTokenRepository) Create(
	ctx context.Context,
	token *model.RefreshToken,
) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *GormRefreshTokenRepository) Consume(
	ctx context.Context,
	tokenHash string,
) (*model.RefreshToken, error) {
	var token model.RefreshToken

	now := time.Now()

	// One UPDATE both checks and revokes, so two requests using the same
	// token at once cannot both succeed.
	result := r.db.WithContext(ctx).
		Model(&token).
		Clauses(clause.Returning{}).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, now).
		Update("revoked_at", now)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}

	return &token, nil
}

func (r *GormRefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenHash string,
) error {
	return r.db.WithContext(ctx).
		Model(&model.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", time.Now()).Error
}

var _ RefreshTokenRepository = (*GormRefreshTokenRepository)(nil)
