package api

import (
	"net/http"
	"time"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type AIHandler struct {
	aiService *service.AIService
}

func NewAIHandler(aiService *service.AIService) *AIHandler {
	return &AIHandler{aiService: aiService}
}

type GeneratePredictionRequest struct {
	Symbol    string          `json:"symbol" binding:"required"`
	Timeframe string          `json:"timeframe" binding:"required,oneof=1m 5m 15m 30m 1h 4h 1d"`
	Amount    decimal.Decimal `json:"amount" binding:"required,gt=0"`
}

type GeneratePredictionResponse struct {
	Symbol      string          `json:"symbol"`
	Timeframe   string          `json:"timeframe"`
	Prediction  string          `json:"prediction"`
	Confidence  decimal.Decimal `json:"confidence"`
	Timestamp   time.Time       `json:"timestamp"`
	ReferenceID string          `json:"reference_id"`
}

func (h *AIHandler) GeneratePrediction(c *gin.Context) {
	var req GeneratePredictionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	prediction, err := h.aiService.GeneratePrediction(c.Request.Context(), &service.PredictionRequest{
		Symbol:    req.Symbol,
		Timeframe: req.Timeframe,
		Amount:    req.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, GeneratePredictionResponse{
		Symbol:      prediction.Symbol,
		Timeframe:   prediction.Timeframe,
		Prediction:  prediction.Prediction,
		Confidence:  prediction.Confidence,
		Timestamp:   prediction.Timestamp,
		ReferenceID: prediction.ReferenceID,
	})
}

type GetPredictionHistoryRequest struct {
	Symbol string `form:"symbol" binding:"required"`
	Limit  int    `form:"limit" binding:"required,min=1,max=100"`
}

func (h *AIHandler) GetPredictionHistory(c *gin.Context) {
	var req GetPredictionHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	predictions, err := h.aiService.GetPredictionHistory(c.Request.Context(), req.Symbol, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, predictions)
}
