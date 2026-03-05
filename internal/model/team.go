package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Admin struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	WalletAddress string    `json:"wallet_address" gorm:"unique;not null;index"`
	Nonce         string    `json:"nonce" gorm:"size:64"`
	IsActive      bool      `json:"is_active" gorm:"default:true;index"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserStatistics struct {
	ID            int64           `json:"id" gorm:"primaryKey"`
	UserID        int64           `json:"user_id" gorm:"index"`
	DirectCount   int             `json:"direct_count" gorm:"default:0"`
	IndirectCount int             `json:"indirect_count" gorm:"default:0"`
	TeamCount     int             `json:"team_count" gorm:"default:0"`
	PersonalValue decimal.Decimal `json:"personal_value" gorm:"default:0"`
	TeamValue     decimal.Decimal `json:"team_value" gorm:"default:0"`
	CreatedAt     time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type TeamLevelParam struct {
	ID          int64           `json:"id" gorm:"primaryKey"`
	Level       int             `json:"level" gorm:"unique;index"`
	Requisite   string          `json:"requisite" gorm:"size:255"`
	RewardRatio decimal.Decimal `json:"reward_ratio" gorm:"type:numeric(5,2)"`
	CreatedAt   time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type TeamPath struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	UserID      int64     `json:"user_id" gorm:"uniqueIndex"`
	ParentID    int64     `json:"parent_id" gorm:"index"`
	AllParentID string    `json:"all_parent_id" gorm:"size:512"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type TeamRelation struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	UserID        int64     `json:"user_id" gorm:"index"`
	SubordinateID int64     `json:"subordinate_id" gorm:"index"`
	Level         int       `json:"level"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type DistributionHandleQueue struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	SourceID     int64     `json:"source_id" gorm:"index"`
	Type         int       `json:"type" gorm:"default:0"` // 0=register, 1=order
	HandleStatus int       `json:"handle_status" gorm:"default:0"` // 0=pending, 1=processed
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
