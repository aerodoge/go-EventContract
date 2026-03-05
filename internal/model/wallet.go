package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type UserBalanceLog struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	ChainID       int             `json:"chain_id" gorm:"default:0"`
	TokenSymbol   string          `json:"token_symbol" gorm:"size:100"`
	TradeType     int             `json:"trade_type" gorm:"default:0"` // 0=income, 1=expense
	TradeItem     int             `json:"trade_item" gorm:"default:0"`
	Value         decimal.Decimal `json:"value"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	Title         string          `json:"title" gorm:"size:100"`
	Note          string          `json:"note" gorm:"size:255"`
	SourceID      *int64          `json:"source_id"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserReleaseFrozenBalanceLog struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	ChainID       int             `json:"chain_id" gorm:"default:0"`
	TokenSymbol   string          `json:"token_symbol" gorm:"size:100"`
	TradeType     int             `json:"trade_type" gorm:"default:0"` // 0=income, 1=expense
	TradeItem     int             `json:"trade_item" gorm:"default:0"`
	Value         decimal.Decimal `json:"value"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	Title         string          `json:"title" gorm:"size:100"`
	Note          string          `json:"note" gorm:"size:255"`
	SourceID      *int64          `json:"source_id"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserInsuranceWallet struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        *int64          `json:"user_id" gorm:"index"`
	Balance       decimal.Decimal `json:"balance" gorm:"default:0"`
	LockedBalance decimal.Decimal `json:"locked_balance" gorm:"default:0"`
	Switch        int             `json:"switch" gorm:"default:0"`       // 0=off, 1=on (AI prediction)
	EventSwitch   int             `json:"event_switch" gorm:"default:0"` // 0=off, 1=on (event contract)
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserInsuranceWalletLog struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	WalletType    int             `json:"wallet_type" gorm:"default:0"` // 0=balance, 1=locked
	TradeType     int             `json:"trade_type" gorm:"default:0"`  // 0=income, 1=expense
	TradeItem     int             `json:"trade_item" gorm:"default:0"`
	Value         decimal.Decimal `json:"value"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	Title         string          `json:"title" gorm:"size:100"`
	Note          string          `json:"note" gorm:"size:255"`
	SourceID      *int64          `json:"source_id"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type InsurancePool struct {
	ID        int64           `json:"id" gorm:"primaryKey"`
	Amount    decimal.Decimal `json:"amount" gorm:"default:0"`
	CreatedAt time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type InsurancePoolLog struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	TradeType     int             `json:"trade_type" gorm:"default:0"` // 0=income, 1=expense
	Value         decimal.Decimal `json:"value"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	Title         string          `json:"title" gorm:"size:100"`
	SourceID      *int64          `json:"source_id"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserPowerWallet struct {
	ID                  int64           `json:"id" gorm:"primaryKey"`
	UserID              *int64          `json:"user_id" gorm:"index"`
	Value               decimal.Decimal `json:"value" gorm:"default:0"`
	Level               int             `json:"level" gorm:"default:0"`
	LevelType           int             `json:"level_type" gorm:"default:0"` // 0=auto, 1=manual
	EffectiveStatus     int             `json:"effective_status" gorm:"default:0"` // 0=invalid, 1=valid
	TotalIncome         decimal.Decimal `json:"total_income" gorm:"default:0"`
	AccelerationQuota   decimal.Decimal `json:"acceleration_quota" gorm:"default:0"`
	CreatedAt           time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserPowerWalletLog struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	TradeType     int             `json:"trade_type" gorm:"default:0"` // 0=income, 1=expense
	TradeItem     int             `json:"trade_item" gorm:"default:0"`
	Value         decimal.Decimal `json:"value"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	Title         string          `json:"title" gorm:"size:100"`
	Note          string          `json:"note" gorm:"size:255"`
	SourceID      *int64          `json:"source_id"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserInvestment struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	Amount        decimal.Decimal `json:"amount" gorm:"default:0"`
	USDTQuantity  decimal.Decimal `json:"usdt_quantity" gorm:"default:0"`
	TokenQuantity decimal.Decimal `json:"token_quantity" gorm:"default:0"`
	PowerRatio    decimal.Decimal `json:"power_ratio" gorm:"default:0"`
	PowerValue    decimal.Decimal `json:"power_value" gorm:"default:0"`
	SourceType    int             `json:"source_type" gorm:"default:0"` // 0=contract, 1=insurance, 2=internal
	Hash          string          `json:"hash" gorm:"size:255"`
	Status        int             `json:"status" gorm:"default:0"` // 0=pending, 1=success, 2=failed
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}
