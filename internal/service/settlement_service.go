package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/queue"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/database"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SettlementService struct {
	repo           repository.PositionRepository
	queue          *queue.SettlementQueue
	balanceService *BalanceService
	priceService   *PriceService
	db             *database.Database
}

func NewSettlementService(repo repository.PositionRepository, q *queue.SettlementQueue, balanceService *BalanceService, priceService *PriceService, db *database.Database) *SettlementService {
	return &SettlementService{
		repo:           repo,
		queue:          q,
		balanceService: balanceService,
		priceService:   priceService,
		db:             db,
	}
}

// ScheduleSettlement enqueues a settlement task for the given position.
func (s *SettlementService) ScheduleSettlement(ctx context.Context, positionID int64) error {
	position, err := s.repo.GetPositionByID(ctx, positionID)
	if err != nil {
		return err
	}
	if position.Status != "ACTIVE" {
		return errors.New("position is not active")
	}
	if !position.SettlementTime.IsZero() && time.Now().Before(position.SettlementTime) {
		return errors.New("settlement already scheduled")
	}
	return s.queue.EnqueueSettlement(positionID)
}

// ProcessSettlement settles a single position:
//   - Profit (close > open for LONG, close < open for SHORT): unfreeze margin + credit amount×80%
//   - Loss: deduct frozen margin (full amount lost)
func (s *SettlementService) ProcessSettlement(ctx context.Context, positionID int64) error {
	position, err := s.repo.GetPositionByID(ctx, positionID)
	if err != nil {
		return err
	}
	if position.Status != "ACTIVE" {
		return errors.New("position is not active")
	}

	currentPrice, err := s.priceService.GetCurrentPrice(position.Symbol)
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
	position.Status = "SETTLED"
	position.SettledAt = &now

	return s.db.Transaction(func(tx *gorm.DB) error {
		// 必须用 tx，确保 position 状态变更和余额变更在同一事务
		if err := s.repo.UpdatePositionTx(ctx, tx, position); err != nil {
			return err
		}
		if isProfit {
			return s.balanceService.SettleProfit(ctx, tx, position.UserID, DefaultChainID, position.TokenSymbol, position.Amount)
		}
		return s.balanceService.SettleLoss(ctx, tx, position.UserID, DefaultChainID, position.TokenSymbol, position.Amount)
	})
}

// AutoSettleExpiredPositions settles all positions whose settlement time has passed.
func (s *SettlementService) AutoSettleExpiredPositions(ctx context.Context) error {
	positions, err := s.repo.GetPositionsBySettlementTime(ctx, time.Now())
	if err != nil {
		return err
	}
	for _, position := range positions {
		if err := s.ProcessSettlement(ctx, position.ID); err != nil {
			log.Printf("Failed to settle position %d: %v", position.ID, err)
			continue
		}
		log.Printf("Successfully settled position %d", position.ID)
	}
	return nil
}

// GetSettlementHistory returns settlement records for the given user.
func (s *SettlementService) GetSettlementHistory(ctx context.Context, userID int64, limit int) ([]*model.Settlement, error) {
	return nil, nil
}
