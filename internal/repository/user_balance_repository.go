package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserBalanceRepository interface {
	GetOrCreateBalance(ctx context.Context, db *gorm.DB, userID int64, chainID int, tokenSymbol, tokenAddress string) (*model.UserBalance, error)
	FreezeBalance(ctx context.Context, db *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error
	UnfreezeBalance(ctx context.Context, db *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error
	AddBalance(ctx context.Context, db *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error
	DeductBalance(ctx context.Context, db *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error
	GetUserBalances(ctx context.Context, db *gorm.DB, userID int64) ([]*model.UserBalance, error)
}

type userBalanceRepository struct {
	db *gorm.DB
}

func NewUserBalanceRepository(db *gorm.DB) UserBalanceRepository {
	return &userBalanceRepository{db: db}
}

// GetOrCreateBalance 获取或创建余额记录（使用 FOR UPDATE 行锁）
func (r *userBalanceRepository) GetOrCreateBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol, tokenAddress string) (*model.UserBalance, error) {
	if tx == nil {
		tx = r.db
	}

	var balance model.UserBalance
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND chain_id = ? AND token_symbol = ?", userID, chainID, tokenSymbol).
		First(&balance).Error

	if err == gorm.ErrRecordNotFound {
		balance = model.UserBalance{
			UserID:        userID,
			ChainID:       chainID,
			TokenSymbol:   tokenSymbol,
			TokenAddress:  tokenAddress,
		}
		if err := tx.WithContext(ctx).Create(&balance).Error; err != nil {
			return nil, err
		}
		return &balance, nil
	}
	if err != nil {
		return nil, err
	}
	return &balance, nil
}

// FreezeBalance 冻结余额（available = balance - frozen_balance，检查可用余额是否足够）
func (r *userBalanceRepository) FreezeBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Exec(`
		UPDATE user_balances
		SET frozen_balance = frozen_balance + ?
		WHERE user_id = ? AND chain_id = ? AND token_symbol = ?
		  AND (balance - frozen_balance) >= ?
	`, amount, userID, chainID, tokenSymbol, amount).Error
}

// UnfreezeBalance 解冻余额
func (r *userBalanceRepository) UnfreezeBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Exec(`
		UPDATE user_balances
		SET frozen_balance = GREATEST(frozen_balance - ?, 0)
		WHERE user_id = ? AND chain_id = ? AND token_symbol = ?
	`, amount, userID, chainID, tokenSymbol).Error
}

// AddBalance 增加余额
func (r *userBalanceRepository) AddBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Exec(`
		UPDATE user_balances SET balance = balance + ?
		WHERE user_id = ? AND chain_id = ? AND token_symbol = ?
	`, amount, userID, chainID, tokenSymbol).Error
}

// DeductBalance 从可用余额扣除（同时减少冻结）
func (r *userBalanceRepository) DeductBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount interface{}) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Exec(`
		UPDATE user_balances
		SET balance = balance - ?,
		    frozen_balance = GREATEST(frozen_balance - ?, 0)
		WHERE user_id = ? AND chain_id = ? AND token_symbol = ?
		  AND frozen_balance >= ?
	`, amount, amount, userID, chainID, tokenSymbol, amount).Error
}

// GetUserBalances 获取用户所有余额记录
func (r *userBalanceRepository) GetUserBalances(ctx context.Context, db *gorm.DB, userID int64) ([]*model.UserBalance, error) {
	if db == nil {
		db = r.db
	}
	var balances []*model.UserBalance
	if err := db.WithContext(ctx).Where("user_id = ?", userID).Find(&balances).Error; err != nil {
		return nil, err
	}
	return balances, nil
}
