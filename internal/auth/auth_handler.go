package auth

import (
	"net/http"
	"strings"
	"time"

	pkgcrypto "github.com/aerodoge/go-EventContract/pkg/crypto"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/aerodoge/go-EventContract/pkg/jwt"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService    *service.UserService
	nonceRepo      repository.NonceRepository
	jwtManager     *jwt.Manager
}

func NewAuthHandler(userService *service.UserService, nonceRepo repository.NonceRepository, jwtManager *jwt.Manager) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		nonceRepo:   nonceRepo,
		jwtManager:  jwtManager,
	}
}

// ────────────────────────────────────────────────
// POST /api/v1/auth/nonce
// ────────────────────────────────────────────────

type NonceRequest struct {
	WalletAddress string `json:"wallet_address" binding:"required"`
}

type NonceResponse struct {
	WalletAddress string `json:"wallet_address"`
	Nonce         string `json:"nonce"`
	Message       string `json:"message"`
	ExpiresAt     int64  `json:"expires_at"`
}

func (h *AuthHandler) GetNonce(c *gin.Context) {
	var req NonceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	addr := strings.ToLower(req.WalletAddress)

	nonce, err := pkgcrypto.GenerateNonce()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate nonce"})
		return
	}

	expiresAt := time.Now().Add(5 * time.Minute)
	if err := h.nonceRepo.Upsert(c.Request.Context(), &model.UserLoginNonce{
		WalletAddress: addr,
		Nonce:         nonce,
		ExpiresAt:     expiresAt,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save nonce"})
		return
	}

	c.JSON(http.StatusOK, NonceResponse{
		WalletAddress: addr,
		Nonce:         nonce,
		Message:       pkgcrypto.LoginChallengeMessage(addr, nonce),
		ExpiresAt:     expiresAt.Unix(),
	})
}

// ────────────────────────────────────────────────
// POST /api/v1/auth/login
// ────────────────────────────────────────────────

type LoginRequest struct {
	WalletAddress string `json:"wallet_address" binding:"required"`
	Signature     string `json:"signature"      binding:"required"`
	ReferrerCode  string `json:"referrer_code"`
}

type LoginResponse struct {
	Token         string    `json:"token"`
	UserID        int64     `json:"user_id"`
	WalletAddress string    `json:"wallet_address"`
	UserLevel     int       `json:"user_level"`
	ExpiresAt     time.Time `json:"expires_at"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	addr := strings.ToLower(req.WalletAddress)
	ctx := c.Request.Context()

	// 1. 取 nonce
	nonceRecord, err := h.nonceRepo.Get(ctx, addr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "nonce not found, call /auth/nonce first"})
		return
	}
	if time.Now().After(nonceRecord.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "nonce expired"})
		return
	}

	// 2. 验证签名
	message := pkgcrypto.LoginChallengeMessage(addr, nonceRecord.Nonce)
	if err := pkgcrypto.VerifySignature(message, req.Signature, addr); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	// 3. 使用后删除 nonce（一次性）
	_ = h.nonceRepo.Delete(ctx, addr)

	// 4. 获取或创建用户
	user, err := h.userService.GetUserByWalletAddress(ctx, addr)
	if err != nil {
		user, err = h.userService.CreateUserWithReferrer(ctx, addr, req.ReferrerCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
	}

	// 5. 颁发 JWT
	token, err := h.jwtManager.GenerateToken(user.ID, user.WalletAddress, user.UserLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	expiresAt, _ := h.jwtManager.GetTokenExpiration(token)
	c.JSON(http.StatusOK, LoginResponse{
		Token:         token,
		UserID:        user.ID,
		WalletAddress: user.WalletAddress,
		UserLevel:     user.UserLevel,
		ExpiresAt:     expiresAt,
	})
}

// ────────────────────────────────────────────────
// POST /api/v1/auth/refresh
// ────────────────────────────────────────────────

type RefreshRequest struct {
	Token string `json:"token" binding:"required"`
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newToken, err := h.jwtManager.RefreshToken(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	expiresAt, _ := h.jwtManager.GetTokenExpiration(newToken)
	c.JSON(http.StatusOK, gin.H{
		"token":      newToken,
		"expires_at": expiresAt,
	})
}

// ────────────────────────────────────────────────
// Register 已废弃，保留兼容性（重定向到 Login）
// ────────────────────────────────────────────────

func (h *AuthHandler) Register(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "use POST /auth/nonce then POST /auth/login"})
}
