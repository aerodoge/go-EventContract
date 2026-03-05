package price

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/shopspring/decimal"
)

const tiingoBaseURL = "https://api.tiingo.com"

// TiingoDataSource 对接 Tiingo API，支持外汇和大宗商品
// 典型品种：EURUSD, XAUUSD, XAGUSD, OILUSD, GBPUSD 等
type TiingoDataSource struct {
	token      string
	symbols    map[string]bool // lowercase symbol set
	httpClient *http.Client
}

func NewTiingoDataSource(cfg *config.Config) *TiingoDataSource {
	symMap := make(map[string]bool, len(cfg.PriceEngine.TiingoSymbols))
	for _, s := range cfg.PriceEngine.TiingoSymbols {
		symMap[strings.ToLower(s)] = true
	}
	return &TiingoDataSource{
		token:   cfg.PriceEngine.TiingoAPIToken,
		symbols: symMap,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (t *TiingoDataSource) SupportsSymbol(symbol string) bool {
	return t.symbols[strings.ToLower(symbol)]
}

// GetCurrentPrice 获取外汇/大宗商品当前价（Tiingo FX Top of Book）
func (t *TiingoDataSource) GetCurrentPrice(symbol string) (*model.PriceData, error) {
	lower := strings.ToLower(symbol)
	url := fmt.Sprintf("%s/tiingo/fx/%s/top?token=%s", tiingoBaseURL, lower, t.token)

	resp, err := t.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("tiingo: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("tiingo: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tiingo: status %d: %s", resp.StatusCode, body)
	}

	var results []struct {
		Ticker         string `json:"ticker"`
		TopOfBookData  []struct {
			Date     string  `json:"date"`
			BidPrice float64 `json:"bidPrice"`
			AskPrice float64 `json:"askPrice"`
			MidPrice float64 `json:"midPrice"`
		} `json:"topOfBookData"`
	}
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("tiingo: parse response: %w", err)
	}
	if len(results) == 0 || len(results[0].TopOfBookData) == 0 {
		return nil, fmt.Errorf("tiingo: no data for %s", symbol)
	}

	top := results[0].TopOfBookData[0]
	mid := top.MidPrice
	if mid == 0 && top.BidPrice > 0 && top.AskPrice > 0 {
		mid = (top.BidPrice + top.AskPrice) / 2
	}
	price := decimal.NewFromFloat(mid)

	return &model.PriceData{
		Symbol:    symbol,
		Price:     price,
		RealPrice: price,
		Source:    "tiingo",
		Timestamp: time.Now(),
	}, nil
}

// GetKlines 获取外汇历史K线（Tiingo FX prices endpoint）
func (t *TiingoDataSource) GetKlines(symbol string, interval string, limit int) ([]*model.Kline, error) {
	lower := strings.ToLower(symbol)
	resampleFreq := tiingoInterval(interval)

	// 计算起始时间：根据 limit 和 interval 向前推算
	endTime := time.Now().UTC()
	startTime := endTime.Add(-tiingoDuration(interval, limit))
	startDate := startTime.Format("2006-01-02")

	url := fmt.Sprintf("%s/tiingo/fx/%s/prices?startDate=%s&resampleFreq=%s&token=%s",
		tiingoBaseURL, lower, startDate, resampleFreq, t.token)

	resp, err := t.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("tiingo: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("tiingo: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tiingo: status %d: %s", resp.StatusCode, body)
	}

	var results []struct {
		Date   string  `json:"date"`
		Open   float64 `json:"open"`
		High   float64 `json:"high"`
		Low    float64 `json:"low"`
		Close  float64 `json:"close"`
	}
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("tiingo: parse klines: %w", err)
	}

	// 只取最新 limit 条
	if len(results) > limit {
		results = results[len(results)-limit:]
	}

	klines := make([]*model.Kline, 0, len(results))
	for _, r := range results {
		ts, _ := time.Parse(time.RFC3339, r.Date)
		klines = append(klines, &model.Kline{
			OpenTime:  ts,
			Open:      decimal.NewFromFloat(r.Open),
			High:      decimal.NewFromFloat(r.High),
			Low:       decimal.NewFromFloat(r.Low),
			Close:     decimal.NewFromFloat(r.Close),
			CloseTime: ts,
		})
	}
	return klines, nil
}

// GetPrevKlineClosePrice 获取指定时间前最近K线收盘价
func (t *TiingoDataSource) GetPrevKlineClosePrice(symbol string, interval string, endTime time.Time) (decimal.Decimal, error) {
	lower := strings.ToLower(symbol)
	resampleFreq := tiingoInterval(interval)
	// 往前取一段时间的数据
	startTime := endTime.Add(-tiingoDuration(interval, 5))
	startDate := startTime.Format("2006-01-02")
	endDate := endTime.Format("2006-01-02")

	url := fmt.Sprintf("%s/tiingo/fx/%s/prices?startDate=%s&endDate=%s&resampleFreq=%s&token=%s",
		tiingoBaseURL, lower, startDate, endDate, resampleFreq, t.token)

	resp, err := t.httpClient.Get(url)
	if err != nil {
		return decimal.Zero, fmt.Errorf("tiingo: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return decimal.Zero, fmt.Errorf("tiingo: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return decimal.Zero, fmt.Errorf("tiingo: status %d: %s", resp.StatusCode, body)
	}

	var results []struct {
		Date  string  `json:"date"`
		Close float64 `json:"close"`
	}
	if err := json.Unmarshal(body, &results); err != nil {
		return decimal.Zero, fmt.Errorf("tiingo: parse prices: %w", err)
	}

	// 找 endTime 之前的最后一条
	var lastClose float64
	for _, r := range results {
		ts, err := time.Parse(time.RFC3339, r.Date)
		if err != nil {
			continue
		}
		if ts.Before(endTime) || ts.Equal(endTime) {
			lastClose = r.Close
		}
	}
	if lastClose == 0 {
		return decimal.Zero, fmt.Errorf("tiingo: no data before %v for %s", endTime, symbol)
	}
	return decimal.NewFromFloat(lastClose), nil
}

// tiingoInterval 将 K 线周期转换为 Tiingo resampleFreq 格式
func tiingoInterval(interval string) string {
	switch interval {
	case "1m":
		return "1min"
	case "5m":
		return "5min"
	case "15m":
		return "15min"
	case "30m":
		return "30min"
	case "1h":
		return "1hour"
	case "4h":
		return "4hour"
	case "1d":
		return "1day"
	default:
		return "1hour"
	}
}

// tiingoDuration 根据 interval 和 limit 计算时间跨度
func tiingoDuration(interval string, limit int) time.Duration {
	var unit time.Duration
	switch interval {
	case "1m":
		unit = time.Minute
	case "5m":
		unit = 5 * time.Minute
	case "15m":
		unit = 15 * time.Minute
	case "30m":
		unit = 30 * time.Minute
	case "1h":
		unit = time.Hour
	case "4h":
		unit = 4 * time.Hour
	case "1d":
		unit = 24 * time.Hour
	default:
		unit = time.Hour
	}
	return unit * time.Duration(limit+5) // 多取几条以防边界
}
