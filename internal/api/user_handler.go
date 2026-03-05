package api

import (
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type GetUserResponse struct {
	ID            int64  `json:"id"`
	WalletAddress string `json:"wallet_address"`
	UserLevel     int    `json:"user_level"`
	UserLevelType int    `json:"user_level_type"`
}

func (h *UserHandler) GetMe(c *gin.Context) {
	// 从上下文获取用户ID（由中间件设置）
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
		return
	}

	c.JSON(http.StatusOK, GetUserResponse{
		ID:            user.ID,
		WalletAddress: user.WalletAddress,
		UserLevel:     user.UserLevel,
		UserLevelType: user.UserLevelType,
	})
}

type UpdateLevelRequest struct {
	Level int `json:"level" binding:"required,min=0,max=9"`
}

func (h *UserHandler) UpdateLevel(c *gin.Context) {
	var req UpdateLevelRequest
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

	if err := h.userService.UpdateUserLevel(c.Request.Context(), userID.(int64), req.Level); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user level"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User level updated successfully"})
}
