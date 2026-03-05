package service

import (
	"context"
	"errors"
	"time"

	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/database"
	pkgredis "github.com/aerodoge/go-EventContract/pkg/redis"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const DefaultChainID = 1
const DefaultTokenSymbol = "TAKER"

// TradeType 余额流水类型
const (
	TradeTypeIncome  = 0 // 收入
	TradeTypeExpense = 1 // 支出
)

// TradeItem 余额流水来源
const (
	TradeItemFreeze    = 1 // 冻结保证金
	TradeItemUnfreeze  = 2 // 解冻（盈利退回）
	TradeItemProfit    = 3 // 盈利入账
	TradeItemLoss      = 4 // 亏损扣除
	TradeItemRecharge  = 5 // 充值
	TradeItemWithdraw  = 6 // 提现
	TradeItemInit      = 7 // 初始化赠送
)

type BalanceService struct {
	balanceRepo repository.UserBalanceRepository
	db          *database.Database
}

func NewBalanceService(db *database.Database, redisClient *pkgredis.RedisClient, cfg *config.Config) *BalanceService {
	return &BalanceService{
		balanceRepo: repository.NewUserBalanceRepository(db.DB),
		db:          db,
	}
}

// InitializeBalance 新用户注册时初始化余额（赠送1000 TAKER）
func (s *BalanceService) InitializeBalance(ctx context.Context, userID int64) error {
	balance, err := s.balanceRepo.GetOrCreateBalance(ctx, nil, userID, DefaultChainID, DefaultTokenSymbol, "")
	if err != nil {
		return err
	}
	if balance.Balance.IsZero() && balance.FrozenBalance.IsZero() {
		amount := decimal.NewFromInt(1000)
		if err := s.balanceRepo.AddBalance(ctx, nil, userID, DefaultChainID, DefaultTokenSymbol, amount); err != nil {
			return err
		}
		s.writeLog(ctx, nil, userID, DefaultChainID, DefaultTokenSymbol,
			TradeTypeIncome, TradeItemInit, amount, balance.Balance, balance.Balance.Add(amount),
			"初始化赠送", nil)
	}
	return nil
}

// GetUserBalances 获取用户所有代币余额记录
func (s *BalanceService) GetUserBalances(ctx context.Context, userID int64) ([]*model.UserBalance, error) {
	return s.balanceRepo.GetUserBalances(ctx, nil, userID)
}

// GetAvailableBalance 获取用户指定代币的可用余额（balance - frozen_balance）
func (s *BalanceService) GetAvailableBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string) (decimal.Decimal, error) {
	balance, err := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err != nil {
		return decimal.Zero, err
	}
	return balance.Balance.Sub(balance.FrozenBalance), nil
}

// FreezeBalance 冻结余额（开仓保证金）
func (s *BalanceService) FreezeBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal) error {
	balance, err := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err != nil {
		return err
	}
	available := balance.Balance.Sub(balance.FrozenBalance)
	if available.LessThan(amount) {
		return errors.New("insufficient available balance")
	}
	if err := s.balanceRepo.FreezeBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeExpense, TradeItemFreeze, amount,
		balance.Balance, balance.Balance, // 冻结不影响 balance 总额
		"开仓冻结保证金", nil)
	return nil
}

// UnfreezeBalance 解冻余额
func (s *BalanceService) UnfreezeBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal) error {
	balance, _ := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err := s.balanceRepo.UnfreezeBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	if balance != nil {
		s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
			TradeTypeIncome, TradeItemUnfreeze, amount,
			balance.Balance, balance.Balance,
			"解冻保证金", nil)
	}
	return nil
}

// AddBalance 增加余额（充值/奖励）
func (s *BalanceService) AddBalance(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal) error {
	balance, _ := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err := s.balanceRepo.AddBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	before := decimal.Zero
	if balance != nil {
		before = balance.Balance
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeIncome, TradeItemRecharge, amount,
		before, before.Add(amount), "入账", nil)
	return nil
}

// SettleProfit 盈利结算：解冻保证金 + 增加利润（amount × 80%）
func (s *BalanceService) SettleProfit(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal) error {
	profit := amount.Mul(decimal.NewFromFloat(0.8))
	balance, _ := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")

	if err := s.balanceRepo.UnfreezeBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	if err := s.balanceRepo.AddBalance(ctx, tx, userID, chainID, tokenSymbol, profit); err != nil {
		return err
	}

	before := decimal.Zero
	if balance != nil {
		before = balance.Balance
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeIncome, TradeItemProfit, profit,
		before, before.Add(profit), "结算盈利", nil)
	return nil
}

// SettleLoss 亏损结算：扣除冻结的保证金（全部亏损）
func (s *BalanceService) SettleLoss(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal) error {
	balance, _ := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err := s.balanceRepo.DeductBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	before := decimal.Zero
	if balance != nil {
		before = balance.Balance
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeExpense, TradeItemLoss, amount,
		before, before.Sub(amount), "结算亏损", nil)
	return nil
}

// Recharge 充值入账（充值审核通过后调用）
func (s *BalanceService) Recharge(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal, sourceID int64) error {
	balance, _ := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err := s.balanceRepo.AddBalance(ctx, tx, userID, chainID, tokenSymbol, amount); err != nil {
		return err
	}
	before := decimal.Zero
	if balance != nil {
		before = balance.Balance
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeIncome, TradeItemRecharge, amount,
		before, before.Add(amount), "充值到账", &sourceID)
	return nil
}

// Withdraw 提现扣款（提现审核通过时调用）
func (s *BalanceService) Withdraw(ctx context.Context, tx *gorm.DB, userID int64, chainID int, tokenSymbol string, amount decimal.Decimal, sourceID int64) error {
	balance, err := s.balanceRepo.GetOrCreateBalance(ctx, tx, userID, chainID, tokenSymbol, "")
	if err != nil {
		return err
	}
	available := balance.Balance.Sub(balance.FrozenBalance)
	if available.LessThan(amount) {
		return errors.New("insufficient available balance for withdrawal")
	}
	if err := s.balanceRepo.AddBalance(ctx, tx, userID, chainID, tokenSymbol, amount.Neg()); err != nil {
		return err
	}
	s.writeLog(ctx, tx, userID, chainID, tokenSymbol,
		TradeTypeExpense, TradeItemWithdraw, amount,
		balance.Balance, balance.Balance.Sub(amount), "提现扣款", &sourceID)
	return nil
}

// writeLog 异步写余额流水（写失败不影响主流程）
func (s *BalanceService) writeLog(
	ctx context.Context, tx *gorm.DB,
	userID int64, chainID int, tokenSymbol string,
	tradeType, tradeItem int,
	value, before, after decimal.Decimal,
	title string, sourceID *int64,
) {
	db := s.db.DB
	if tx != nil {
		db = tx
	}
	log := &model.UserBalanceLog{
		UserID:        userID,
		ChainID:       chainID,
		TokenSymbol:   tokenSymbol,
		TradeType:     tradeType,
		TradeItem:     tradeItem,
		Value:         value,
		BeforeBalance: before,
		AfterBalance:  after,
		Title:         title,
		SourceID:      sourceID,
		CreatedAt:     time.Now(),
	}
	// 忽略日志写入错误，不影响主业务
	_ = db.WithContext(ctx).Create(log).Error
}
