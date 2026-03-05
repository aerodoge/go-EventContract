package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/aerodoge/go-EventContract/pkg/jwt"
	"github.com/gin-gonic/gin"
)

type JWTMiddleware struct {
	authService *service.AuthService
	jwtManager  *jwt.Manager
}

func NewJWTMiddleware(authService *service.AuthService, jwtManager *jwt.Manager) *JWTMiddleware {
	return &JWTMiddleware{
		authService: authService,
		jwtManager:  jwtManager,
	}
}

// AuthMiddleware JWT认证中间件
func (m *JWTMiddleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// 解析Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 验证token
		claims, err := m.jwtManager.VerifyToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 获取用户信息
		user, err := m.authService.GetUserByID(c.Request.Context(), claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", user.ID)
		c.Set("user", user)
		c.Set("user_level", user.UserLevel)
		c.Set("wallet_address", user.WalletAddress)

		c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
func (m *JWTMiddleware) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userLevel, exists := c.Get("user_level")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			c.Abort()
			return
		}

		if userLevel.(int) < 10 { // 假设管理员级别为10+
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimitMiddleware 速率限制中间件
func (m *JWTMiddleware) RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 实现速率限制逻辑
		c.Next()
	}
}

// CORSMiddleware CORS中间件
func (m *JWTMiddleware) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

// ContextTimeout 设置请求超时
func (m *JWTMiddleware) ContextTimeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
