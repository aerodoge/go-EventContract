package api

import (
	"net/http"
	"time"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type FinanceHandler struct {
	financeService *service.FinanceService
}

func NewFinanceHandler(financeService *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{financeService: financeService}
}

// CoinInfo handlers

type GetCoinInfoResponse struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Symbol        string    `json:"symbol"`
	IconURL       string    `json:"icon_url"`
	Price         string    `json:"price"`
	ChangePercent string    `json:"change_percent"`
	HighPrice     string    `json:"high_price"`
	LowPrice      string    `json:"low_price"`
	Volume        string    `json:"volume"`
	QuoteVolume   string    `json:"quote_volume"`
	Sort          *int      `json:"sort"`
	Type          *int      `json:"type"`
	HotStatus     *int      `json:"hot_status"`
	NewStatus     *int      `json:"new_status"`
}

func (h *FinanceHandler) GetCoinInfo(c *gin.Context) {
	id, err := ParseInt64(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coin ID"})
		return
	}

	coin, err := h.financeService.GetCoinInfo(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coin not found"})
		return
	}

	c.JSON(http.StatusOK, GetCoinInfoResponse{
		ID:            coin.ID,
		Name:          coin.Name,
		Symbol:        coin.Symbol,
		IconURL:       coin.IconURL,
		Price:         coin.Price,
		ChangePercent:  coin.ChangePercent,
		HighPrice:      coin.HighPrice,
		LowPrice:       coin.LowPrice,
		Volume:        coin.Volume,
		QuoteVolume:   coin.QuoteVolume,
		Sort:          coin.Sort,
		Type:          coin.Type,
		HotStatus:     coin.HotStatus,
		NewStatus:     coin.NewStatus,
	})
}

type ListCoinInfosRequest struct {
	Limit  int `form:"limit" binding:"required,min=1,max=100"`
	Offset int `form:"offset" binding:"min=0"`
}

func (h *FinanceHandler) ListCoinInfos(c *gin.Context) {
	var req ListCoinInfosRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coins, err := h.financeService.ListCoinInfos(c.Request.Context(), req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []*GetCoinInfoResponse
	for _, coin := range coins {
		response = append(response, &GetCoinInfoResponse{
			ID:            coin.ID,
			Name:          coin.Name,
			Symbol:        coin.Symbol,
			IconURL:       coin.IconURL,
			Price:         coin.Price,
			ChangePercent:  coin.ChangePercent,
			HighPrice:      coin.HighPrice,
			LowPrice:       coin.LowPrice,
			Volume:        coin.Volume,
			QuoteVolume:   coin.QuoteVolume,
			Sort:          coin.Sort,
			Type:          coin.Type,
			HotStatus:     coin.HotStatus,
			NewStatus:     coin.NewStatus,
		})
	}

	c.JSON(http.StatusOK, response)
}

// FinancingProduct handlers

type FinancingProductResponse struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Period      int             `json:"period"`
	MinAmount   decimal.Decimal `json:"min_amount"`
	MaxAmount   decimal.Decimal `json:"max_amount"`
	IncomeRatio decimal.Decimal `json:"income_ratio"`
}

func (h *FinanceHandler) GetFinancingProduct(c *gin.Context) {
	id, err := ParseInt64(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := h.financeService.GetFinancingProduct(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, FinancingProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Period:      product.Period,
		MinAmount:   product.MinAmount,
		MaxAmount:   product.MaxAmount,
		IncomeRatio: product.IncomeRatio,
	})
}

type ListFinancingProductsRequest struct {
	Limit  int `form:"limit" binding:"required,min=1,max=100"`
	Offset int `form:"offset" binding:"min=0"`
}

func (h *FinanceHandler) ListFinancingProducts(c *gin.Context) {
	var req ListFinancingProductsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	products, err := h.financeService.ListFinancingProducts(c.Request.Context(), req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []*FinancingProductResponse
	for _, product := range products {
		response = append(response, &FinancingProductResponse{
			ID:          product.ID,
			Name:        product.Name,
			Period:      product.Period,
			MinAmount:   product.MinAmount,
			MaxAmount:   product.MaxAmount,
			IncomeRatio: product.IncomeRatio,
		})
	}

	c.JSON(http.StatusOK, response)
}

type InvestInProductRequest struct {
	ProductID int64           `json:"product_id" binding:"required"`
	Amount    decimal.Decimal `json:"amount" binding:"required,gt=0"`
}

type InvestInProductResponse struct {
	ID           int64           `json:"id"`
	UserID       int64           `json:"user_id"`
	ProductID    int64           `json:"product_id"`
	Amount       decimal.Decimal `json:"amount"`
	Period       int             `json:"period"`
	IncomeRatio  decimal.Decimal `json:"income_ratio"`
	OutputDay    int             `json:"output_day"`
	OutputAmount decimal.Decimal `json:"output_amount"`
	Status       int             `json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
}

func (h *FinanceHandler) InvestInProduct(c *gin.Context) {
	var req InvestInProductRequest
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

	financing, err := h.financeService.InvestInProduct(c.Request.Context(), &service.InvestInProductRequest{
		UserID:    userID.(int64),
		ProductID: req.ProductID,
		Amount:    req.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, InvestInProductResponse{
		ID:           financing.ID,
		UserID:       financing.UserID,
		ProductID:    financing.ProductID,
		Amount:       financing.Amount,
		Period:       financing.Period,
		IncomeRatio:  financing.IncomeRatio,
		OutputDay:    financing.OutputDay,
		OutputAmount: financing.OutputAmount,
		Status:       financing.Status,
		CreatedAt:    financing.CreatedAt,
	})
}

// FlashSwap handlers

type FlashSwapRequest struct {
	SwapType   int             `json:"swap_type" binding:"required,oneof=0 1"`
	Amount     decimal.Decimal `json:"amount" binding:"required,gt=0"`
	TokenSymbol string          `json:"token_symbol" binding:"required"`
}

type FlashSwapResponse struct {
	ID          int64           `json:"id"`
	UserID      int64           `json:"user_id"`
	SwapType    *int            `json:"swap_type"`
	BeforeValue string          `json:"before_value"`
	AfterValue  string          `json:"after_value"`
	Poundage    decimal.Decimal `json:"poundage"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (h *FinanceHandler) FlashSwap(c *gin.Context) {
	var req FlashSwapRequest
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

	record, err := h.financeService.FlashSwap(c.Request.Context(), &service.FlashSwapRequest{
		UserID:     userID.(int64),
		SwapType:   req.SwapType,
		Amount:     req.Amount,
		TokenSymbol: req.TokenSymbol,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, FlashSwapResponse{
		ID:          record.ID,
		UserID:      record.UserID,
		SwapType:    record.SwapType,
		BeforeValue: record.BeforeValue,
		AfterValue:  record.AfterValue,
		Poundage:    record.Poundage,
		CreatedAt:   record.CreatedAt,
	})
}

// Recharge handlers

type CreateRechargeRequest struct {
	FromAddress string          `json:"from_address" binding:"required"`
	TokenSymbol string          `json:"token_symbol" binding:"required"`
	Value       decimal.Decimal `json:"value" binding:"required,gt=0"`
}

type CreateRechargeResponse struct {
	ID          int64           `json:"id"`
	UserID      int64           `json:"user_id"`
	FromAddress string          `json:"from_address"`
	TokenSymbol string          `json:"token_symbol"`
	Value       decimal.Decimal `json:"value"`
	Status      int             `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (h *FinanceHandler) CreateRecharge(c *gin.Context) {
	var req CreateRechargeRequest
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

	record, err := h.financeService.CreateRecharge(c.Request.Context(), &service.CreateRechargeRequest{
		UserID:      userID.(int64),
		FromAddress: req.FromAddress,
		TokenSymbol: req.TokenSymbol,
		Value:       req.Value,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, CreateRechargeResponse{
		ID:          record.ID,
		UserID:      record.UserID,
		FromAddress: record.FromAddress,
		TokenSymbol: record.TokenSymbol,
		Value:       record.Value,
		Status:      record.Status,
		CreatedAt:   record.CreatedAt,
	})
}

type ListRechargesRequest struct {
	Limit  int `form:"limit" binding:"required,min=1,max=100"`
	Offset int `form:"offset" binding:"min=0"`
}

func (h *FinanceHandler) ListRecharges(c *gin.Context) {
	var req ListRechargesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	records, err := h.financeService.ListRechargeRecords(c.Request.Context(), userID.(int64), req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, records)
}

// Withdraw handlers

type CreateWithdrawRequest struct {
	Address     string          `json:"address" binding:"required"`
	TokenSymbol string          `json:"token_symbol" binding:"required"`
	Value       decimal.Decimal `json:"value" binding:"required,gt=0"`
}

type CreateWithdrawResponse struct {
	ID           int64           `json:"id"`
	UserID       int64           `json:"user_id"`
	Address      string          `json:"address"`
	TokenSymbol  string          `json:"token_symbol"`
	Value        decimal.Decimal `json:"value"`
	Poundage     decimal.Decimal `json:"poundage"`
	ActualValue  decimal.Decimal `json:"actual_value"`
	AuditStatus  *int            `json:"audit_status"`
	HashStatus   *int            `json:"hash_status"`
	CreatedAt    time.Time       `json:"created_at"`
}

func (h *FinanceHandler) CreateWithdraw(c *gin.Context) {
	var req CreateWithdrawRequest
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

	record, err := h.financeService.CreateWithdraw(c.Request.Context(), &service.CreateWithdrawRequest{
		UserID:      userID.(int64),
		Address:     req.Address,
		TokenSymbol: req.TokenSymbol,
		Value:       req.Value,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, CreateWithdrawResponse{
		ID:           record.ID,
		UserID:       record.UserID,
		Address:      record.Address,
		TokenSymbol:  record.TokenSymbol,
		Value:        record.Value,
		Poundage:     record.Poundage,
		ActualValue:  record.ActualValue,
		AuditStatus:  record.AuditStatus,
		HashStatus:   record.HashStatus,
		CreatedAt:    record.CreatedAt,
	})
}

type ListWithdrawsRequest struct {
	Limit  int `form:"limit" binding:"required,min=1,max=100"`
	Offset int `form:"offset" binding:"min=0"`
}

func (h *FinanceHandler) ListWithdraws(c *gin.Context) {
	var req ListWithdrawsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	records, err := h.financeService.ListWithdrawRecords(c.Request.Context(), userID.(int64), req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, records)
}
