package service

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type InsuranceWalletService struct {
	db *gorm.DB
}

func NewInsuranceWalletService(db *gorm.DB) *InsuranceWalletService {
	return &InsuranceWalletService{db: db}
}

// GetOrCreate 获取或初始化用户保险钱包
func (s *InsuranceWalletService) GetOrCreate(ctx context.Context, userID int64) (*model.UserInsuranceWallet, error) {
	var wallet model.UserInsuranceWallet
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error
	if err == gorm.ErrRecordNotFound {
		wallet = model.UserInsuranceWallet{UserID: &userID}
		if err := s.db.WithContext(ctx).Create(&wallet).Error; err != nil {
			return nil, err
		}
		return &wallet, nil
	}
	return &wallet, err
}

// UpdateSwitch 更新保险钱包的开关状态
func (s *InsuranceWalletService) UpdateSwitch(ctx context.Context, userID int64, sw, eventSw *int) (*model.UserInsuranceWallet, error) {
	wallet, err := s.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if sw != nil {
		updates["switch"] = *sw
	}
	if eventSw != nil {
		updates["event_switch"] = *eventSw
	}

	if len(updates) > 0 {
		if err := s.db.WithContext(ctx).Model(wallet).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return s.GetOrCreate(ctx, userID)
}
