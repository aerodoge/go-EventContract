package api

import (
	"time"

	"github.com/aerodoge/go-EventContract/internal/auth"
	"github.com/aerodoge/go-EventContract/internal/cache"
	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/aerodoge/go-EventContract/internal/websocket"
	"github.com/aerodoge/go-EventContract/pkg/database"
	"github.com/aerodoge/go-EventContract/pkg/jwt"
	pkgredis "github.com/aerodoge/go-EventContract/pkg/redis"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

func SetupRoutes(r *gin.Engine, db *database.Database, redisClient *pkgredis.RedisClient, cfg *config.Config) {
	// ── Repositories ────────────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(db.DB)
	positionRepo := repository.NewPositionRepository(db.DB)
	financeRepo := repository.NewFinanceRepository(db.DB)
	slippageRepo := repository.NewSlippageRepository(db.DB)
	nonceRepo := repository.NewNonceRepository(db.DB)
	rewardRepo := repository.NewRewardRepository(db.DB)
	aiPredRepo := repository.NewAIPredictionRepository(db.DB)
	balanceRepo := repository.NewUserBalanceRepository(db.DB)
	_ = balanceRepo // 已经在 BalanceService 内部使用

	// ── Core Services ────────────────────────────────────────────────────────
	balanceService := service.NewBalanceService(db, redisClient, cfg)
	priceService := service.NewPriceService(redisClient, cfg)
	slippageService := service.NewSlippageService(slippageRepo)
	insuranceWalletSvc := service.NewInsuranceWalletService(db.DB)

	// ── User & Auth ──────────────────────────────────────────────────────────
	userService := service.NewUserService(userRepo, cache.NewUserCache(redisClient))

	jwtManager := jwt.NewManager(cfg.JWT.SecretKey, cfg.JWT.TokenDuration)
	if cfg.JWT.TokenDuration == 0 {
		jwtManager = jwt.NewManager(cfg.JWT.SecretKey, 24*time.Hour)
	}

	authService := service.NewAuthService(userRepo, cache.NewUserCache(redisClient), jwtManager, balanceService)
	jwtMiddleware := auth.NewJWTMiddleware(authService, jwtManager)

	// ── Position ─────────────────────────────────────────────────────────────
	positionService := service.NewPositionService(
		positionRepo,
		balanceService,
		priceService,
		cache.NewPositionCache(redisClient),
		db,
	).WithSlippageService(slippageService).
		WithCoinRepo(financeRepo)

	// ── Finance ───────────────────────────────────────────────────────────────
	financeService := service.NewFinanceService(financeRepo, userRepo).
		WithBalanceService(balanceService)

	// ── AI ────────────────────────────────────────────────────────────────────
	aiService := service.NewAIService(positionRepo, aiPredRepo, priceService, db)

	// ── Level Reward ──────────────────────────────────────────────────────────
	levelRewardService := service.NewLevelRewardService(
		userRepo,
		rewardRepo,
		nil,
		&service.RewardConfig{
			LevelDifferences: map[int]decimal.Decimal{
				1: decimal.NewFromFloat(0.01),
				2: decimal.NewFromFloat(0.02),
				3: decimal.NewFromFloat(0.03),
			},
			LevelThresholds: map[int]int64{
				0: 0,
				1: 1000,
				2: 5000,
				3: 20000,
			},
			CommissionRates: map[int]decimal.Decimal{
				0: decimal.NewFromFloat(0.005),
				1: decimal.NewFromFloat(0.01),
				2: decimal.NewFromFloat(0.015),
				3: decimal.NewFromFloat(0.02),
			},
		},
	)

	// ── Router ────────────────────────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	v1.Use(jwtMiddleware.CORSMiddleware())

	// Public: auth
	authHandler := auth.NewAuthHandler(userService, nonceRepo, jwtManager)
	v1.POST("/auth/nonce", authHandler.GetNonce)
	v1.POST("/auth/login", authHandler.Login)
	v1.POST("/auth/refresh", authHandler.RefreshToken)
	v1.POST("/auth/register", authHandler.Register)

	// Public: market data
	priceHandler := NewPriceHandler(priceService)
	v1.GET("/market/price", priceHandler.GetCurrentPrice)
	v1.GET("/market/klines", priceHandler.GetKlines)

	// Public: coin/product info
	financeHandler := NewFinanceHandler(financeService)
	v1.GET("/finance/coins", financeHandler.ListCoinInfos)
	v1.GET("/finance/coins/:id", financeHandler.GetCoinInfo)
	v1.GET("/finance/products", financeHandler.ListFinancingProducts)
	v1.GET("/finance/products/:id", financeHandler.GetFinancingProduct)

	v1.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "version": "1.0.0"})
	})

	// Protected routes (JWT required)
	protected := v1.Group("")
	protected.Use(jwtMiddleware.AuthMiddleware())

	// Users
	userHandler := NewUserHandler(userService)
	protected.GET("/users/me", userHandler.GetMe)
	protected.PUT("/users/level", userHandler.UpdateLevel)

	// Assets (余额汇总)
	assetHandler := NewAssetHandler(balanceService)
	protected.GET("/assets", assetHandler.GetAssets)

	// Insurance Wallet
	insuranceHandler := NewInsuranceWalletHandler(insuranceWalletSvc)
	protected.GET("/insurance-wallet", insuranceHandler.GetInsuranceWallet)
	protected.POST("/insurance-wallet", insuranceHandler.UpdateInsuranceWallet)

	// Positions
	positionHandler := NewPositionHandler(positionService)
	protected.POST("/positions", positionHandler.CreatePosition)
	protected.GET("/positions", positionHandler.GetPositions)
	protected.GET("/positions/:id", positionHandler.GetPosition)
	protected.PUT("/positions/:id/close", positionHandler.ClosePosition)

	// AI
	aiHandler := NewAIHandler(aiService)
	protected.POST("/ai/predict", aiHandler.GeneratePrediction)
	protected.GET("/ai/history", aiHandler.GetPredictionHistory)

	// Level Rewards
	levelRewardHandler := NewLevelRewardHandler(levelRewardService)
	protected.POST("/rewards/calculate", levelRewardHandler.CalculateReward)
	protected.GET("/rewards/tree", levelRewardHandler.GetReferralTree)
	protected.GET("/rewards/history", levelRewardHandler.GetRewardHistory)

	// Finance operations
	protected.POST("/finance/invest", financeHandler.InvestInProduct)
	protected.POST("/finance/swap", financeHandler.FlashSwap)
	protected.POST("/finance/recharge", financeHandler.CreateRecharge)
	protected.GET("/finance/recharge", financeHandler.ListRecharges)
	protected.POST("/finance/withdraw", financeHandler.CreateWithdraw)
	protected.GET("/finance/withdraw", financeHandler.ListWithdraws)

	// WebSocket
	websocket.SetupWebSocketRoutes(r, priceService)
}
