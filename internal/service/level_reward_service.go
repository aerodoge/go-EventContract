package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/blockchain"
	"github.com/shopspring/decimal"
)

type LevelRewardService struct {
	repo              repository.UserRepository
	rewardRepo        repository.RewardRepository
	blockchainService *blockchain.Service
	rewardConfig      *RewardConfig
}

type RewardConfig struct {
	LevelDifferences map[int]decimal.Decimal // 级差奖励配置
	LevelThresholds  map[int]int64           // 级别门槛
	CommissionRates  map[int]decimal.Decimal // 佣金率配置
}

func NewLevelRewardService(repo repository.UserRepository, rewardRepo repository.RewardRepository, blockchainService *blockchain.Service, config *RewardConfig) *LevelRewardService {
	return &LevelRewardService{
		repo:              repo,
		rewardRepo:        rewardRepo,
		blockchainService: blockchainService,
		rewardConfig:      config,
	}
}

// CalculateLevelDifferenceReward 计算级差奖励
func (s *LevelRewardService) CalculateLevelDifferenceReward(ctx context.Context, referrerID int64, referralID int64) (decimal.Decimal, error) {
	// 获取推荐人和被推荐人的级别
	referrer, err := s.repo.GetUserByID(ctx, referrerID)
	if err != nil {
		return decimal.Zero, err
	}

	referral, err := s.repo.GetUserByID(ctx, referralID)
	if err != nil {
		return decimal.Zero, err
	}

	// 获取级别差
	levelDiff := referrer.UserLevel - referral.UserLevel
	if levelDiff <= 0 {
		return decimal.Zero, nil // 没有级差或被推荐人级别更高
	}

	// 获取级差奖励配置
	reward, exists := s.rewardConfig.LevelDifferences[levelDiff]
	if !exists {
		return decimal.Zero, fmt.Errorf("no reward config for level difference %d", levelDiff)
	}

	return reward, nil
}

// CalculatePeerLevelReward 计算平级超越奖励
func (s *LevelRewardService) CalculatePeerLevelReward(ctx context.Context, referrerID int64, referralID int64) (decimal.Decimal, error) {
	// 获取推荐人和被推荐人的级别
	referrer, err := s.repo.GetUserByID(ctx, referrerID)
	if err != nil {
		return decimal.Zero, err
	}

	referral, err := s.repo.GetUserByID(ctx, referralID)
	if err != nil {
		return decimal.Zero, err
	}

	// 如果被推荐人级别超过推荐人，计算超越奖励
	if referral.UserLevel > referrer.UserLevel {
		// 计算超越的级别数
		overLevel := referral.UserLevel - referrer.UserLevel

		// 获取超越奖励配置（这里可以使用级差奖励的配置或单独配置）
		reward, exists := s.rewardConfig.LevelDifferences[overLevel]
		if !exists {
			return decimal.Zero, fmt.Errorf("no reward config for overtake level %d", overLevel)
		}

		return reward, nil
	}

	return decimal.Zero, nil
}

// DistributeReward 分发奖励
func (s *LevelRewardService) DistributeReward(ctx context.Context, referrerID int64, referralID int64, amount decimal.Decimal, rewardType string) error {
	// 获取推荐人（验证存在性）
	if _, err := s.repo.GetUserByID(ctx, referrerID); err != nil {
		return err
	}

	// 记录奖励交易
	reward := &model.Reward{
		ReferrerID: referrerID,
		ReferralID: referralID,
		Amount:     amount,
		RewardType: rewardType,
		Status:     "COMPLETED",
		CreatedAt:  time.Now(),
	}

	if s.rewardRepo != nil {
		if err := s.rewardRepo.CreateReward(ctx, reward); err != nil {
			log.Printf("Failed to save reward record: %v", err)
		}
	}

	log.Printf("Distributed %s reward: %s to referrer %d for referral %d", rewardType, amount.String(), referrerID, referralID)
	return nil
}

// ProcessRegistrationReward 处理注册奖励
func (s *LevelRewardService) ProcessRegistrationReward(ctx context.Context, referrerID int64, referralID int64) error {
	// 计算级差奖励
	levelDiffReward, err := s.CalculateLevelDifferenceReward(ctx, referrerID, referralID)
	if err != nil {
		return err
	}

	if levelDiffReward.GreaterThan(decimal.Zero) {
		if err := s.DistributeReward(ctx, referrerID, referralID, levelDiffReward, "LEVEL_DIFFERENCE"); err != nil {
			return err
		}
	}

	// 计算平级超越奖励
	peerReward, err := s.CalculatePeerLevelReward(ctx, referrerID, referralID)
	if err != nil {
		return err
	}

	if peerReward.GreaterThan(decimal.Zero) {
		if err := s.DistributeReward(ctx, referrerID, referralID, peerReward, "PEER_LEVEL"); err != nil {
			return err
		}
	}

	return nil
}

// GetReferralTree 获取推荐树
func (s *LevelRewardService) GetReferralTree(ctx context.Context, userID int64, depth int) ([]*model.ReferralNode, error) {
	return s.buildReferralTree(ctx, userID, depth)
}

func (s *LevelRewardService) buildReferralTree(ctx context.Context, userID int64, depth int) ([]*model.ReferralNode, error) {
	if depth <= 0 {
		return nil, nil
	}

	users, err := s.repo.GetUsersByReferrerID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var nodes []*model.ReferralNode
	for _, user := range users {
		node := &model.ReferralNode{
			UserID:        user.ID,
			WalletAddress: user.WalletAddress,
			UserLevel:     user.UserLevel,
			Balance:       user.Balance,
		}

		if depth > 1 {
			children, err := s.buildReferralTree(ctx, user.ID, depth-1)
			if err != nil {
				return nil, err
			}
			node.Children = children
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// GetRewardHistory 获取奖励历史
func (s *LevelRewardService) GetRewardHistory(ctx context.Context, userID int64, limit int) ([]*model.Reward, error) {
	if s.rewardRepo == nil {
		return nil, nil
	}
	return s.rewardRepo.GetRewardsByReferrerID(ctx, userID, limit)
}
