package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type PriceData struct {
	Symbol    string          `json:"symbol"`
	Price     decimal.Decimal `json:"price"`
	RealPrice decimal.Decimal `json:"real_price"`
	Source    string          `json:"source"`
	Timestamp time.Time       `json:"timestamp"`
	IsMixed   bool            `json:"is_mixed"`
}

type Kline struct {
	OpenTime     time.Time       `json:"open_time"`
	Open         decimal.Decimal `json:"open"`
	High         decimal.Decimal `json:"high"`
	Low          decimal.Decimal `json:"low"`
	Close        decimal.Decimal `json:"close"`
	Volume       decimal.Decimal `json:"volume"`
	CloseTime    time.Time       `json:"close_time"`
	QuoteVolume  decimal.Decimal `json:"quote_volume"`
	Trades       int             `json:"trades"`
	TakerBuyVol  decimal.Decimal `json:"taker_buy_vol"`
	TakerBuyQuot decimal.Decimal `json:"taker_buy_quot"`
}

type PriceUpdate struct {
	Symbol    string          `json:"symbol"`
	Price     decimal.Decimal `json:"price"`
	Timestamp time.Time       `json:"timestamp"`
}
