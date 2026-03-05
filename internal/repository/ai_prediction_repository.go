package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type AIPredictionRepository interface {
	CreateAIPrediction(ctx context.Context, prediction *model.AIPrediction) error
	GetAIPredictionsBySymbol(ctx context.Context, symbol string, limit int) ([]*model.AIPrediction, error)
}

type aiPredictionRepository struct {
	db *gorm.DB
}

func NewAIPredictionRepository(db *gorm.DB) AIPredictionRepository {
	return &aiPredictionRepository{db: db}
}

func (r *aiPredictionRepository) CreateAIPrediction(ctx context.Context, prediction *model.AIPrediction) error {
	return r.db.WithContext(ctx).Create(prediction).Error
}

func (r *aiPredictionRepository) GetAIPredictionsBySymbol(ctx context.Context, symbol string, limit int) ([]*model.AIPrediction, error) {
	var predictions []*model.AIPrediction
	query := r.db.WithContext(ctx).Where("symbol = ?", symbol).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&predictions).Error; err != nil {
		return nil, err
	}
	return predictions, nil
}
