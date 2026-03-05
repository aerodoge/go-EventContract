package service

import (
	"context"
	"errors"
	"time"

	"github.com/aerodoge/go-EventContract/internal/cache"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/database"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// timeframeMinutes maps timeframe string to minutes
var timeframeMinutes = map[string]int{
	"1m":  1,
	"5m":  5,
	"15m": 15,
	"30m": 30,
	"1h":  60,
	"4h":  240,
	"1d":  1440,
}

// openPositionTimeframes 允许开仓的时间周期
var openPositionTimeframes = map[string]bool{
	"1m":  true,
	"5m":  true,
	"15m": true,
	"1h":  true,
}

// nonCryptoTypes 非加密货币类型（需要检查交易时间）
var nonCryptoTypes = map[int]bool{
	1: true, // forex
	2: true, // commodity
}

type PositionService struct {
	repo            repository.PositionRepository
	coinRepo        repository.FinanceRepository
	balanceService  *BalanceService
	slippageService *SlippageService
	PriceService    *PriceService
	cache           *cache.PositionCache
	db              *database.Database
}

func NewPositionService(
	repo repository.PositionRepository,
	balanceService *BalanceService,
	priceService *PriceService,
	positionCache *cache.PositionCache,
	db *database.Database,
) *PositionService {
	return &PositionService{
		repo:           repo,
		balanceService: balanceService,
		PriceService:   priceService,
		cache:          positionCache,
		db:             db,
	}
}

// WithSlippageService 注入滑点服务（可选）
func (s *PositionService) WithSlippageService(ss *SlippageService) *PositionService {
	s.slippageService = ss
	return s
}

// WithCoinRepo 注入 CoinInfo 仓库（用于市场时间检查）
func (s *PositionService) WithCoinRepo(r repository.FinanceRepository) *PositionService {
	s.coinRepo = r
	return s
}

type CreatePositionRequest struct {
	UserID          int64           `json:"user_id"`
	Symbol          string          `json:"symbol"`
	Direction       string          `json:"direction"`
	OpenPrice       decimal.Decimal `json:"open_price"` // 市场原始价，滑点在服务层处理
	Amount          decimal.Decimal `json:"amount"`
	TokenSymbol     string          `json:"token_symbol"`
	Timeframe       string          `json:"timeframe"`
	Type            int             `json:"type"`
	AIPredictionRef string          `json:"ai_prediction_ref"`
}

// GetPositionsFilter 持仓列表过滤条件
type GetPositionsFilter struct {
	Status string // "ACTIVE", "SETTLED", "CLOSED", "" = 全部
	Type   *int   // 0=普通, 1=AI预测, nil=全部
	Page   int    // 从1开始
	Limit  int    // 每页数量，默认20
}

// calculateSettlementTime 计算下一个 K 线边界时间（UTC）
func calculateSettlementTime(createdAt time.Time, timeframe string) (time.Time, error) {
	minutes, ok := timeframeMinutes[timeframe]
	if !ok {
		return time.Time{}, errors.New("invalid timeframe: " + timeframe)
	}

	utc := createdAt.UTC()
	if timeframe == "1d" {
		return time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC), nil
	}

	epoch := time.Unix(0, 0).UTC()
	totalMinutes := int(utc.Sub(epoch).Minutes())
	nextPeriodMinutes := ((totalMinutes / minutes) + 1) * minutes
	return epoch.Add(time.Duration(nextPeriodMinutes) * time.Minute), nil
}

// checkMarketTradingTime 检查外汇/大宗商品交易时间（UTC 00:00-20:00）
func (s *PositionService) checkMarketTradingTime(ctx context.Context, symbol string) error {
	if s.coinRepo == nil {
		return nil
	}
	coin, err := s.coinRepo.GetCoinInfoBySymbol(ctx, symbol)
	if err != nil {
		// symbol 不在 coin_info 里（可能是新品种），不阻断
		return nil
	}
	if coin.Type != nil && nonCryptoTypes[*coin.Type] {
		hour := time.Now().UTC().Hour()
		if hour >= 20 {
			return errors.New("market is closed: trading hours are UTC 00:00-20:00")
		}
	}
	return nil
}

func (s *PositionService) CreatePosition(ctx context.Context, req *CreatePositionRequest) (*model.Position, error) {
	if req.UserID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("amount must be positive")
	}
	if _, ok := timeframeMinutes[req.Timeframe]; !ok {
		return nil, errors.New("invalid timeframe: " + req.Timeframe)
	}
	if !openPositionTimeframes[req.Timeframe] {
		return nil, errors.New("timeframe not available for opening positions")
	}
	if req.Direction != "LONG" && req.Direction != "SHORT" {
		return nil, errors.New("direction must be LONG or SHORT")
	}

	// 市场时间检查（外汇/大宗商品）
	if err := s.checkMarketTradingTime(ctx, req.Symbol); err != nil {
		return nil, err
	}

	tokenSymbol := req.TokenSymbol
	if tokenSymbol == "" {
		tokenSymbol = DefaultTokenSymbol
	}

	// 应用滑点
	openPrice := req.OpenPrice
	if s.slippageService != nil {
		adjusted, err := s.slippageService.ApplySlippage(
			ctx, req.Symbol, req.Direction, tokenSymbol, req.Type, req.Amount, req.OpenPrice,
		)
		if err == nil {
			openPrice = adjusted
		}
	}

	settlementTime, err := calculateSettlementTime(time.Now(), req.Timeframe)
	if err != nil {
		return nil, err
	}

	var position *model.Position

	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.balanceService.FreezeBalance(ctx, tx, req.UserID, DefaultChainID, tokenSymbol, req.Amount); err != nil {
			return err
		}

		now := time.Now()
		position = &model.Position{
			UserID:          req.UserID,
			Symbol:          req.Symbol,
			Direction:       req.Direction,
			OpenPrice:       openPrice,
			Amount:          req.Amount,
			TokenSymbol:     tokenSymbol,
			Timeframe:       req.Timeframe,
			Type:            req.Type,
			AIPredictionRef: req.AIPredictionRef,
			Status:          "ACTIVE",
			SettlementTime:  settlementTime,
			CreatedAt:       now,
		}
		return s.repo.CreatePosition(ctx, position)
	})
	if txErr != nil {
		return nil, txErr
	}

	return position, nil
}

// GetPositions 支持分页和过滤
func (s *PositionService) GetPositions(ctx context.Context, userID int64, status string) ([]*model.Position, error) {
	return s.repo.GetPositions(ctx, userID, status)
}

// GetPositionsWithFilter 带分页过滤的持仓查询
func (s *PositionService) GetPositionsWithFilter(ctx context.Context, userID int64, filter GetPositionsFilter) ([]*model.Position, int64, error) {
	return s.repo.GetPositionsWithFilter(ctx, userID, filter.Status, filter.Type, filter.Page, filter.Limit)
}

func (s *PositionService) GetPositionByID(ctx context.Context, id int64) (*model.Position, error) {
	return s.repo.GetPositionByID(ctx, id)
}

// ClosePosition 手动平仓，P&L：盈利=amount×80%，亏损=全部亏损
func (s *PositionService) ClosePosition(ctx context.Context, positionID int64) error {
	position, err := s.repo.GetPositionByID(ctx, positionID)
	if err != nil {
		return err
	}
	if position.Status != "ACTIVE" {
		return errors.New("position is not active")
	}

	currentPrice, err := s.PriceService.GetCurrentPrice(position.Symbol)
	if err != nil {
		return err
	}

	isProfit := calculateIsProfit(position.Direction, position.OpenPrice, currentPrice.Price)
	var profitLoss decimal.Decimal
	if isProfit {
		profitLoss = position.Amount.Mul(decimal.NewFromFloat(0.8))
	} else {
		profitLoss = position.Amount.Neg()
	}

	now := time.Now()
	position.ClosePrice = &currentPrice.Price
	position.ProfitLoss = &profitLoss
	position.Status = "CLOSED"
	position.SettledAt = &now

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdatePositionTx(ctx, tx, position); err != nil {
			return err
		}
		if isProfit {
			return s.balanceService.SettleProfit(ctx, tx, position.UserID, DefaultChainID, position.TokenSymbol, position.Amount)
		}
		return s.balanceService.SettleLoss(ctx, tx, position.UserID, DefaultChainID, position.TokenSymbol, position.Amount)
	})
}

// calculateIsProfit 判断是否盈利
func calculateIsProfit(direction string, openPrice, closePrice decimal.Decimal) bool {
	if direction == "LONG" {
		return closePrice.GreaterThan(openPrice)
	}
	return closePrice.LessThan(openPrice)
}

func (s *PositionService) CalculateProfitLoss(position *model.Position, currentPrice decimal.Decimal) (decimal.Decimal, error) {
	isProfit := calculateIsProfit(position.Direction, position.OpenPrice, currentPrice)
	if isProfit {
		return position.Amount.Mul(decimal.NewFromFloat(0.8)), nil
	}
	return position.Amount.Neg(), nil
}
