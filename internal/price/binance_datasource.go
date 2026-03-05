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

// BinanceDataSource 对接 Binance Futures 合约行情
// 支持所有 USDT/BUSD/BTC 结尾的加密货币交易对
type BinanceDataSource struct {
	baseURL    string
	httpClient *http.Client
}

func NewBinanceDataSource(cfg *config.Config) *BinanceDataSource {
	baseURL := cfg.PriceEngine.BinanceBaseURL
	if baseURL == "" {
		baseURL = "https://fapi.binance.com"
	}
	return &BinanceDataSource{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SupportsSymbol 判断是否是 Binance 支持的加密货币对
// 约定：包含 USDT / BUSD / USDC / BTC / ETH 作为 quote 资产
func (b *BinanceDataSource) SupportsSymbol(symbol string) bool {
	upper := strings.ToUpper(symbol)
	for _, quote := range []string{"USDT", "BUSD", "USDC", "BTCUSDT", "ETHUSDT"} {
		if strings.HasSuffix(upper, quote) {
			return true
		}
	}
	return false
}

// GetCurrentPrice 获取当前价格（Binance Futures mark price）
func (b *BinanceDataSource) GetCurrentPrice(symbol string) (*model.PriceData, error) {
	upper := strings.ToUpper(symbol)
	url := fmt.Sprintf("%s/fapi/v1/ticker/price?symbol=%s", b.baseURL, upper)

	resp, err := b.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("binance: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("binance: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance: status %d: %s", resp.StatusCode, body)
	}

	var result struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
		Time   int64  `json:"time"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("binance: parse response: %w", err)
	}

	price, err := decimal.NewFromString(result.Price)
	if err != nil {
		return nil, fmt.Errorf("binance: parse price: %w", err)
	}

	ts := time.Now()
	if result.Time > 0 {
		ts = time.UnixMilli(result.Time)
	}

	return &model.PriceData{
		Symbol:    symbol,
		Price:     price,
		RealPrice: price,
		Source:    "binance",
		Timestamp: ts,
	}, nil
}

// GetKlines 获取K线数据
func (b *BinanceDataSource) GetKlines(symbol string, interval string, limit int) ([]*model.Kline, error) {
	upper := strings.ToUpper(symbol)
	url := fmt.Sprintf("%s/fapi/v1/klines?symbol=%s&interval=%s&limit=%d", b.baseURL, upper, interval, limit)

	resp, err := b.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("binance: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("binance: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance: status %d: %s", resp.StatusCode, body)
	}

	// Binance kline格式: [openTime, open, high, low, close, vol, closeTime, quoteVol, trades, takerBuyVol, takerBuyQuote, ignore]
	var raw [][]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("binance: parse klines: %w", err)
	}

	klines := make([]*model.Kline, 0, len(raw))
	for _, row := range raw {
		if len(row) < 11 {
			continue
		}
		k, err := parseBinanceKline(row)
		if err != nil {
			continue
		}
		klines = append(klines, k)
	}
	return klines, nil
}

// GetPrevKlineClosePrice 获取 endTime 之前最近一根已收盘K线的收盘价
func (b *BinanceDataSource) GetPrevKlineClosePrice(symbol string, interval string, endTime time.Time) (decimal.Decimal, error) {
	upper := strings.ToUpper(symbol)
	endMs := endTime.UnixMilli()
	url := fmt.Sprintf("%s/fapi/v1/klines?symbol=%s&interval=%s&endTime=%d&limit=1", b.baseURL, upper, interval, endMs)

	resp, err := b.httpClient.Get(url)
	if err != nil {
		return decimal.Zero, fmt.Errorf("binance: http error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return decimal.Zero, fmt.Errorf("binance: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return decimal.Zero, fmt.Errorf("binance: status %d: %s", resp.StatusCode, body)
	}

	var raw [][]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return decimal.Zero, fmt.Errorf("binance: parse klines: %w", err)
	}
	if len(raw) == 0 || len(raw[0]) < 5 {
		return decimal.Zero, fmt.Errorf("binance: no kline data")
	}

	var closeStr string
	if err := json.Unmarshal(raw[0][4], &closeStr); err != nil {
		return decimal.Zero, fmt.Errorf("binance: parse close price: %w", err)
	}
	return decimal.NewFromString(closeStr)
}

func parseBinanceKline(row []json.RawMessage) (*model.Kline, error) {
	parseStr := func(r json.RawMessage) (decimal.Decimal, error) {
		var s string
		if err := json.Unmarshal(r, &s); err != nil {
			return decimal.Zero, err
		}
		return decimal.NewFromString(s)
	}
	parseInt := func(r json.RawMessage) (int64, error) {
		var v int64
		err := json.Unmarshal(r, &v)
		return v, err
	}
	parseIntVal := func(r json.RawMessage) (int, error) {
		var v int
		err := json.Unmarshal(r, &v)
		return v, err
	}

	openTime, err := parseInt(row[0])
	if err != nil {
		return nil, err
	}
	open, _ := parseStr(row[1])
	high, _ := parseStr(row[2])
	low, _ := parseStr(row[3])
	close_, _ := parseStr(row[4])
	vol, _ := parseStr(row[5])
	closeTime, err := parseInt(row[6])
	if err != nil {
		return nil, err
	}
	quoteVol, _ := parseStr(row[7])
	trades, _ := parseIntVal(row[8])
	takerBuyVol, _ := parseStr(row[9])
	takerBuyQuote, _ := parseStr(row[10])

	return &model.Kline{
		OpenTime:     time.UnixMilli(openTime),
		Open:         open,
		High:         high,
		Low:          low,
		Close:        close_,
		Volume:       vol,
		CloseTime:    time.UnixMilli(closeTime),
		QuoteVolume:  quoteVol,
		Trades:       trades,
		TakerBuyVol:  takerBuyVol,
		TakerBuyQuot: takerBuyQuote,
	}, nil
}
