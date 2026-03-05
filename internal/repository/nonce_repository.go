package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NonceRepository interface {
	Upsert(ctx context.Context, nonce *model.UserLoginNonce) error
	Get(ctx context.Context, walletAddress string) (*model.UserLoginNonce, error)
	Delete(ctx context.Context, walletAddress string) error
}

type nonceRepository struct {
	db *gorm.DB
}

func NewNonceRepository(db *gorm.DB) NonceRepository {
	return &nonceRepository{db: db}
}

func (r *nonceRepository) Upsert(ctx context.Context, nonce *model.UserLoginNonce) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "wallet_address"}},
			DoUpdates: clause.AssignmentColumns([]string{"nonce", "expires_at"}),
		}).
		Create(nonce).Error
}

func (r *nonceRepository) Get(ctx context.Context, walletAddress string) (*model.UserLoginNonce, error) {
	var nonce model.UserLoginNonce
	if err := r.db.WithContext(ctx).Where("wallet_address = ?", walletAddress).First(&nonce).Error; err != nil {
		return nil, err
	}
	return &nonce, nil
}

func (r *nonceRepository) Delete(ctx context.Context, walletAddress string) error {
	return r.db.WithContext(ctx).Where("wallet_address = ?", walletAddress).Delete(&model.UserLoginNonce{}).Error
}
