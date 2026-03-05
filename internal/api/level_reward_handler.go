package api

import (
	"net/http"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type LevelRewardHandler struct {
	levelRewardService *service.LevelRewardService
}

func NewLevelRewardHandler(levelRewardService *service.LevelRewardService) *LevelRewardHandler {
	return &LevelRewardHandler{levelRewardService: levelRewardService}
}

type CalculateRewardRequest struct {
	ReferrerID int64           `json:"referrer_id" binding:"required"`
	ReferralID int64           `json:"referral_id" binding:"required"`
	Amount     decimal.Decimal `json:"amount" binding:"required,gt=0"`
	RewardType string          `json:"reward_type" binding:"required,oneof=LEVEL_DIFFERENCE PEER_LEVEL"`
}

type CalculateRewardResponse struct {
	ReferrerID   int64           `json:"referrer_id"`
	ReferralID   int64           `json:"referral_id"`
	RewardAmount decimal.Decimal `json:"reward_amount"`
	RewardType   string          `json:"reward_type"`
	Status       string          `json:"status"`
	Message      string          `json:"message"`
}

func (h *LevelRewardHandler) CalculateReward(c *gin.Context) {
	var req CalculateRewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证reward type
	if req.RewardType != "LEVEL_DIFFERENCE" && req.RewardType != "PEER_LEVEL" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reward type"})
		return
	}

	// 计算奖励
	var rewardAmount decimal.Decimal
	var err error

	switch req.RewardType {
	case "LEVEL_DIFFERENCE":
		rewardAmount, err = h.levelRewardService.CalculateLevelDifferenceReward(c.Request.Context(), req.ReferrerID, req.ReferralID)
	case "PEER_LEVEL":
		rewardAmount, err = h.levelRewardService.CalculatePeerLevelReward(c.Request.Context(), req.ReferrerID, req.ReferralID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if rewardAmount.LessThanOrEqual(decimal.Zero) {
		c.JSON(http.StatusOK, CalculateRewardResponse{
			ReferrerID:   req.ReferrerID,
			ReferralID:   req.ReferralID,
			RewardAmount: decimal.Zero,
			RewardType:   req.RewardType,
			Status:       "NO_REWARD",
			Message:      "No reward calculated",
		})
		return
	}

	c.JSON(http.StatusOK, CalculateRewardResponse{
		ReferrerID:   req.ReferrerID,
		ReferralID:   req.ReferralID,
		RewardAmount: rewardAmount,
		RewardType:   req.RewardType,
		Status:       "PENDING",
		Message:      "Reward calculated, pending distribution",
	})
}

type GetReferralTreeRequest struct {
	UserID int64 `form:"user_id" binding:"required"`
	Depth  int   `form:"depth" binding:"required,min=1,max=10"`
}

func (h *LevelRewardHandler) GetReferralTree(c *gin.Context) {
	var req GetReferralTreeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tree, err := h.levelRewardService.GetReferralTree(c.Request.Context(), req.UserID, req.Depth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": req.UserID,
		"depth":   req.Depth,
		"tree":    tree,
	})
}

type GetRewardHistoryRequest struct {
	UserID int64 `form:"user_id" binding:"required"`
	Limit  int   `form:"limit" binding:"required,min=1,max=100"`
}

func (h *LevelRewardHandler) GetRewardHistory(c *gin.Context) {
	var req GetRewardHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	history, err := h.levelRewardService.GetRewardHistory(c.Request.Context(), req.UserID, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": req.UserID,
		"history": history,
	})
}
