package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/pkg/redis"
)

type SettlementQueue struct {
	redis *redis.RedisClient
}

func NewSettlementQueue(redisClient *redis.RedisClient) *SettlementQueue {
	return &SettlementQueue{redis: redisClient}
}

const settlementQueueKey = "settlement:queue"

// EnqueueSettlement 将结算任务加入队列
func (q *SettlementQueue) EnqueueSettlement(positionID int64) error {
	// 检查队列中是否已存在该任务
	if exists, err := q.redis.SIsMember(context.Background(), settlementQueueKey, positionID); err == nil && exists {
		return errors.New("settlement already in queue")
	}

	// 将任务加入集合
	if err := q.redis.SAdd(context.Background(), settlementQueueKey, positionID); err != nil {
		return err
	}

	// 设置过期时间（24小时）
	if err := q.redis.Expire(context.Background(), settlementQueueKey, 24*time.Hour); err != nil {
		return err
	}

	log.Printf("Enqueued settlement for position %d", positionID)
	return nil
}

// DequeueSettlement 从队列中取出结算任务
func (q *SettlementQueue) DequeueSettlement() (int64, error) {
	// 获取队列中的所有任务
	members, err := q.redis.SMembers(context.Background(), settlementQueueKey)
	if err != nil {
		return 0, err
	}

	if len(members) == 0 {
		return 0, errors.New("no settlement tasks in queue")
	}

	// 取出第一个任务
	positionID, err := q.redis.SPop(context.Background(), settlementQueueKey)
	if err != nil {
		return 0, err
	}

	var id int64
	if err := json.Unmarshal([]byte(positionID), &id); err != nil {
		return 0, err
	}

	return id, nil
}

// ProcessSettlement 处理结算任务
func (q *SettlementQueue) ProcessSettlement(positionID int64) error {
	// 这里应该调用SettlementService来处理结算
	// 实际实现中，这应该是一个后台worker
	log.Printf("Processing settlement for position %d", positionID)
	return nil
}

// GetQueueSize 获取队列大小
func (q *SettlementQueue) GetQueueSize() (int, error) {
	size, err := q.redis.SCard(context.Background(), settlementQueueKey)
	if err != nil {
		return 0, err
	}
	return int(size), nil
}

// ClearQueue 清空队列
func (q *SettlementQueue) ClearQueue() error {
	return q.redis.Del(context.Background(), settlementQueueKey)
}
