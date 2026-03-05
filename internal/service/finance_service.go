package service

import (
	"context"
	"errors"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/shopspring/decimal"
)

type FinanceService struct {
	financeRepo    repository.FinanceRepository
	userRepo       repository.UserRepository
	balanceService *BalanceService
}

func NewFinanceService(financeRepo repository.FinanceRepository, userRepo repository.UserRepository) *FinanceService {
	return &FinanceService{
		financeRepo: financeRepo,
		userRepo:    userRepo,
	}
}

// WithBalanceService 注入余额服务（可选，用于充值/提现操作）
func (s *FinanceService) WithBalanceService(bs *BalanceService) *FinanceService {
	s.balanceService = bs
	return s
}

// ── CoinInfo ──────────────────────────────────────────────────────────────────

func (s *FinanceService) GetCoinInfo(ctx context.Context, id int64) (*model.CoinInfo, error) {
	return s.financeRepo.GetCoinInfo(ctx, id)
}

func (s *FinanceService) ListCoinInfos(ctx context.Context, limit, offset int) ([]*model.CoinInfo, error) {
	return s.financeRepo.ListCoinInfos(ctx, limit, offset)
}

func (s *FinanceService) CreateCoinInfo(ctx context.Context, coin *model.CoinInfo) error {
	return s.financeRepo.CreateCoinInfo(ctx, coin)
}

func (s *FinanceService) UpdateCoinInfo(ctx context.Context, coin *model.CoinInfo) error {
	return s.financeRepo.UpdateCoinInfo(ctx, coin)
}

func (s *FinanceService) DeleteCoinInfo(ctx context.Context, id int64) error {
	return s.financeRepo.DeleteCoinInfo(ctx, id)
}

// ── FinancingProduct ──────────────────────────────────────────────────────────

func (s *FinanceService) GetFinancingProduct(ctx context.Context, id int64) (*model.FinancingProduct, error) {
	return s.financeRepo.GetFinancingProduct(ctx, id)
}

func (s *FinanceService) ListFinancingProducts(ctx context.Context, limit, offset int) ([]*model.FinancingProduct, error) {
	return s.financeRepo.ListFinancingProducts(ctx, limit, offset)
}

type InvestInProductRequest struct {
	UserID      int64           `json:"user_id"`
	ProductID   int64           `json:"product_id"`
	Amount      decimal.Decimal `json:"amount"`
	TokenSymbol string          `json:"token_symbol"`
	ChainID     int             `json:"chain_id"`
}

func (s *FinanceService) InvestInProduct(ctx context.Context, req *InvestInProductRequest) (*model.MemberFinancing, error) {
	product, err := s.financeRepo.GetFinancingProduct(ctx, req.ProductID)
	if err != nil {
		return nil, errors.New("product not found")
	}
	if req.Amount.LessThan(product.MinAmount) || req.Amount.GreaterThan(product.MaxAmount) {
		return nil, errors.New("investment amount out of range")
	}

	tokenSymbol := req.TokenSymbol
	if tokenSymbol == "" {
		tokenSymbol = DefaultTokenSymbol
	}
	chainID := req.ChainID
	if chainID == 0 {
		chainID = DefaultChainID
	}

	// 检查并扣除可用余额
	if s.balanceService != nil {
		avail, err := s.balanceService.GetAvailableBalance(ctx, nil, req.UserID, chainID, tokenSymbol)
		if err != nil {
			return nil, err
		}
		if avail.LessThan(req.Amount) {
			return nil, errors.New("insufficient available balance")
		}
		if err := s.balanceService.AddBalance(ctx, nil, req.UserID, chainID, tokenSymbol, req.Amount.Neg()); err != nil {
			return nil, err
		}
	}

	financing := &model.MemberFinancing{
		UserID:       req.UserID,
		ProductID:    req.ProductID,
		Amount:       req.Amount,
		Period:       product.Period,
		IncomeRatio:  product.IncomeRatio,
		OutputDay:    time.Now().AddDate(0, 0, product.Period).Day(),
		OutputAmount: req.Amount.Mul(product.IncomeRatio).Add(req.Amount),
		Status:       1,
	}

	if err := s.financeRepo.CreateMemberFinancing(ctx, financing); err != nil {
		return nil, err
	}
	return financing, nil
}

// ── FlashSwap ─────────────────────────────────────────────────────────────────

type FlashSwapRequest struct {
	UserID      int64           `json:"user_id"`
	SwapType    int             `json:"swap_type"` // 0=USDT→平台币, 1=平台币→USDT
	Amount      decimal.Decimal `json:"amount"`
	TokenSymbol string          `json:"token_symbol"`
	ChainID     int             `json:"chain_id"`
}

func (s *FinanceService) FlashSwap(ctx context.Context, req *FlashSwapRequest) (*model.FlashSwapRecord, error) {
	tokenSymbol := req.TokenSymbol
	if tokenSymbol == "" {
		tokenSymbol = DefaultTokenSymbol
	}
	chainID := req.ChainID
	if chainID == 0 {
		chainID = DefaultChainID
	}

	poundage := req.Amount.Mul(decimal.NewFromFloat(0.001))
	actualAmount := req.Amount.Sub(poundage)

	var beforeValue string
	if s.balanceService != nil {
		avail, err := s.balanceService.GetAvailableBalance(ctx, nil, req.UserID, chainID, tokenSymbol)
		if err != nil {
			return nil, err
		}
		if req.SwapType == 0 && avail.LessThan(req.Amount) {
			return nil, errors.New("insufficient available balance")
		}
		beforeValue = avail.String()
		// 扣除来源代币
		if err := s.balanceService.AddBalance(ctx, nil, req.UserID, chainID, tokenSymbol, req.Amount.Neg()); err != nil {
			return nil, err
		}
	}

	record := &model.FlashSwapRecord{
		UserID:      req.UserID,
		SwapType:    &req.SwapType,
		BeforeValue: beforeValue,
		AfterValue:  actualAmount.String(),
		Poundage:    poundage,
	}
	if err := s.financeRepo.CreateFlashSwapRecord(ctx, record); err != nil {
		return nil, err
	}
	return record, nil
}

// ── Recharge ──────────────────────────────────────────────────────────────────

type CreateRechargeRequest struct {
	UserID      int64           `json:"user_id"`
	FromAddress string          `json:"from_address"`
	ToAddress   string          `json:"to_address"`
	TokenSymbol string          `json:"token_symbol"`
	ChainID     int             `json:"chain_id"`
	Value       decimal.Decimal `json:"value"`
	Hash        string          `json:"hash"`
}

func (s *FinanceService) CreateRecharge(ctx context.Context, req *CreateRechargeRequest) (*model.RechargeRecord, error) {
	record := &model.RechargeRecord{
		UserID:      req.UserID,
		FromAddress: req.FromAddress,
		ToAddress:   req.ToAddress,
		TokenSymbol: req.TokenSymbol,
		Value:       req.Value,
		Hash:        req.Hash,
		Status:      0, // pending
	}
	if err := s.financeRepo.CreateRechargeRecord(ctx, record); err != nil {
		return nil, err
	}
	return record, nil
}

// ConfirmRecharge 充值上链确认，入账余额
func (s *FinanceService) ConfirmRecharge(ctx context.Context, recordID int64, hash string) (*model.RechargeRecord, error) {
	record, err := s.financeRepo.GetRechargeRecord(ctx, recordID)
	if err != nil {
		return nil, err
	}
	if record.Status != 0 {
		return nil, errors.New("recharge already processed")
	}

	record.Hash = hash
	record.Status = 1
	if err := s.financeRepo.UpdateRechargeRecord(ctx, record); err != nil {
		return nil, err
	}

	chainID := DefaultChainID
	if s.balanceService != nil {
		_ = s.balanceService.Recharge(ctx, nil, record.UserID, chainID, record.TokenSymbol, record.Value, record.ID)
	}
	return record, nil
}

func (s *FinanceService) ListRechargeRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.RechargeRecord, error) {
	return s.financeRepo.ListRechargeRecords(ctx, userID, limit, offset)
}

// ── Withdraw ──────────────────────────────────────────────────────────────────

type CreateWithdrawRequest struct {
	UserID      int64           `json:"user_id"`
	Address     string          `json:"address"`
	TokenSymbol string          `json:"token_symbol"`
	ChainID     int             `json:"chain_id"`
	Value       decimal.Decimal `json:"value"`
}

func (s *FinanceService) CreateWithdraw(ctx context.Context, req *CreateWithdrawRequest) (*model.WithdrawRecord, error) {
	tokenSymbol := req.TokenSymbol
	if tokenSymbol == "" {
		tokenSymbol = DefaultTokenSymbol
	}
	chainID := req.ChainID
	if chainID == 0 {
		chainID = DefaultChainID
	}

	poundage := req.Value.Mul(decimal.NewFromFloat(0.001))
	actualValue := req.Value.Sub(poundage)

	// 检查余额，先冻结（等待审核通过再真正扣款）
	if s.balanceService != nil {
		if err := s.balanceService.FreezeBalance(ctx, nil, req.UserID, chainID, tokenSymbol, req.Value); err != nil {
			return nil, err
		}
	}

	auditStatus := 0
	hashStatus := 0
	record := &model.WithdrawRecord{
		UserID:      req.UserID,
		Address:     req.Address,
		TokenSymbol: tokenSymbol,
		Value:       req.Value,
		Poundage:    poundage,
		ActualValue: actualValue,
		AuditStatus: &auditStatus,
		HashStatus:  &hashStatus,
	}
	if err := s.financeRepo.CreateWithdrawRecord(ctx, record); err != nil {
		// 回滚冻结
		if s.balanceService != nil {
			_ = s.balanceService.UnfreezeBalance(ctx, nil, req.UserID, chainID, tokenSymbol, req.Value)
		}
		return nil, err
	}
	return record, nil
}

// ApproveWithdraw 审核通过：真正扣款
func (s *FinanceService) ApproveWithdraw(ctx context.Context, recordID int64, hash string) (*model.WithdrawRecord, error) {
	record, err := s.financeRepo.GetWithdrawRecord(ctx, recordID)
	if err != nil {
		return nil, err
	}
	if record.AuditStatus == nil || *record.AuditStatus != 0 {
		return nil, errors.New("withdraw already processed")
	}

	approved := 1
	record.AuditStatus = &approved
	record.Hash = hash
	if err := s.financeRepo.UpdateWithdrawRecord(ctx, record); err != nil {
		return nil, err
	}

	if s.balanceService != nil {
		chainID := DefaultChainID
		_ = s.balanceService.Withdraw(ctx, nil, record.UserID, chainID, record.TokenSymbol, record.Value, record.ID)
	}
	return record, nil
}

// RejectWithdraw 审核拒绝：解冻
func (s *FinanceService) RejectWithdraw(ctx context.Context, recordID int64, reason string) (*model.WithdrawRecord, error) {
	record, err := s.financeRepo.GetWithdrawRecord(ctx, recordID)
	if err != nil {
		return nil, err
	}
	if record.AuditStatus == nil || *record.AuditStatus != 0 {
		return nil, errors.New("withdraw already processed")
	}

	rejected := 2
	record.AuditStatus = &rejected
	record.FailedReason = reason
	if err := s.financeRepo.UpdateWithdrawRecord(ctx, record); err != nil {
		return nil, err
	}

	if s.balanceService != nil {
		chainID := DefaultChainID
		_ = s.balanceService.UnfreezeBalance(ctx, nil, record.UserID, chainID, record.TokenSymbol, record.Value)
	}
	return record, nil
}

func (s *FinanceService) ListWithdrawRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.WithdrawRecord, error) {
	return s.financeRepo.ListWithdrawRecords(ctx, userID, limit, offset)
}
