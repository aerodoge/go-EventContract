package service

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCalculateSettlementTime_1m(t *testing.T) {
	// 10:37:25 UTC → next 1m boundary = 10:38:00
	createdAt := time.Date(2025, 1, 15, 10, 37, 25, 0, time.UTC)
	st, err := calculateSettlementTime(createdAt, "1m")
	assert.NoError(t, err)
	assert.Equal(t, time.Date(2025, 1, 15, 10, 38, 0, 0, time.UTC), st)
}

func TestCalculateSettlementTime_15m(t *testing.T) {
	// 10:37:25 UTC → next 15m boundary = 10:45:00
	createdAt := time.Date(2025, 1, 15, 10, 37, 25, 0, time.UTC)
	st, err := calculateSettlementTime(createdAt, "15m")
	assert.NoError(t, err)
	assert.Equal(t, time.Date(2025, 1, 15, 10, 45, 0, 0, time.UTC), st)
}

func TestCalculateSettlementTime_1h(t *testing.T) {
	// 10:37:25 UTC → next 1h boundary = 11:00:00
	createdAt := time.Date(2025, 1, 15, 10, 37, 25, 0, time.UTC)
	st, err := calculateSettlementTime(createdAt, "1h")
	assert.NoError(t, err)
	assert.Equal(t, time.Date(2025, 1, 15, 11, 0, 0, 0, time.UTC), st)
}

func TestCalculateSettlementTime_1d(t *testing.T) {
	// 2025-01-15 10:37:25 UTC → next day = 2025-01-16 00:00:00
	createdAt := time.Date(2025, 1, 15, 10, 37, 25, 0, time.UTC)
	st, err := calculateSettlementTime(createdAt, "1d")
	assert.NoError(t, err)
	assert.Equal(t, time.Date(2025, 1, 16, 0, 0, 0, 0, time.UTC), st)
}

func TestCalculateSettlementTime_InvalidTimeframe(t *testing.T) {
	createdAt := time.Now()
	_, err := calculateSettlementTime(createdAt, "99x")
	assert.Error(t, err)
}

func TestCalculateIsProfit_Long(t *testing.T) {
	open := decimal.NewFromFloat(50000)
	closeUp := decimal.NewFromFloat(51000)
	closeDown := decimal.NewFromFloat(49000)

	assert.True(t, calculateIsProfit("LONG", open, closeUp))
	assert.False(t, calculateIsProfit("LONG", open, closeDown))
}

func TestCalculateIsProfit_Short(t *testing.T) {
	open := decimal.NewFromFloat(50000)
	closeDown := decimal.NewFromFloat(49000)
	closeUp := decimal.NewFromFloat(51000)

	assert.True(t, calculateIsProfit("SHORT", open, closeDown))
	assert.False(t, calculateIsProfit("SHORT", open, closeUp))
}

func TestCalculateIsProfit_EqualPrice(t *testing.T) {
	open := decimal.NewFromFloat(50000)
	// Equal price is NOT a profit
	assert.False(t, calculateIsProfit("LONG", open, open))
	assert.False(t, calculateIsProfit("SHORT", open, open))
}

func TestProfitLoss_Profit80Percent(t *testing.T) {
	amount := decimal.NewFromFloat(100)
	profit := amount.Mul(decimal.NewFromFloat(0.8))
	assert.Equal(t, decimal.NewFromFloat(80), profit)
}
