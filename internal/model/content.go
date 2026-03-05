package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Message struct {
	ID                  int64     `json:"id" gorm:"primaryKey"`
	MessageCategoryID   int64     `json:"message_category_id" gorm:"index"`
	MessageCategoryName string    `json:"message_category_name" gorm:"size:255"`
	Title               string    `json:"title" gorm:"size:255"`
	CoverURL            string    `json:"cover_url" gorm:"size:500"`
	Content             string    `json:"content" gorm:"type:text"`
	Language            string    `json:"language" gorm:"size:10"`
	DeleteStatus        int       `json:"delete_status" gorm:"default:0"`
	CreatedAt           time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type MessageCategory struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:255"`
	Language  string    `json:"language" gorm:"size:10"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type DataDictionary struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	Name       string    `json:"name" gorm:"size:50"`
	Value      string    `json:"value" gorm:"type:text"`
	Comment    string    `json:"comment" gorm:"size:50"`
	ShowStatus int       `json:"show_status" gorm:"default:1"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UploadFile struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:255"`
	URL       string    `json:"url" gorm:"size:500"`
	Note      string    `json:"note" gorm:"size:500"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type SlippageConfig struct {
	ID                   int64           `json:"id" gorm:"primaryKey"`
	Type                 int             `json:"type" gorm:"default:0"` // 0=normal, 1=AI prediction
	Level                int             `json:"level" gorm:"default:0"`
	MinAmount            decimal.Decimal `json:"min_amount"`
	MaxAmount            *decimal.Decimal `json:"max_amount"`
	SlippageRatio        decimal.Decimal `json:"slippage_ratio" gorm:"type:numeric(20,10)"`
	AdditionalStepAmount *decimal.Decimal `json:"additional_step_amount"`
	AdditionalStepRatio  *decimal.Decimal `json:"additional_step_ratio" gorm:"type:numeric(20,10)"`
	TokenSymbol          string          `json:"token_symbol" gorm:"size:10;default:'TAKER'"`
	SymbolPattern        string          `json:"symbol_pattern" gorm:"size:100;default:'[\\s\\S]*'"`
	CreatedAt            time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt            time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type AIPredictionConfig struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	ConfigKey   string    `json:"config_key" gorm:"uniqueIndex;size:255"`
	ConfigValue string    `json:"config_value" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type AIPredictionPrivilegePurchase struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	UserID       int64           `json:"user_id" gorm:"index"`
	Amount       decimal.Decimal `json:"amount"`
	TokenSymbol  string          `json:"token_symbol" gorm:"size:20"`
	PurchaseTime time.Time       `json:"purchase_time"`
	Timezone     string          `json:"timezone" gorm:"size:50;default:'Asia/Shanghai'"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type AIPredictionAPICall struct {
	ID                  int64            `json:"id" gorm:"primaryKey"`
	UserID              *int64           `json:"user_id" gorm:"index"`
	Symbol              string           `json:"symbol" gorm:"size:50;index"`
	KlineData           string           `json:"kline_data" gorm:"type:jsonb"`
	APIResponse         string           `json:"api_response" gorm:"type:jsonb"`
	PredictionResult    string           `json:"prediction_result" gorm:"size:10"`
	BullishProbability  *decimal.Decimal `json:"bullish_probability" gorm:"type:numeric(10,8)"`
	BearishProbability  *decimal.Decimal `json:"bearish_probability" gorm:"type:numeric(10,8)"`
	Success             bool             `json:"success" gorm:"default:true"`
	ErrorMessage        string           `json:"error_message" gorm:"size:500"`
	PredictionKlineTime *time.Time       `json:"prediction_kline_time"`
	CreatedAt           time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
}

type PowerParams struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	StartAmount  decimal.Decimal `json:"start_amount" gorm:"type:numeric(15,2)"`
	EndAmount    decimal.Decimal `json:"end_amount" gorm:"type:numeric(15,2)"`
	Ratio        decimal.Decimal `json:"ratio" gorm:"type:numeric(15,2)"`
	DeleteStatus *int            `json:"delete_status" gorm:"default:0"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type PowerLevelParams struct {
	ID             int64           `json:"id" gorm:"primaryKey"`
	Level          int             `json:"level" gorm:"default:0"`
	RequisiteOne   string          `json:"requisite_one" gorm:"size:64"`
	RequisiteTwo   string          `json:"requisite_two" gorm:"size:64"`
	RequisiteThree string          `json:"requisite_three" gorm:"size:64"`
	RewardRatio    decimal.Decimal `json:"reward_ratio" gorm:"type:numeric(15,2)"`
	CreatedAt      time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

type PowerReleaseParams struct {
	ID           int64           `json:"id" gorm:"primaryKey"`
	StartAmount  decimal.Decimal `json:"start_amount" gorm:"type:numeric(15,2)"`
	EndAmount    decimal.Decimal `json:"end_amount" gorm:"type:numeric(15,2)"`
	Ratio        decimal.Decimal `json:"ratio" gorm:"type:numeric(15,2)"`
	DeleteStatus *int            `json:"delete_status" gorm:"default:0"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}
