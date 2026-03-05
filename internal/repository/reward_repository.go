package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type RewardRepository interface {
	CreateReward(ctx context.Context, reward *model.Reward) error
	GetRewardsByReferrerID(ctx context.Context, referrerID int64, limit int) ([]*model.Reward, error)
}

type rewardRepository struct {
	db *gorm.DB
}

func NewRewardRepository(db *gorm.DB) RewardRepository {
	return &rewardRepository{db: db}
}

func (r *rewardRepository) CreateReward(ctx context.Context, reward *model.Reward) error {
	return r.db.WithContext(ctx).Create(reward).Error
}

func (r *rewardRepository) GetRewardsByReferrerID(ctx context.Context, referrerID int64, limit int) ([]*model.Reward, error) {
	var rewards []*model.Reward
	query := r.db.WithContext(ctx).Where("referrer_id = ?", referrerID).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&rewards).Error; err != nil {
		return nil, err
	}
	return rewards, nil
}
