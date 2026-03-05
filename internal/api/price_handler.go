package api

import (
	"net/http"
	"time"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type PriceHandler struct {
	priceService *service.PriceService
}

func NewPriceHandler(priceService *service.PriceService) *PriceHandler {
	return &PriceHandler{priceService: priceService}
}

type GetCurrentPriceResponse struct {
	Symbol string          `json:"symbol"`
	Price  decimal.Decimal `json:"price"`
	Time   time.Time       `json:"time"`
	Source string          `json:"source"`
}

func (h *PriceHandler) GetCurrentPrice(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	priceData, err := h.priceService.GetCurrentPrice(symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, GetCurrentPriceResponse{
		Symbol: priceData.Symbol,
		Price:  priceData.Price,
		Time:   priceData.Timestamp,
		Source: priceData.Source,
	})
}

type GetKlinesRequest struct {
	Symbol   string `form:"symbol" binding:"required"`
	Interval string `form:"interval" binding:"required,oneof=1m 5m 15m 30m 1h 4h 1d"`
	Limit    int    `form:"limit" binding:"required,min=1,max=1000"`
}

type Kline struct {
	Time   time.Time       `json:"time"`
	Open   decimal.Decimal `json:"open"`
	High   decimal.Decimal `json:"high"`
	Low    decimal.Decimal `json:"low"`
	Close  decimal.Decimal `json:"close"`
	Volume decimal.Decimal `json:"volume"`
}

type GetKlinesResponse struct {
	Symbol   string   `json:"symbol"`
	Interval string   `json:"interval"`
	Klines   []*Kline `json:"klines"`
}

func (h *PriceHandler) GetKlines(c *gin.Context) {
	var req GetKlinesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	klines, err := h.priceService.GetKlines(c.Request.Context(), req.Symbol, req.Interval, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []*Kline
	for _, k := range klines {
		response = append(response, &Kline{
			Time:   k.OpenTime,
			Open:   k.Open,
			High:   k.High,
			Low:    k.Low,
			Close:  k.Close,
			Volume: k.Volume,
		})
	}

	c.JSON(http.StatusOK, GetKlinesResponse{
		Symbol:   req.Symbol,
		Interval: req.Interval,
		Klines:   response,
	})
}
