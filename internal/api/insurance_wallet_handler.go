package api

import (
	"net/http"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
)

type InsuranceWalletHandler struct {
	svc *service.InsuranceWalletService
}

func NewInsuranceWalletHandler(svc *service.InsuranceWalletService) *InsuranceWalletHandler {
	return &InsuranceWalletHandler{svc: svc}
}

// GetInsuranceWallet GET /api/v1/insurance-wallet
func (h *InsuranceWalletHandler) GetInsuranceWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	wallet, err := h.svc.GetOrCreate(c.Request.Context(), userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, wallet)
}

type UpdateInsuranceWalletRequest struct {
	Switch      *int `json:"switch"`       // AI预测保险开关 0/1
	EventSwitch *int `json:"event_switch"` // 事件合约保险开关 0/1
}

// UpdateInsuranceWallet POST /api/v1/insurance-wallet
func (h *InsuranceWalletHandler) UpdateInsuranceWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateInsuranceWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	wallet, err := h.svc.UpdateSwitch(c.Request.Context(), userID.(int64), req.Switch, req.EventSwitch)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, wallet)
}
