package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type PositionHandler struct {
	positionService *service.PositionService
}

func NewPositionHandler(positionService *service.PositionService) *PositionHandler {
	return &PositionHandler{positionService: positionService}
}

type CreatePositionRequest struct {
	Symbol    string          `json:"symbol" binding:"required"`
	Direction string          `json:"direction" binding:"required,oneof=LONG SHORT"`
	Amount    decimal.Decimal `json:"amount" binding:"required,gt=0"`
	Timeframe string          `json:"timeframe" binding:"required,oneof=1m 5m 15m 30m 1h 4h 1d"`
	Type      int             `json:"type" binding:"required,oneof=0 1 2"`
}

func (h *PositionHandler) CreatePosition(c *gin.Context) {
	var req CreatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 获取当前市场价格作为开仓价
	priceData, err := h.positionService.PriceService.GetCurrentPrice(req.Symbol)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to get current price for symbol: " + req.Symbol})
		return
	}

	position, err := h.positionService.CreatePosition(c.Request.Context(), &service.CreatePositionRequest{
		UserID:    userID.(int64),
		Symbol:    req.Symbol,
		Direction: req.Direction,
		OpenPrice: priceData.Price,
		Amount:    req.Amount,
		Timeframe: req.Timeframe,
		Type:      req.Type,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, position)
}

type GetPositionsResponse struct {
	ID              int64            `json:"id"`
	UserID          int64            `json:"user_id"`
	Symbol          string           `json:"symbol"`
	Direction       string           `json:"direction"`
	OpenPrice       decimal.Decimal  `json:"open_price"`
	ClosePrice      *decimal.Decimal `json:"close_price"`
	Amount          decimal.Decimal  `json:"amount"`
	TokenSymbol     string           `json:"token_symbol"`
	Timeframe       string           `json:"timeframe"`
	Status          string           `json:"status"`
	Type            int              `json:"type"`
	AIPredictionRef string           `json:"ai_prediction_ref"`
	SettlementTime  time.Time        `json:"settlement_time"`
	SettledAt       *time.Time       `json:"settled_at"`
	ProfitLoss      *decimal.Decimal `json:"profit_loss"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func (h *PositionHandler) GetPositions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 解析过滤/分页参数
	filter := service.GetPositionsFilter{
		Status: c.Query("status"),
		Page:   1,
		Limit:  20,
	}
	if t := c.Query("type"); t != "" {
		var posType int
		fmt.Sscanf(t, "%d", &posType)
		filter.Type = &posType
	}
	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &filter.Page)
	}
	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &filter.Limit)
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	positions, total, err := h.positionService.GetPositionsWithFilter(c.Request.Context(), userID.(int64), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var list []*GetPositionsResponse
	for _, pos := range positions {
		list = append(list, &GetPositionsResponse{
			ID:              pos.ID,
			UserID:          pos.UserID,
			Symbol:          pos.Symbol,
			Direction:       pos.Direction,
			OpenPrice:       pos.OpenPrice,
			ClosePrice:      pos.ClosePrice,
			Amount:          pos.Amount,
			TokenSymbol:     pos.TokenSymbol,
			Timeframe:       pos.Timeframe,
			Status:          pos.Status,
			Type:            pos.Type,
			AIPredictionRef: pos.AIPredictionRef,
			SettlementTime:  pos.SettlementTime,
			SettledAt:       pos.SettledAt,
			ProfitLoss:      pos.ProfitLoss,
			CreatedAt:       pos.CreatedAt,
			UpdatedAt:       pos.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  list,
		"total": total,
		"page":  filter.Page,
		"limit": filter.Limit,
	})
}

func (h *PositionHandler) GetPosition(c *gin.Context) {
	id, ok := c.Params.Get("id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid position ID"})
		return
	}

	positionID, err := ParseInt64(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid position ID"})
		return
	}

	position, err := h.positionService.GetPositionByID(c.Request.Context(), positionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, position)
}

func (h *PositionHandler) ClosePosition(c *gin.Context) {
	id, ok := c.Params.Get("id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid position ID"})
		return
	}

	positionID, err := ParseInt64(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid position ID"})
		return
	}

	if err := h.positionService.ClosePosition(c.Request.Context(), positionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Position closed successfully"})
}

// 辅助函数：解析int64
func ParseInt64(s string) (int64, error) {
	var i int64
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}
