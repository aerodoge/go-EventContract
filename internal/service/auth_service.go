package service

import (
	"context"
	"errors"
	"time"

	"github.com/aerodoge/go-EventContract/internal/cache"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/jwt"
)

type AuthService struct {
	repo           repository.UserRepository
	userCache      cache.UserCache
	jwtManager     *jwt.Manager
	balanceService *BalanceService
}

func NewAuthService(repo repository.UserRepository, userCache cache.UserCache, jwtManager *jwt.Manager, balanceService *BalanceService) *AuthService {
	return &AuthService{
		repo:           repo,
		userCache:      userCache,
		jwtManager:     jwtManager,
		balanceService: balanceService,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	WalletAddress string `json:"wallet_address" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token         string    `json:"token"`
	UserID        int64     `json:"user_id"`
	WalletAddress string    `json:"wallet_address"`
	UserLevel     int       `json:"user_level"`
	ExpiresAt     time.Time `json:"expires_at"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	WalletAddress string `json:"wallet_address" binding:"required"`
	ReferrerCode  string `json:"referrer_code" binding:"omitempty"`
}

// Login 用户登录
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// 检查用户是否存在
	user, err := s.repo.GetUserByWalletAddress(ctx, req.WalletAddress)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	// 生成JWT token
	token, err := s.jwtManager.GenerateToken(user.ID, user.WalletAddress, user.UserLevel)
	if err != nil {
		return nil, err
	}

	// 获取token过期时间
	expiration, err := s.jwtManager.GetTokenExpiration(token)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:         token,
		UserID:        user.ID,
		WalletAddress: user.WalletAddress,
		UserLevel:     user.UserLevel,
		ExpiresAt:     expiration,
	}, nil
}

// Register 用户注册
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*LoginResponse, error) {
	// 检查钱包地址是否已存在
	existingUser, err := s.repo.GetUserByWalletAddress(ctx, req.WalletAddress)
	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.New("wallet address already registered")
	}

	// 创建新用户
	user := &model.User{
		WalletAddress: req.WalletAddress,
		UserLevel:     0,
		UserLevelType: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// 如果有推荐码，设置推荐人
	if req.ReferrerCode != "" {
		referrer, err := s.repo.GetUserByReferrerCode(ctx, req.ReferrerCode)
		if err == nil && referrer != nil {
			user.ReferrerID = &referrer.ID
			user.ReferrerCode = req.ReferrerCode
		}
	}

	// 保存用户
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	// 初始化用户余额
	if err := s.balanceService.InitializeBalance(ctx, user.ID); err != nil {
		return nil, err
	}

	// 生成登录token
	return s.Login(ctx, &LoginRequest{WalletAddress: req.WalletAddress})
}

// GetUserByID 根据ID获取用户
func (s *AuthService) GetUserByID(ctx context.Context, userID int64) (*model.User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

// UpdateUserLevel 更新用户级别
func (s *AuthService) UpdateUserLevel(ctx context.Context, userID int64, level int) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	user.UserLevel = level
	return s.repo.UpdateUser(ctx, user)
}

// GetUserByWalletAddress 根据钱包地址获取用户
func (s *AuthService) GetUserByWalletAddress(ctx context.Context, walletAddress string) (*model.User, error) {
	return s.repo.GetUserByWalletAddress(ctx, walletAddress)
}

// GetUserByReferrerCode 根据推荐码获取用户
func (s *AuthService) GetUserByReferrerCode(ctx context.Context, referrerCode string) (*model.User, error) {
	return s.repo.GetUserByReferrerCode(ctx, referrerCode)
}

// InitializeBalance 初始化用户余额
func (s *AuthService) InitializeBalance(ctx context.Context, userID int64) error {
	return s.balanceService.InitializeBalance(ctx, userID)
}
