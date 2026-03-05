package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aerodoge/go-EventContract/internal/api"
	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/middleware"
	"github.com/aerodoge/go-EventContract/internal/price"
	"github.com/aerodoge/go-EventContract/internal/queue"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/aerodoge/go-EventContract/pkg/database"
	pkgredis "github.com/aerodoge/go-EventContract/pkg/redis"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// ── 基础设施 ──────────────────────────────────────────────────────────────
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	redisClient, err := pkgredis.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize redis: %v", err)
	}
	defer redisClient.Close()

	// ── 共享服务（单例，main 和 router 共用同一实例）────────────────────────
	balanceService := service.NewBalanceService(db, redisClient, cfg)
	priceService := service.NewPriceService(redisClient, cfg)

	// 注册价格数据源
	// Binance Futures：负责加密货币 (BTCUSDT / ETHUSDT 等)
	priceService.AddDataSource(price.NewBinanceDataSource(cfg))
	// Tiingo：负责外汇和大宗商品 (EURUSD / XAUUSD 等)；需在 config 中配置 tiingo_api_token
	if cfg.PriceEngine.TiingoAPIToken != "" {
		priceService.AddDataSource(price.NewTiingoDataSource(cfg))
	}

	// ── 结算后台服务 ────────────────────────────────────────────────────────
	settlementQueue := queue.NewSettlementQueue(redisClient)
	settlementService := service.NewSettlementService(
		repository.NewPositionRepository(db.DB),
		settlementQueue,
		balanceService,
		priceService,
		db,
	)
	go runAutoSettlement(settlementService)

	// ── HTTP 服务 ─────────────────────────────────────────────────────────────
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.ErrorHandler())

	// 将共享服务传给 router，避免重复创建
	api.SetupRoutes(r, db, redisClient, cfg)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	log.Printf("Server started on port %d", cfg.Server.Port)

	// ── 优雅关闭 ─────────────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped gracefully")
}

// runAutoSettlement 每分钟扫描到期持仓并结算
func runAutoSettlement(svc *service.SettlementService) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
		if err := svc.AutoSettleExpiredPositions(ctx); err != nil {
			log.Printf("[settlement] error: %v", err)
		}
		cancel()
	}
}
