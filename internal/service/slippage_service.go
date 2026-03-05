package service

import (
	"context"
	"fmt"
	"regexp"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/repository"
	"github.com/shopspring/decimal"
)

// SlippageService 根据滑点配置表调整开仓价格
//
// 规则（对应 Python slippage_service.py）：
//   - 按 token_symbol、position_type 筛选配置
//   - 按 symbol_pattern 正则匹配交易对
//   - 按 min_amount ≤ amount < max_amount 匹配档位
//   - LONG：open_price × (1 + slippage_ratio)
//   - SHORT：open_price × (1 - slippage_ratio)
//   - 若有 additional_step_amount/ratio，超额部分叠加滑点
type SlippageService struct {
	repo repository.SlippageRepository
}

func NewSlippageService(repo repository.SlippageRepository) *SlippageService {
	return &SlippageService{repo: repo}
}

// ApplySlippage 返回加了滑点后的开仓价
func (s *SlippageService) ApplySlippage(
	ctx context.Context,
	symbol, direction, tokenSymbol string,
	positionType int,
	amount, originalPrice decimal.Decimal,
) (decimal.Decimal, error) {
	configs, err := s.repo.ListByTokenSymbol(ctx, tokenSymbol, positionType)
	if err != nil {
		return originalPrice, err
	}

	cfg := s.matchConfig(configs, symbol, amount)
	if cfg == nil {
		// 没有匹配配置，原价返回
		return originalPrice, nil
	}

	ratio := cfg.SlippageRatio

	// 叠加额外步进滑点
	if cfg.AdditionalStepAmount != nil && cfg.AdditionalStepRatio != nil &&
		cfg.MaxAmount != nil && amount.GreaterThan(*cfg.AdditionalStepAmount) {
		steps := amount.Sub(*cfg.AdditionalStepAmount).Div(*cfg.AdditionalStepAmount).Floor()
		ratio = ratio.Add(steps.Mul(*cfg.AdditionalStepRatio))
	}

	switch direction {
	case "LONG":
		return originalPrice.Mul(decimal.NewFromInt(1).Add(ratio)), nil
	case "SHORT":
		return originalPrice.Mul(decimal.NewFromInt(1).Sub(ratio)), nil
	default:
		return decimal.Zero, fmt.Errorf("invalid direction: %s", direction)
	}
}

// matchConfig 找到第一个匹配 symbol 和 amount 档位的配置
func (s *SlippageService) matchConfig(configs []*model.SlippageConfig, symbol string, amount decimal.Decimal) *model.SlippageConfig {
	for _, cfg := range configs {
		// 正则匹配交易对
		if cfg.SymbolPattern != "" {
			matched, err := regexp.MatchString(cfg.SymbolPattern, symbol)
			if err != nil || !matched {
				continue
			}
		}
		// 金额区间匹配
		if amount.LessThan(cfg.MinAmount) {
			continue
		}
		if cfg.MaxAmount != nil && amount.GreaterThanOrEqual(*cfg.MaxAmount) {
			continue
		}
		return cfg
	}
	return nil
}
