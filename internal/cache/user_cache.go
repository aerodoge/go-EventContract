package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	goredis "github.com/go-redis/redis/v8"
	pkgredis "github.com/aerodoge/go-EventContract/pkg/redis"
)

type UserCache interface {
	Get(ctx context.Context, id int64) (*model.User, error)
	GetByWalletAddress(ctx context.Context, address string) (*model.User, error)
	Set(ctx context.Context, id int64, user *model.User) error
	Delete(ctx context.Context, id int64) error
}

type userCache struct {
	redis *pkgredis.RedisClient
}

func NewUserCache(r *pkgredis.RedisClient) UserCache {
	return &userCache{redis: r}
}

func (c *userCache) Get(ctx context.Context, id int64) (*model.User, error) {
	data, err := c.redis.Get(ctx, getUserCacheKey(id))
	if err == goredis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user := &model.User{}
	if err := decodeUser(data, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (c *userCache) GetByWalletAddress(ctx context.Context, address string) (*model.User, error) {
	data, err := c.redis.HGet(ctx, getUserByWalletCacheKey(), address)
	if err == goredis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user := &model.User{}
	if err := decodeUser(data, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (c *userCache) Set(ctx context.Context, id int64, user *model.User) error {
	data, err := encodeUser(user)
	if err != nil {
		return err
	}

	// 同时写 id 索引和钱包地址索引
	if err := c.redis.Set(ctx, getUserCacheKey(id), data, 24*time.Hour); err != nil {
		return err
	}
	return c.redis.HSet(ctx, getUserByWalletCacheKey(), user.WalletAddress, data)
}

func (c *userCache) Delete(ctx context.Context, id int64) error {
	return c.redis.Del(ctx, getUserCacheKey(id))
}

func getUserCacheKey(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

func getUserByWalletCacheKey() string {
	return "user:wallet"
}

func encodeUser(user *model.User) (string, error) {
	b, err := json.Marshal(user)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decodeUser(data string, user *model.User) error {
	return json.Unmarshal([]byte(data), user)
}
