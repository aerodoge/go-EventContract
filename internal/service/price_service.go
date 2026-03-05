package service

import (
	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/price"
	pkgredis "github.com/aerodoge/go-EventContract/pkg/redis"
)

// PriceService is an alias for price.PriceService, making it accessible in the service layer.
type PriceService = price.PriceService

func NewPriceService(redisClient *pkgredis.RedisClient, cfg *config.Config) *PriceService {
	return price.NewPriceService(redisClient, cfg)
}
