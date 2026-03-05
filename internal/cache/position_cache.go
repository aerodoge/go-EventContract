package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/pkg/redis"
)

type PositionCache struct {
	redis *redis.RedisClient
}

func NewPositionCache(redisClient *redis.RedisClient) *PositionCache {
	return &PositionCache{redis: redisClient}
}

const positionCachePrefix = "position:"

func (c *PositionCache) GetPosition(ctx context.Context, positionID int64) (*model.Position, error) {
	key := positionCachePrefix + fmt.Sprintf("%d", positionID)
	data, err := c.redis.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, errors.New("position not found in cache")
	}

	var position model.Position
	if err := json.Unmarshal([]byte(data), &position); err != nil {
		return nil, err
	}

	return &position, nil
}

func (c *PositionCache) SetPosition(ctx context.Context, position *model.Position) error {
	key := positionCachePrefix + fmt.Sprintf("%d", position.ID)
	data, err := json.Marshal(position)
	if err != nil {
		return err
	}

	return c.redis.Set(ctx, key, data, 24*time.Hour)
}

func (c *PositionCache) DeletePosition(ctx context.Context, positionID int64) error {
	key := positionCachePrefix + fmt.Sprintf("%d", positionID)
	return c.redis.Del(ctx, key)
}

func (c *PositionCache) GetPositionsByUserID(ctx context.Context, userID int64) ([]*model.Position, error) {
	return nil, nil
}

func (c *PositionCache) InvalidatePosition(ctx context.Context, positionID int64) error {
	return c.DeletePosition(ctx, positionID)
}
