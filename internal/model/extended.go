package model

import (
	"math/big"
	"time"

	"github.com/shopspring/decimal"
)

type UserLoginNonce struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	WalletAddress string    `json:"wallet_address" gorm:"uniqueIndex;not null"`
	Nonce         string    `json:"nonce" gorm:"not null"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type AIPrediction struct {
	ID          int64           `json:"id" gorm:"primaryKey"`
	Symbol      string          `json:"symbol" gorm:"index"`
	Timeframe   string          `json:"timeframe"`
	Prediction  string          `json:"prediction"`
	Confidence  decimal.Decimal `json:"confidence"`
	ReferenceID string          `json:"reference_id"`
	CreatedAt   time.Time       `json:"created_at" gorm:"autoCreateTime"`
}

type BlockchainEvent struct {
	ID              int64     `json:"id" gorm:"primaryKey"`
	TransactionHash string    `json:"transaction_hash"`
	BlockNumber     uint64    `json:"block_number"`
	EventType       string    `json:"event_type"`
	Data            string    `json:"data"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type TransactionReceipt struct {
	TransactionHash string   `json:"transaction_hash"`
	Status          uint64   `json:"status"`
	BlockNumber     *big.Int `json:"block_number"`
	GasUsed         uint64   `json:"gas_used"`
}

type ReferralNode struct {
	UserID        int64           `json:"user_id"`
	WalletAddress string          `json:"wallet_address"`
	UserLevel     int             `json:"user_level"`
	Balance       decimal.Decimal `json:"balance"`
	Children      []*ReferralNode `json:"children"`
}

type Reward struct {
	ID         int64           `json:"id" gorm:"primaryKey"`
	ReferrerID int64           `json:"referrer_id" gorm:"index"`
	ReferralID int64           `json:"referral_id" gorm:"index"`
	Amount     decimal.Decimal `json:"amount"`
	RewardType string          `json:"reward_type"`
	Status     string          `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
}

type Settlement struct {
	ID         int64           `json:"id" gorm:"primaryKey"`
	PositionID int64           `json:"position_id" gorm:"index"`
	UserID     int64           `json:"user_id" gorm:"index"`
	Amount     decimal.Decimal `json:"amount"`
	ProfitLoss decimal.Decimal `json:"profit_loss"`
	Status     string          `json:"status"`
	SettledAt  time.Time       `json:"settled_at"`
	CreatedAt  time.Time       `json:"created_at" gorm:"autoCreateTime"`
}
