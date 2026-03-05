package repository

import (
	"context"

	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/gorm"
)

type FinanceRepository interface {
	// CoinInfo
	GetCoinInfo(ctx context.Context, id int64) (*model.CoinInfo, error)
	GetCoinInfoBySymbol(ctx context.Context, symbol string) (*model.CoinInfo, error)
	ListCoinInfos(ctx context.Context, limit, offset int) ([]*model.CoinInfo, error)
	CreateCoinInfo(ctx context.Context, coin *model.CoinInfo) error
	UpdateCoinInfo(ctx context.Context, coin *model.CoinInfo) error
	DeleteCoinInfo(ctx context.Context, id int64) error

	// FinancingProduct
	GetFinancingProduct(ctx context.Context, id int64) (*model.FinancingProduct, error)
	ListFinancingProducts(ctx context.Context, limit, offset int) ([]*model.FinancingProduct, error)
	CreateFinancingProduct(ctx context.Context, product *model.FinancingProduct) error
	UpdateFinancingProduct(ctx context.Context, product *model.FinancingProduct) error

	// MemberFinancing
	GetMemberFinancing(ctx context.Context, id int64) (*model.MemberFinancing, error)
	ListMemberFinancings(ctx context.Context, userID int64, limit, offset int) ([]*model.MemberFinancing, error)
	CreateMemberFinancing(ctx context.Context, financing *model.MemberFinancing) error
	UpdateMemberFinancing(ctx context.Context, financing *model.MemberFinancing) error

	// FlashSwapRecord
	GetFlashSwapRecord(ctx context.Context, id int64) (*model.FlashSwapRecord, error)
	ListFlashSwapRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.FlashSwapRecord, error)
	CreateFlashSwapRecord(ctx context.Context, record *model.FlashSwapRecord) error

	// RechargeRecord
	GetRechargeRecord(ctx context.Context, id int64) (*model.RechargeRecord, error)
	ListRechargeRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.RechargeRecord, error)
	CreateRechargeRecord(ctx context.Context, record *model.RechargeRecord) error
	UpdateRechargeRecord(ctx context.Context, record *model.RechargeRecord) error

	// WithdrawRecord
	GetWithdrawRecord(ctx context.Context, id int64) (*model.WithdrawRecord, error)
	ListWithdrawRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.WithdrawRecord, error)
	CreateWithdrawRecord(ctx context.Context, record *model.WithdrawRecord) error
	UpdateWithdrawRecord(ctx context.Context, record *model.WithdrawRecord) error
}

type financeRepository struct {
	db *gorm.DB
}

func NewFinanceRepository(db *gorm.DB) FinanceRepository {
	return &financeRepository{db: db}
}

// CoinInfo methods
func (r *financeRepository) GetCoinInfo(ctx context.Context, id int64) (*model.CoinInfo, error) {
	var coin model.CoinInfo
	if err := r.db.WithContext(ctx).First(&coin, id).Error; err != nil {
		return nil, err
	}
	return &coin, nil
}

func (r *financeRepository) GetCoinInfoBySymbol(ctx context.Context, symbol string) (*model.CoinInfo, error) {
	var coin model.CoinInfo
	if err := r.db.WithContext(ctx).Where("symbol = ? AND delete_status = 0", symbol).First(&coin).Error; err != nil {
		return nil, err
	}
	return &coin, nil
}

func (r *financeRepository) ListCoinInfos(ctx context.Context, limit, offset int) ([]*model.CoinInfo, error) {
	var coins []*model.CoinInfo
	if err := r.db.WithContext(ctx).Where("delete_status = 0").Limit(limit).Offset(offset).Find(&coins).Error; err != nil {
		return nil, err
	}
	return coins, nil
}

func (r *financeRepository) CreateCoinInfo(ctx context.Context, coin *model.CoinInfo) error {
	return r.db.WithContext(ctx).Create(coin).Error
}

func (r *financeRepository) UpdateCoinInfo(ctx context.Context, coin *model.CoinInfo) error {
	return r.db.WithContext(ctx).Save(coin).Error
}

func (r *financeRepository) DeleteCoinInfo(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&model.CoinInfo{}).Where("id = ?", id).Update("delete_status", 1).Error
}

// FinancingProduct methods
func (r *financeRepository) GetFinancingProduct(ctx context.Context, id int64) (*model.FinancingProduct, error) {
	var product model.FinancingProduct
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *financeRepository) ListFinancingProducts(ctx context.Context, limit, offset int) ([]*model.FinancingProduct, error) {
	var products []*model.FinancingProduct
	if err := r.db.WithContext(ctx).Where("delete_status = 0").Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *financeRepository) CreateFinancingProduct(ctx context.Context, product *model.FinancingProduct) error {
	return r.db.WithContext(ctx).Create(product).Error
}

func (r *financeRepository) UpdateFinancingProduct(ctx context.Context, product *model.FinancingProduct) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// MemberFinancing methods
func (r *financeRepository) GetMemberFinancing(ctx context.Context, id int64) (*model.MemberFinancing, error) {
	var financing model.MemberFinancing
	if err := r.db.WithContext(ctx).First(&financing, id).Error; err != nil {
		return nil, err
	}
	return &financing, nil
}

func (r *financeRepository) ListMemberFinancings(ctx context.Context, userID int64, limit, offset int) ([]*model.MemberFinancing, error) {
	var financings []*model.MemberFinancing
	query := r.db.WithContext(ctx)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&financings).Error; err != nil {
		return nil, err
	}
	return financings, nil
}

func (r *financeRepository) CreateMemberFinancing(ctx context.Context, financing *model.MemberFinancing) error {
	return r.db.WithContext(ctx).Create(financing).Error
}

func (r *financeRepository) UpdateMemberFinancing(ctx context.Context, financing *model.MemberFinancing) error {
	return r.db.WithContext(ctx).Save(financing).Error
}

// FlashSwapRecord methods
func (r *financeRepository) GetFlashSwapRecord(ctx context.Context, id int64) (*model.FlashSwapRecord, error) {
	var record model.FlashSwapRecord
	if err := r.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *financeRepository) ListFlashSwapRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.FlashSwapRecord, error) {
	var records []*model.FlashSwapRecord
	query := r.db.WithContext(ctx)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *financeRepository) CreateFlashSwapRecord(ctx context.Context, record *model.FlashSwapRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// RechargeRecord methods
func (r *financeRepository) GetRechargeRecord(ctx context.Context, id int64) (*model.RechargeRecord, error) {
	var record model.RechargeRecord
	if err := r.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *financeRepository) ListRechargeRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.RechargeRecord, error) {
	var records []*model.RechargeRecord
	query := r.db.WithContext(ctx)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *financeRepository) CreateRechargeRecord(ctx context.Context, record *model.RechargeRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *financeRepository) UpdateRechargeRecord(ctx context.Context, record *model.RechargeRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// WithdrawRecord methods
func (r *financeRepository) GetWithdrawRecord(ctx context.Context, id int64) (*model.WithdrawRecord, error) {
	var record model.WithdrawRecord
	if err := r.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *financeRepository) ListWithdrawRecords(ctx context.Context, userID int64, limit, offset int) ([]*model.WithdrawRecord, error) {
	var records []*model.WithdrawRecord
	query := r.db.WithContext(ctx)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *financeRepository) CreateWithdrawRecord(ctx context.Context, record *model.WithdrawRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *financeRepository) UpdateWithdrawRecord(ctx context.Context, record *model.WithdrawRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// GetPendingWithdraws 获取待处理的提现记录
func (r *financeRepository) GetPendingWithdraws(ctx context.Context) ([]*model.WithdrawRecord, error) {
	var records []*model.WithdrawRecord
	if err := r.db.WithContext(ctx).Where("audit_status = 0 AND hash_status = 0").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}
