package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type SlippageRepository interface {
	// ListByTokenSymbol 返回指定代币的所有滑点配置，按 level 升序
	ListByTokenSymbol(ctx context.Context, tokenSymbol string, positionType int) ([]*model.SlippageConfig, error)
}

type slippageRepository struct {
	db *gorm.DB
}

func NewSlippageRepository(db *gorm.DB) SlippageRepository {
	return &slippageRepository{db: db}
}

func (r *slippageRepository) ListByTokenSymbol(ctx context.Context, tokenSymbol string, positionType int) ([]*model.SlippageConfig, error) {
	var configs []*model.SlippageConfig
	err := r.db.WithContext(ctx).
		Where("token_symbol = ? AND type = ?", tokenSymbol, positionType).
		Order("level ASC").
		Find(&configs).Error
	return configs, err
}
