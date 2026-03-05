package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type User struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	WalletAddress string          `json:"wallet_address" gorm:"unique;not null;index"`
	UserLevel     int             `json:"user_level" gorm:"default:0;index"`
	UserLevelType int             `json:"user_level_type" gorm:"default:0"`
	Balance       decimal.Decimal `json:"balance" gorm:"default:0"`
	ReferrerID    *int64          `json:"referrer_id" gorm:"index"`
	ReferrerCode  string          `json:"referrer_code" gorm:"unique;index"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
	Balances      []UserBalance   `json:"balances" gorm:"foreignKey:UserID"`
	Positions     []Position      `json:"positions" gorm:"foreignKey:UserID"`
	Referrals     []User          `json:"referrals" gorm:"foreignKey:ReferrerID"`
}

type UserBalance struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	ChainID       int             `json:"chain_id" gorm:"index"`
	TokenSymbol   string          `json:"token_symbol" gorm:"index"`
	TokenAddress  string          `json:"token_address"`
	Balance       decimal.Decimal `json:"balance"`
	FrozenBalance decimal.Decimal `json:"frozen_balance"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type Position struct {
	ID              int64            `json:"id" gorm:"primaryKey"`
	UserID          int64            `json:"user_id" gorm:"index"`
	Symbol          string           `json:"symbol" gorm:"index"`
	Direction       string           `json:"direction" gorm:"size:10"`
	OpenPrice       decimal.Decimal  `json:"open_price"`
	ClosePrice      *decimal.Decimal `json:"close_price"`
	Amount          decimal.Decimal  `json:"amount"`
	TokenSymbol     string           `json:"token_symbol" gorm:"default:'TAKER'"`
	Timeframe       string           `json:"timeframe" gorm:"size:5"`
	Status          string           `json:"status" gorm:"default:'ACTIVE'"`
	Type            int              `json:"type" gorm:"default:0"`
	AIPredictionRef string           `json:"ai_prediction_ref"`
	SettlementTime  time.Time        `json:"settlement_time"`
	SettledAt       *time.Time       `json:"settled_at"`
	ProfitLoss      *decimal.Decimal `json:"profit_loss"`
	CreatedAt       time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
}

type PriceSnapshot struct {
	ID         int64           `json:"id" gorm:"primaryKey"`
	Symbol     string          `json:"symbol"`
	Price      decimal.Decimal `json:"price"`
	Source     string          `json:"source"`
	PositionID *int64          `json:"position_id"`
	Timestamp  time.Time       `json:"timestamp"`
	CreatedAt  time.Time       `json:"created_at" gorm:"autoCreateTime"`
}

type PriceTarget struct {
	ID          int64           `json:"id" gorm:"primaryKey"`
	Symbol      string          `json:"symbol" gorm:"index"`
	TargetTime  time.Time       `json:"target_time"`
	TargetPrice decimal.Decimal `json:"target_price"`
	IsActive    bool            `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}
