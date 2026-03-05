package api

import (
	"net/http"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
)

type AssetHandler struct {
	balanceService *service.BalanceService
}

func NewAssetHandler(balanceService *service.BalanceService) *AssetHandler {
	return &AssetHandler{balanceService: balanceService}
}

// GetAssets GET /api/v1/assets
// 返回当前用户的所有代币余额（balance, frozen_balance, available）
func (h *AssetHandler) GetAssets(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	balances, err := h.balanceService.GetUserBalances(c.Request.Context(), userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type AssetItem struct {
		ChainID       int    `json:"chain_id"`
		TokenSymbol   string `json:"token_symbol"`
		TokenAddress  string `json:"token_address"`
		Balance       string `json:"balance"`
		FrozenBalance string `json:"frozen_balance"`
		Available     string `json:"available"`
	}

	result := make([]AssetItem, 0, len(balances))
	for _, b := range balances {
		available := b.Balance.Sub(b.FrozenBalance)
		result = append(result, AssetItem{
			ChainID:       b.ChainID,
			TokenSymbol:   b.TokenSymbol,
			TokenAddress:  b.TokenAddress,
			Balance:       b.Balance.String(),
			FrozenBalance: b.FrozenBalance.String(),
			Available:     available.String(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"assets": result})
}
