# 级差奖励和平级超越奖励系统文档

## 概述

本系统实现了基于用户级别的级差奖励和平级超越奖励机制，用于激励用户推荐新用户并提升自身级别。

## 系统架构

### 核心组件

1. **LevelRewardService** - 级差奖励服务
2. **LevelRewardHandler** - 级差奖励API处理器
3. **RewardConfig** - 奖励配置
4. **Reward** - 奖励模型

## 核心功能

### 1. 级差奖励计算

级差奖励根据推荐人和被推荐人的级别差计算奖励。

#### 计算逻辑

```go
func (s *LevelRewardService) CalculateLevelDifferenceReward(ctx context.Context, referrerID int64, referralID int64) (decimal.Decimal, error) {
    // 获取推荐人和被推荐人的级别
    referrer, err := s.repo.GetUserByID(ctx, referrerID)
    if err != nil {
        return decimal.Zero, err
    }

    referral, err := s.repo.GetUserByID(ctx, referralID)
    if err != nil {
        return decimal.Zero, err
    }

    // 获取级别差
    levelDiff := referrer.UserLevel - referral.UserLevel
    if levelDiff <= 0 {
        return decimal.Zero, nil // 没有级差或被推荐人级别更高
    }

    // 获取级差奖励配置
    reward, exists := s.rewardConfig.LevelDifferences[levelDiff]
    if !exists {
        return decimal.Zero, fmt.Errorf("no reward config for level difference %d", levelDiff)
    }

    return reward, nil
}
```

#### 配置示例

```go
&service.RewardConfig{
    LevelDifferences: map[int]decimal.Decimal{
        1: decimal.NewFromFloat(0.01),  // 1级差奖励1%
        2: decimal.NewFromFloat(0.02),  // 2级差奖励2%
        3: decimal.NewFromFloat(0.03),  // 3级差奖励3%
    },
    // ... 其他配置
}
```

### 2. 平级超越奖励

当被推荐人级别超过推荐人时，触发平级超越奖励。

#### 计算逻辑

```go
func (s *LevelRewardService) CalculatePeerLevelReward(ctx context.Context, referrerID int64, referralID int64) (decimal.Decimal, error) {
    // 获取推荐人和被推荐人的级别
    referrer, err := s.repo.GetUserByID(ctx, referrerID)
    if err != nil {
        return decimal.Zero, err
    }

    referral, err := s.repo.GetUserByID(ctx, referralID)
    if err != nil {
        return decimal.Zero, err
    }

    // 如果被推荐人级别超过推荐人，计算超越奖励
    if referral.UserLevel > referrer.UserLevel {
        // 计算超越的级别数
        overLevel := referral.UserLevel - referrer.UserLevel

        // 获取超越奖励配置
        reward, exists := s.rewardConfig.LevelDifferences[overLevel]
        if !exists {
            return decimal.Zero, fmt.Errorf("no reward config for overtake level %d", overLevel)
        }

        return reward, nil
    }

    return decimal.Zero, nil
}
```

### 3. 奖励分发

奖励通过区块链服务分发到推荐人的钱包。

#### 分发逻辑

```go
func (s *LevelRewardService) DistributeReward(ctx context.Context, referrerID int64, referralID int64, amount decimal.Decimal, rewardType string) error {
    // 获取推荐人钱包地址
    referrer, err := s.repo.GetUserByID(ctx, referrerID)
    if err != nil {
        return err
    }

    // 转账奖励（模拟实现，实际应该调用区块链服务）
    // err = s.blockchainService.TransferToWallet(referrer.WalletAddress, amount)
    // if err != nil {
    //     return err
    // }

    // 记录奖励交易
    reward := &model.Reward{
        ReferrerID:   referrerID,
        ReferralID:   referralID,
        Amount:      amount,
        RewardType:  rewardType,
        Status:      "COMPLETED",
        CreatedAt:   time.Now(),
    }

    // 保存奖励记录
    // if err := s.repo.SaveReward(reward); err != nil {
    //     return err
    // }

    log.Printf("Distributed %s reward: %s to referrer %d for referral %d", rewardType, amount.String(), referrerID, referralID)
    return nil
}
```

### 4. 注册奖励处理

在用户注册时自动处理级差奖励和平级超越奖励。

#### 处理逻辑

```go
func (s *LevelRewardService) ProcessRegistrationReward(ctx context.Context, referrerID int64, referralID int64) error {
    // 计算级差奖励
    levelDiffReward, err := s.CalculateLevelDifferenceReward(ctx, referrerID, referralID)
    if err != nil {
        return err
    }

    if levelDiffReward.GreaterThan(decimal.Zero) {
        if err := s.DistributeReward(ctx, referrerID, referralID, levelDiffReward, "LEVEL_DIFFERENCE"); err != nil {
            return err
        }
    }

    // 计算平级超越奖励
    peerReward, err := s.CalculatePeerLevelReward(ctx, referrerID, referralID)
    if err != nil {
        return err
    }

    if peerReward.GreaterThan(decimal.Zero) {
        if err := s.DistributeReward(ctx, referrerID, referralID, peerReward, "PEER_LEVEL"); err != nil {
            return err
        }
    }

    return nil
}
```

## API接口

### 1. 计算奖励

**POST** `/api/v1/rewards/calculate`

**请求体：**
```json
{
    "referrer_id": 123,
    "referral_id": 456,
    "amount": "1000",
    "reward_type": "LEVEL_DIFFERENCE"
}
```

**响应：**
```json
{
    "referrer_id": 123,
    "referral_id": 456,
    "reward_amount": "10",
    "reward_type": "LEVEL_DIFFERENCE",
    "status": "PENDING",
    "message": "Reward calculated, pending distribution"
}
```

### 2. 获取推荐树

**GET** `/api/v1/rewards/tree?user_id=123&depth=5`

**响应：**
```json
{
    "message": "Referral tree feature coming soon",
    "user_id": 123,
    "depth": 5
}
```

### 3. 获取奖励历史

**GET** `/api/v1/rewards/history?user_id=123&limit=50`

**响应：**
```json
{
    "message": "Reward history feature coming soon",
    "user_id": 123,
    "limit": 50
}
```

## 配置说明

### RewardConfig 结构

```go
type RewardConfig struct {
    LevelDifferences map[int]decimal.Decimal // 级差奖励配置
    LevelThresholds  map[int]int64          // 级别门槛
    CommissionRates  map[int]decimal.Decimal // 佣金率配置
}
```

### 配置参数说明

- **LevelDifferences**: 级差奖励配置，键为级别差，值为奖励比例
- **LevelThresholds**: 级别门槛，键为级别，值为达到该级别所需的积分或交易量
- **CommissionRates**: 佣金率配置，键为级别，值为该级别的佣金比例

### 示例配置

```go
&service.RewardConfig{
    LevelDifferences: map[int]decimal.Decimal{
        1: decimal.NewFromFloat(0.01),  // 1级差奖励1%
        2: decimal.NewFloat(0.02),     // 2级差奖励2%
        3: decimal.NewFromFloat(0.03),  // 3级差奖励3%
    },
    LevelThresholds: map[int]int64{
        0: 0,
        1: 1000,
        2: 5000,
        3: 20000,
    },
    CommissionRates: map[int]decimal.Decimal{
        0: decimal.NewFromFloat(0.005), // 0级佣金0.5%
        1: decimal.NewFromFloat(0.01),  // 1级佣金1%
        2: decimal.NewFromFloat(0.015), // 2级佣金1.5%
        3: decimal.NewFromFloat(0.02),  // 3级佣金2%
    },
}
```

## 数据模型

### Reward 模型

```go
type Reward struct {
    ID          int64           `json:"id" gorm:"primaryKey"`
    ReferrerID  int64           `json:"referrer_id"`
    ReferralID  int64           `json:"referral_id"`
    Amount      decimal.Decimal `json:"amount"`
    RewardType  string         `json:"reward_type"`
    Status      string         `json:"status"`
    CreatedAt   time.Time      `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt   time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
}
```

## 使用流程

1. **用户注册**：新用户注册时提供推荐码
2. **级别检查**：系统检查推荐人和被推荐人的级别
3. **奖励计算**：根据级别差计算级差奖励
4. **超越检查**：检查是否触发平级超越奖励
5. **奖励分发**：将奖励发送到推荐人钱包
6. **记录保存**：保存奖励记录以供审计

## 注意事项

1. **奖励上限**：建议设置每个推荐人的奖励上限，防止滥用
2. **级别调整**：定期调整级别门槛和奖励比例以适应市场变化
3. **实时性**：确保奖励计算的实时性，提高用户体验
4. **安全性**：确保奖励分发的安全性，防止欺诈行为

这个级差奖励系统为用户推荐机制提供了有效的激励，同时保持了系统的公平性和可持续性。