package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/internal/cache"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
)

type UserService struct {
	repo      repository.UserRepository
	userCache cache.UserCache
}

func NewUserService(repo repository.UserRepository, userCache cache.UserCache) *UserService {
	return &UserService{
		repo:      repo,
		userCache: userCache,
	}
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	// 尝试从缓存获取
	user, err := s.userCache.Get(ctx, id)
	if err == nil {
		return user, nil
	}

	// 从数据库获取
	user, err = s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 存入缓存
	if err := s.userCache.Set(ctx, id, user); err != nil {
		log.Printf("Failed to cache user: %v", err)
	}

	return user, nil
}

func (s *UserService) GetUserByWalletAddress(ctx context.Context, address string) (*model.User, error) {
	// 尝试从缓存获取
	user, err := s.userCache.GetByWalletAddress(ctx, address)
	if err == nil {
		return user, nil
	}

	// 从数据库获取
	user, err = s.repo.GetUserByWalletAddress(ctx, address)
	if err != nil {
		return nil, err
	}

	// 存入缓存
	if err := s.userCache.Set(ctx, user.ID, user); err != nil {
		log.Printf("Failed to cache user: %v", err)
	}

	return user, nil
}

func (s *UserService) CreateUser(ctx context.Context, walletAddress string) (*model.User, error) {
	// 检查用户是否已存在
	_, err := s.repo.GetUserByWalletAddress(ctx, walletAddress)
	if err == nil {
		return nil, errors.New("user already exists")
	}

	// 创建新用户
	user := &model.User{
		WalletAddress: walletAddress,
		UserLevel:     0,
		UserLevelType: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	// 生成邀请码
	user.ReferrerCode = generateReferrerCode(user.ID)

	// 更新邀请码
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	// 存入缓存
	if err := s.userCache.Set(ctx, user.ID, user); err != nil {
		log.Printf("Failed to cache user: %v", err)
	}

	return user, nil
}

func (s *UserService) UpdateUserLevel(ctx context.Context, id int64, level int) error {
	if err := s.repo.UpdateUserLevel(ctx, id, level); err != nil {
		return err
	}

	// 更新缓存
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.userCache.Set(ctx, id, user); err != nil {
		log.Printf("Failed to cache user: %v", err)
	}

	return nil
}

func (s *UserService) CreateUserWithReferrer(ctx context.Context, walletAddress, referrerCode string) (*model.User, error) {
	user := &model.User{
		WalletAddress: walletAddress,
		UserLevel:     0,
		UserLevelType: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// 查找推荐人
	if referrerCode != "" {
		referrer, err := s.repo.GetUserByReferrerCode(ctx, referrerCode)
		if err == nil {
			user.ReferrerID = &referrer.ID
		}
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	user.ReferrerCode = generateReferrerCode(user.ID)
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	if err := s.userCache.Set(ctx, user.ID, user); err != nil {
		log.Printf("Failed to cache user: %v", err)
	}

	return user, nil
}

func generateReferrerCode(userID int64) string {
	return fmt.Sprintf("REF%d%s", userID, time.Now().Format("0601"))
}
