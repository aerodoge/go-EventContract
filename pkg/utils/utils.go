package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// GenerateReferrerCode 生成推荐码
func GenerateReferrerCode(userID int64) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%d-%d", userID, time.Now().UnixNano())))
	return hex.EncodeToString(hash[:6]) // 12位推荐码
}

// ValidateWalletAddress 验证钱包地址格式
func ValidateWalletAddress(address string) bool {
	// 简单的以太坊地址验证
	if len(address) != 42 {
		return false
	}
	if !strings.HasPrefix(address, "0x") {
		return false
	}
	// 检查是否为有效的十六进制字符串
	_, err := hex.DecodeString(address[2:])
	return err == nil
}

// CalculateProfit 计算盈亏
func CalculateProfit(openPrice, closePrice, amount decimal.Decimal, direction string) (decimal.Decimal, error) {
	if direction == "LONG" {
		return closePrice.Mul(amount).Sub(openPrice.Mul(amount)), nil
	} else if direction == "SHORT" {
		return openPrice.Mul(amount).Sub(closePrice.Mul(amount)), nil
	}
	return decimal.Zero, fmt.Errorf("invalid direction: %s", direction)
}

// FormatCurrency 格式化货币
func FormatCurrency(amount decimal.Decimal) string {
	return amount.StringFixed(8)
}

// ParseDecimal 解析decimal字符串
func ParseDecimal(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(s)
}

// ValidateSymbol 验证交易对格式
func ValidateSymbol(symbol string) bool {
	// 简单的交易对格式验证，如 BTC/USDT
	pattern := `^[A-Z0-9]+\/[A-Z0-9]+$`
	matched, _ := regexp.MatchString(pattern, symbol)
	return matched
}

// CalculateCommission 计算佣金
func CalculateCommission(amount decimal.Decimal, rate decimal.Decimal) decimal.Decimal {
	return amount.Mul(rate)
}

// CalculateLevel 根据积分计算用户级别
func CalculateLevel(points int64) int {
	if points >= 20000 {
		return 3
	} else if points >= 5000 {
		return 2
	} else if points >= 1000 {
		return 1
	}
	return 0
}

// GenerateUUID 生成UUID
func GenerateUUID() string {
	// 简单的UUID生成，实际应用中可以使用更复杂的实现
	return fmt.Sprintf("%d-%d-%d-%d-%d",
		time.Now().UnixNano(),
		rand.Int63(),
		rand.Int63(),
		rand.Int63(),
		rand.Int63(),
	)
}

// ConvertToWei 将ETH转换为Wei
func ConvertToWei(amount decimal.Decimal) *big.Int {
	wei := new(big.Int)
	wei.Mul(amount.BigInt(), big.NewInt(1e18))
	return wei
}

// ConvertFromWei 将Wei转换为ETH
func ConvertFromWei(wei *big.Int) decimal.Decimal {
	amount := new(big.Float).SetInt(wei)
	amount.Quo(amount, big.NewFloat(1e18))
	result, _ := decimal.NewFromString(amount.String())
	return result
}

// FormatTime 格式化时间
func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// ParseTime 解析时间字符串
func ParseTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", s)
}

// CalculateAPY 计算年化收益率
func CalculateAPY(dailyReturn decimal.Decimal) decimal.Decimal {
	// APY = (1 + dailyReturn)^365 - 1
	dailyRate := dailyReturn.Add(decimal.NewFromInt(1))
	apy := dailyRate.Pow(decimal.NewFromInt(365)).Sub(decimal.NewFromInt(1))
	return apy
}

// CalculateSharpeRatio 计算夏普比率
func CalculateSharpeRatio(returns []decimal.Decimal, riskFreeRate decimal.Decimal) (decimal.Decimal, error) {
	if len(returns) == 0 {
		return decimal.Zero, fmt.Errorf("no returns data")
	}

	// 计算平均收益率
	var sum decimal.Decimal
	for _, r := range returns {
		sum = sum.Add(r)
	}
	mean := sum.Div(decimal.NewFromInt(int64(len(returns))))

	// 计算标准差
	var variance decimal.Decimal
	for _, r := range returns {
		diff := r.Sub(mean)
		variance = variance.Add(diff.Mul(diff))
	}
	stdDev := decimal.NewFromFloat(math.Sqrt(variance.Div(decimal.NewFromInt(int64(len(returns)))).InexactFloat64()))

	if stdDev.IsZero() {
		return decimal.Zero, fmt.Errorf("standard deviation is zero")
	}

	// 计算夏普比率
	sharpe := mean.Sub(riskFreeRate).Div(stdDev)
	return sharpe, nil
}

// ValidateEmail 验证邮箱格式
func ValidateEmail(email string) bool {
	// 简单的邮箱验证
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// GeneratePassword 生成随机密码
func GeneratePassword(length int) string {
	// 简单的密码生成，实际应用中应该使用更安全的实现
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// CalculateROI 计算投资回报率
func CalculateROI(investment, profit decimal.Decimal) decimal.Decimal {
	if investment.IsZero() {
		return decimal.Zero
	}
	return profit.Div(investment).Mul(decimal.NewFromInt(100))
}

// CalculateDrawdown 计算最大回撤
func CalculateDrawdown(returns []decimal.Decimal) (decimal.Decimal, error) {
	if len(returns) == 0 {
		return decimal.Zero, fmt.Errorf("no returns data")
	}

	var maxDrawdown decimal.Decimal
	var peak decimal.Decimal

	for i, r := range returns {
		if i == 0 {
			peak = r
			continue
		}

		if r.GreaterThan(peak) {
			peak = r
		}

		drawdown := peak.Sub(r).Div(peak)
		if drawdown.GreaterThan(maxDrawdown) {
			maxDrawdown = drawdown
		}
	}

	return maxDrawdown, nil
}

// FormatNumber 格式化数字
func FormatNumber(num decimal.Decimal, precision int) string {
	return num.StringFixed(int32(precision))
}

// ParseInt64 解析int64字符串
func ParseInt64(s string) (int64, error) {
	var i int64
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}

// GenerateReferralLink 生成推荐链接
func GenerateReferralLink(baseURL, referrerCode string) string {
	return fmt.Sprintf("%s?referrer=%s", baseURL, referrerCode)
}

// ExtractReferrerCode 从链接中提取推荐码
func ExtractReferrerCode(url string) (string, error) {
	pattern := `referrer=([a-zA-Z0-9]+)`
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(url)
	if len(matches) < 2 {
		return "", fmt.Errorf("no referrer code found")
	}
	return matches[1], nil
}

// CalculateVolatility 计算波动率
func CalculateVolatility(returns []decimal.Decimal) (decimal.Decimal, error) {
	if len(returns) == 0 {
		return decimal.Zero, fmt.Errorf("no returns data")
	}

	// 计算平均收益率
	var sum decimal.Decimal
	for _, r := range returns {
		sum = sum.Add(r)
	}
	mean := sum.Div(decimal.NewFromInt(int64(len(returns))))

	// 计算标准差
	var variance decimal.Decimal
	for _, r := range returns {
		diff := r.Sub(mean)
		variance = variance.Add(diff.Mul(diff))
	}
	stdDev := decimal.NewFromFloat(math.Sqrt(variance.Div(decimal.NewFromInt(int64(len(returns)))).InexactFloat64()))

	return stdDev, nil
}

// ValidateTimeframe 验证时间框架
func ValidateTimeframe(timeframe string) bool {
	validTimeframes := []string{"1m", "5m", "15m", "30m", "1h", "4h", "1d"}
	for _, tf := range validTimeframes {
		if timeframe == tf {
			return true
		}
	}
	return false
}

// CalculateSharpeRatioAnnualized 计算年化夏普比率
func CalculateSharpeRatioAnnualized(returns []decimal.Decimal, riskFreeRate decimal.Decimal, timeframe string) (decimal.Decimal, error) {
	sharpe, err := CalculateSharpeRatio(returns, riskFreeRate)
	if err != nil {
		return decimal.Zero, err
	}

	// 根据时间框架进行年化
	var annualizationFactor decimal.Decimal
	switch timeframe {
	case "1m":
		annualizationFactor = decimal.NewFromInt(12)
	case "5m":
		annualizationFactor = decimal.NewFromInt(12 * 5)
	case "15m":
		annualizationFactor = decimal.NewFromInt(12 * 4)
	case "30m":
		annualizationFactor = decimal.NewFromInt(12 * 2)
	case "1h":
		annualizationFactor = decimal.NewFromInt(24)
	case "4h":
		annualizationFactor = decimal.NewFromInt(6)
	case "1d":
		annualizationFactor = decimal.NewFromInt(1)
	default:
		return decimal.Zero, fmt.Errorf("invalid timeframe: %s", timeframe)
	}

	return sharpe.Mul(decimal.NewFromFloat(math.Sqrt(annualizationFactor.InexactFloat64()))), nil
}
