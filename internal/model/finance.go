package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type CoinInfo struct {
	ID              int64     `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name" gorm:"size:64"`
	Symbol          string    `json:"symbol" gorm:"size:64;index"`
	IconURL         string    `json:"icon_url" gorm:"size:500"`
	Price           string    `json:"price" gorm:"size:64"`
	ChangePercent   string    `json:"change_percent" gorm:"size:64"`
	HighPrice       string    `json:"high_price" gorm:"size:64"`
	LowPrice        string    `json:"low_price" gorm:"size:64"`
	Volume          string    `json:"volume" gorm:"size:64"`
	QuoteVolume     string    `json:"quote_volume" gorm:"size:64"`
	Sort            *int      `json:"sort"`
	Type            *int      `json:"type"`            // 0=crypto, 1=forex, 2=commodity
	HotStatus       *int      `json:"hot_status"`      // 0=no, 1=yes
	NewStatus       *int      `json:"new_status"`      // 0=no, 1=yes
	DeleteStatus    *int      `json:"delete_status"`   // 0=not deleted, 1=deleted
	DecimalPrecision *int     `json:"decimal_precision"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type FinancingProduct struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	Name         string          `json:"name" gorm:"size:255"`
	Period       int             `json:"period" gorm:"default:0"` // days
	MinAmount    decimal.Decimal `json:"min_amount"`
	MaxAmount    decimal.Decimal `json:"max_amount"`
	IncomeRatio  decimal.Decimal `json:"income_ratio" gorm:"type:numeric(10,4)"`
	DeleteStatus int             `json:"delete_status" gorm:"default:0"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type MemberFinancing struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	UserID       int64           `json:"user_id" gorm:"index"`
	ProductID    int64           `json:"product_id"`
	Amount       decimal.Decimal `json:"amount"`
	Period       int             `json:"period" gorm:"default:0"` // days
	IncomeRatio  decimal.Decimal `json:"income_ratio" gorm:"type:numeric(10,4)"`
	OutputDay    int             `json:"output_day" gorm:"default:0"`
	OutputAmount decimal.Decimal `json:"output_amount"`
	Status       int             `json:"status"` // 0=ended, 1=in progress
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type FlashSwapRecord struct {
	ID          int64           `json:"id" gorm:"primaryKey"`
	UserID      int64           `json:"user_id" gorm:"index"`
	SwapType    *int            `json:"swap_type"` // 0=USDT→platform, 1=platform→USDT
	BeforeValue string          `json:"before_value" gorm:"size:255"`
	AfterValue  string          `json:"after_value" gorm:"size:255"`
	Poundage    decimal.Decimal `json:"poundage"`
	CreatedAt   time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type RechargeRecord struct {
	ID          int64           `json:"id" gorm:"primaryKey"`
	UserID      int64           `json:"user_id" gorm:"index"`
	FromAddress string          `json:"from_address" gorm:"size:255"`
	ToAddress   string          `json:"to_address" gorm:"size:255"`
	TokenSymbol string          `json:"token_symbol" gorm:"size:64"`
	Value       decimal.Decimal `json:"value"`
	Hash        string          `json:"hash" gorm:"size:255"`
	Status      int             `json:"status" gorm:"default:0"` // 0=pending, 1=success, 2=failed
	CreatedAt   time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type WithdrawRecord struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	UserID       int64           `json:"user_id" gorm:"index"`
	Address      string          `json:"address" gorm:"size:255"`
	TokenSymbol  string          `json:"token_symbol" gorm:"size:64"`
	Value        decimal.Decimal `json:"value"`
	Poundage     decimal.Decimal `json:"poundage"`
	ActualValue  decimal.Decimal `json:"actual_value"`
	Hash         string          `json:"hash" gorm:"size:255"`
	AuditStatus  *int            `json:"audit_status"`  // 0=pending, 1=approved, 2=rejected
	HashStatus   *int            `json:"hash_status"`   // 0=pending, 1=success, 2=failed
	FailedReason string          `json:"failed_reason" gorm:"size:255"`
	ArrivedTime  *time.Time      `json:"arrived_time"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}
