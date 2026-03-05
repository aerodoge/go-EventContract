package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/aerodoge/go-EventContract/pkg/database"
	"github.com/shopspring/decimal"
)

type AIService struct {
	repo           repository.PositionRepository
	predictionRepo repository.AIPredictionRepository
	priceService   *PriceService
	db             *database.Database
}

func NewAIService(repo repository.PositionRepository, predictionRepo repository.AIPredictionRepository, priceService *PriceService, db *database.Database) *AIService {
	return &AIService{
		repo:           repo,
		predictionRepo: predictionRepo,
		priceService:   priceService,
		db:             db,
	}
}

// PredictionRequest AI预测请求
type PredictionRequest struct {
	Symbol    string          `json:"symbol"`
	Timeframe string          `json:"timeframe"`
	Amount    decimal.Decimal `json:"amount"`
}

// PredictionResponse AI预测响应
type PredictionResponse struct {
	Symbol      string          `json:"symbol"`
	Timeframe   string          `json:"timeframe"`
	Prediction  string          `json:"prediction"` // "UP" or "DOWN"
	Confidence  decimal.Decimal `json:"confidence"`
	Timestamp   time.Time       `json:"timestamp"`
	ReferenceID string          `json:"reference_id"`
}

// GeneratePrediction 生成AI预测
func (s *AIService) GeneratePrediction(ctx context.Context, req *PredictionRequest) (*PredictionResponse, error) {
	// 1. 验证请求
	if req.Symbol == "" {
		return nil, errors.New("symbol is required")
	}
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("amount must be positive")
	}

	// 2. 获取历史价格数据用于AI分析
	klines, err := s.priceService.GetKlines(ctx, req.Symbol, req.Timeframe, 100)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical data: %v", err)
	}

	if len(klines) == 0 {
		return nil, errors.New("no historical data available")
	}

	// 3. 调用AI模型进行预测（这里使用模拟逻辑）
	prediction, confidence := s.analyzeMarketData(klines)

	// 4. 生成预测响应
	refID := fmt.Sprintf("ai_%d", time.Now().UnixNano())
	response := &PredictionResponse{
		Symbol:      req.Symbol,
		Timeframe:   req.Timeframe,
		Prediction:  prediction,
		Confidence:  confidence,
		Timestamp:   time.Now(),
		ReferenceID: refID,
	}

	// 5. 保存预测记录
	aiPrediction := &model.AIPrediction{
		Symbol:      req.Symbol,
		Timeframe:   req.Timeframe,
		Prediction:  prediction,
		Confidence:  confidence,
		ReferenceID: refID,
	}
	if err := s.SavePrediction(ctx, aiPrediction); err != nil {
		// 非致命错误，仅记录日志
		fmt.Printf("Failed to save prediction: %v\n", err)
	}

	return response, nil
}

// analyzeMarketData 分析市场数据并生成预测（模拟实现）
func (s *AIService) analyzeMarketData(klines []*model.Kline) (string, decimal.Decimal) {
	// 简单的模拟逻辑：如果最近的价格趋势是上涨，预测UP，否则DOWN
	if len(klines) < 2 {
		return "UNKNOWN", decimal.Zero
	}

	// 检查最近几个K线的趋势
	recentKlines := klines[len(klines)-5:] // 最后5个K线
	upCount := 0
	downCount := 0

	for _, kline := range recentKlines {
		if kline.Close.GreaterThan(kline.Open) {
			upCount++
		} else {
			downCount++
		}
	}

	// 计算置信度
	total := upCount + downCount
	if total == 0 {
		return "UNKNOWN", decimal.Zero
	}

	confidence := decimal.NewFromFloat(float64(upCount) / float64(total))

	if upCount > downCount {
		return "UP", confidence
	} else if downCount > upCount {
		return "DOWN", confidence
	}

	return "UNKNOWN", decimal.Zero
}

// GetPredictionHistory 获取预测历史
func (s *AIService) GetPredictionHistory(ctx context.Context, symbol string, limit int) ([]*model.AIPrediction, error) {
	return s.predictionRepo.GetAIPredictionsBySymbol(ctx, symbol, limit)
}

// SavePrediction 保存预测结果
func (s *AIService) SavePrediction(ctx context.Context, prediction *model.AIPrediction) error {
	return s.predictionRepo.CreateAIPrediction(ctx, prediction)
}
