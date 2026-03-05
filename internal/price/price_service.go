package price

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/pkg/redis"
	"github.com/shopspring/decimal"
)

type PriceService struct {
	cache       *redis.RedisClient
	dataSources []DataSource
	cfg         *config.Config
}

type DataSource interface {
	GetCurrentPrice(symbol string) (*model.PriceData, error)
	GetKlines(symbol string, interval string, limit int) ([]*model.Kline, error)
	GetPrevKlineClosePrice(symbol string, interval string, endTime time.Time) (decimal.Decimal, error)
	SupportsSymbol(symbol string) bool
}

func NewPriceService(redisClient *redis.RedisClient, cfg *config.Config) *PriceService {
	return &PriceService{
		cache: redisClient,
		cfg:   cfg,
	}
}

func (s *PriceService) AddDataSource(source DataSource) {
	s.dataSources = append(s.dataSources, source)
}

func (s *PriceService) GetCurrentPrice(symbol string) (*model.PriceData, error) {
	priceData, err := s.getFromCache(symbol)
	if err == nil {
		return priceData, nil
	}

	for _, source := range s.dataSources {
		if source.SupportsSymbol(symbol) {
			priceData, err = source.GetCurrentPrice(symbol)
			if err == nil {
				if err := s.cachePrice(symbol, priceData); err != nil {
					log.Printf("Failed to cache price: %v", err)
				}
				return priceData, nil
			}
		}
	}

	return nil, fmt.Errorf("no data source supports symbol: %s", symbol)
}

func (s *PriceService) GetKlines(ctx context.Context, symbol string, interval string, limit int) ([]*model.Kline, error) {
	klines, err := s.getKlinesFromCache(symbol, interval, limit)
	if err == nil {
		return klines, nil
	}

	for _, source := range s.dataSources {
		if source.SupportsSymbol(symbol) {
			klines, err = source.GetKlines(symbol, interval, limit)
			if err == nil {
				if err := s.cacheKlines(symbol, interval, klines); err != nil {
					log.Printf("Failed to cache klines: %v", err)
				}
				return klines, nil
			}
		}
	}

	return nil, fmt.Errorf("no data source supports symbol: %s", symbol)
}

func (s *PriceService) getFromCache(symbol string) (*model.PriceData, error) {
	key := "price:" + symbol
	data, err := s.cache.Get(context.Background(), key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, fmt.Errorf("price not found in cache")
	}

	var priceData model.PriceData
	if err := json.Unmarshal([]byte(data), &priceData); err != nil {
		return nil, err
	}

	return &priceData, nil
}

func (s *PriceService) cachePrice(symbol string, priceData *model.PriceData) error {
	key := "price:" + symbol
	data, err := json.Marshal(priceData)
	if err != nil {
		return err
	}

	return s.cache.Set(context.Background(), key, data, 5*time.Minute)
}

func (s *PriceService) getKlinesFromCache(symbol, interval string, limit int) ([]*model.Kline, error) {
	key := fmt.Sprintf("klines:%s:%s:%d", symbol, interval, limit)
	data, err := s.cache.Get(context.Background(), key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, fmt.Errorf("klines not found in cache")
	}

	var klines []*model.Kline
	if err := json.Unmarshal([]byte(data), &klines); err != nil {
		return nil, err
	}

	return klines, nil
}

func (s *PriceService) cacheKlines(symbol, interval string, klines []*model.Kline) error {
	key := fmt.Sprintf("klines:%s:%s:%d", symbol, interval, len(klines))
	data, err := json.Marshal(klines)
	if err != nil {
		return err
	}

	return s.cache.Set(context.Background(), key, data, 10*time.Minute)
}
