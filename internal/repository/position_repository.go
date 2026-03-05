package repository

import (
	"context"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type PositionRepository interface {
	CreatePosition(ctx context.Context, position *model.Position) error
	GetPositions(ctx context.Context, userID int64, status string) ([]*model.Position, error)
	GetPositionsWithFilter(ctx context.Context, userID int64, status string, posType *int, page, limit int) ([]*model.Position, int64, error)
	GetPositionByID(ctx context.Context, id int64) (*model.Position, error)
	GetPositionsBySettlementTime(ctx context.Context, before time.Time) ([]*model.Position, error)
	UpdatePosition(ctx context.Context, position *model.Position) error
	// UpdatePositionTx 在外部事务中更新（用于结算等需要原子性的场景）
	UpdatePositionTx(ctx context.Context, tx *gorm.DB, position *model.Position) error
	DeletePosition(ctx context.Context, id int64) error
}

type PositionRepositoryImpl struct {
	db *gorm.DB
}

func NewPositionRepository(db *gorm.DB) PositionRepository {
	return &PositionRepositoryImpl{db: db}
}

func (r *PositionRepositoryImpl) CreatePosition(ctx context.Context, position *model.Position) error {
	return r.db.WithContext(ctx).Create(position).Error
}

func (r *PositionRepositoryImpl) GetPositions(ctx context.Context, userID int64, status string) ([]*model.Position, error) {
	var positions []*model.Position
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&positions).Error; err != nil {
		return nil, err
	}
	return positions, nil
}

func (r *PositionRepositoryImpl) GetPositionsWithFilter(ctx context.Context, userID int64, status string, posType *int, page, limit int) ([]*model.Position, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&model.Position{}).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if posType != nil {
		query = query.Where("type = ?", *posType)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var positions []*model.Position
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&positions).Error; err != nil {
		return nil, 0, err
	}

	return positions, total, nil
}

func (r *PositionRepositoryImpl) GetPositionByID(ctx context.Context, id int64) (*model.Position, error) {
	var position model.Position
	if err := r.db.WithContext(ctx).First(&position, id).Error; err != nil {
		return nil, err
	}
	return &position, nil
}

func (r *PositionRepositoryImpl) UpdatePosition(ctx context.Context, position *model.Position) error {
	return r.db.WithContext(ctx).Save(position).Error
}

func (r *PositionRepositoryImpl) UpdatePositionTx(ctx context.Context, tx *gorm.DB, position *model.Position) error {
	return tx.WithContext(ctx).Save(position).Error
}

func (r *PositionRepositoryImpl) GetPositionsBySettlementTime(ctx context.Context, before time.Time) ([]*model.Position, error) {
	var positions []*model.Position
	if err := r.db.WithContext(ctx).
		Where("settlement_time <= ? AND status = ?", before, "ACTIVE").
		Find(&positions).Error; err != nil {
		return nil, err
	}
	return positions, nil
}

func (r *PositionRepositoryImpl) DeletePosition(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.Position{}, id).Error
}
