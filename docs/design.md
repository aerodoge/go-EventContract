# go-EventContract 系统设计文档

> 版本：v1.0 | 日期：2026-03-05

---

## 目录

1. [项目概述](#1-项目概述)
2. [技术栈](#2-技术栈)
3. [整体架构](#3-整体架构)
4. [目录结构](#4-目录结构)
5. [数据库设计](#5-数据库设计)
6. [核心业务逻辑](#6-核心业务逻辑)
7. [服务层设计](#7-服务层设计)
8. [API 接口文档](#8-api-接口文档)
9. [Redis 使用说明](#9-redis-使用说明)
10. [价格引擎设计](#10-价格引擎设计)
11. [认证与安全](#11-认证与安全)
12. [配置说明](#12-配置说明)
13. [部署指南](#13-部署指南)

---

## 1. 项目概述

**go-EventContract** 是一个基于 K 线边界的二元事件合约交易平台后端。

用户选定交易品种（加密货币 / 外汇 / 大宗商品）、K 线周期（1m / 5m / 15m / 1h）和方向（LONG / SHORT），以当前价格开仓，系统在下一根 K 线收盘时自动结算：

- **盈利**：开仓金额 × 80% 作为收益（固定收益率）
- **亏损**：开仓金额全部损失

所有仓位生命周期不超过当前 K 线周期（最长 1 小时），没有爆仓、追加保证金等概念。

---

## 2. 技术栈

| 分类 | 技术 |
|------|------|
| 语言 | Go 1.21+ |
| HTTP 框架 | [Gin](https://github.com/gin-gonic/gin) |
| ORM | [GORM](https://gorm.io) + PostgreSQL driver |
| 数据库 | PostgreSQL 14+ |
| 缓存/队列 | Redis 7+ (go-redis/v8) |
| 实时推送 | WebSocket (gorilla/websocket) |
| 区块链 | go-ethereum (链上转账接口预留) |
| 身份认证 | JWT + MetaMask 钱包签名 |
| 精度计算 | shopspring/decimal（避免浮点误差）|
| 配置管理 | Viper |

---

## 3. 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                          客户端                              │
│              Mobile App / Web / Admin Panel                  │
└───────────────────────┬─────────────────────────────────────┘
                        │ HTTP / WebSocket
┌───────────────────────▼─────────────────────────────────────┐
│                     Gin HTTP Server                          │
│  ┌──────────┐  ┌──────────┐  ┌───────────┐  ┌──────────┐   │
│  │   Auth   │  │ Position │  │  Finance  │  │  Market  │   │
│  │ Handler  │  │ Handler  │  │  Handler  │  │ Handler  │   │
│  └────┬─────┘  └─────┬────┘  └─────┬─────┘  └────┬─────┘   │
│       │               │             │              │         │
│  ┌────▼───────────────▼─────────────▼──────────────▼─────┐  │
│  │                    Service Layer                       │  │
│  │  AuthService  PositionService  FinanceService         │  │
│  │  BalanceService  SettlementService  PriceService      │  │
│  │  SlippageService  LevelRewardService  AIService       │  │
│  └────┬────────────────────────────────────────────┬─────┘  │
│       │                                            │         │
│  ┌────▼──────────────┐                   ┌─────────▼──────┐  │
│  │  Repository Layer │                   │  Price Engine  │  │
│  │  (GORM / PgSQL)   │                   │  Binance/Tiingo│  │
│  └────┬──────────────┘                   └────────────────┘  │
│       │                                                       │
│  ┌────▼──────────────────────────────────────────────────┐   │
│  │            PostgreSQL             Redis               │   │
│  └───────────────────────────────────────────────────────┘   │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐  │
│  │           Settlement Goroutine (每分钟扫描)             │  │
│  └────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### 请求链路（开仓示例）

```
POST /api/v1/positions
  → JWTMiddleware（从 token 提取 user_id）
  → PositionHandler.CreatePosition
  → PositionService.CreatePosition
      ├── 校验参数（方向/周期/金额）
      ├── 检查市场交易时间（外汇/大宗商品 UTC 00:00-20:00）
      ├── SlippageService.ApplySlippage（开仓价格加滑点）
      ├── calculateSettlementTime（计算 K 线边界结算时间）
      └── DB 事务：
            ├── BalanceService.FreezeBalance（冻结保证金）
            └── PositionRepository.CreatePosition（写入数据库）
```

---

## 4. 目录结构

```
go-EventContract/
├── cmd/server/main.go           # 程序入口，依赖注入，HTTP 服务器
├── config/
│   └── config.yaml              # 应用配置（不含密钥，敏感信息用环境变量覆盖）
├── docs/                        # 设计文档
├── migrations/                  # SQL 迁移文件
│   ├── 20240101000000_initial_schema.up.sql
│   └── 20240101000000_initial_schema.down.sql
├── internal/
│   ├── api/                     # HTTP 路由 + Handler
│   │   ├── router.go            # 路由注册 + 依赖注入
│   │   ├── position_handler.go
│   │   ├── price_handler.go
│   │   ├── finance_handler.go
│   │   ├── asset_handler.go
│   │   ├── insurance_wallet_handler.go
│   │   ├── ai_handler.go
│   │   ├── level_reward_handler.go
│   │   └── user_handler.go
│   ├── auth/                    # JWT 中间件 + 钱包登录 Handler
│   ├── cache/                   # Redis 缓存（User / Position）
│   ├── config/                  # Config 结构体 + Viper 加载
│   ├── middleware/              # ErrorHandler 中间件
│   ├── model/                   # GORM 模型
│   │   ├── user.go              # User, UserBalance, Position, PriceSnapshot
│   │   ├── finance.go           # CoinInfo, FinancingProduct, RechargeRecord, WithdrawRecord
│   │   ├── wallet.go            # UserBalanceLog, UserInsuranceWallet, UserPowerWallet
│   │   ├── extended.go          # AIPrediction, Reward, Settlement, ReferralNode
│   │   └── price.go             # PriceData, Kline, PriceUpdate
│   ├── price/                   # 价格引擎（DataSource 接口 + 实现）
│   │   ├── price_service.go     # 主 Service：缓存优先，回源数据源
│   │   ├── binance_datasource.go # Binance Futures REST API
│   │   └── tiingo_datasource.go # Tiingo FX API（外汇/大宗商品）
│   ├── queue/                   # Redis 结算队列
│   ├── repository/              # 数据库访问层（GORM）
│   │   ├── user_repository.go
│   │   ├── position_repository.go
│   │   ├── finance_repository.go
│   │   ├── user_balance_repository.go
│   │   ├── slippage_repository.go
│   │   ├── reward_repository.go
│   │   ├── ai_prediction_repository.go
│   │   └── nonce_repository.go
│   ├── service/                 # 业务逻辑层
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   ├── balance_service.go
│   │   ├── position_service.go
│   │   ├── settlement_service.go
│   │   ├── price_service.go     # 代理 internal/price.PriceService
│   │   ├── slippage_service.go
│   │   ├── finance_service.go
│   │   ├── ai_service.go
│   │   ├── level_reward_service.go
│   │   └── insurance_wallet_service.go
│   └── websocket/               # WebSocket 实时价格推送
├── pkg/
│   ├── blockchain/              # go-ethereum 客户端封装
│   ├── crypto/                  # 钱包签名验证 + Nonce 生成
│   ├── database/                # PostgreSQL 连接池封装
│   ├── jwt/                     # JWT Manager（签发/验证/刷新）
│   ├── redis/                   # Redis 客户端封装（含分布式锁）
│   └── utils/                   # 工具函数
└── go.mod
```

---

## 5. 数据库设计

### 5.1 核心表

#### `users` — 用户表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| wallet_address | VARCHAR(255) UNIQUE | MetaMask 钱包地址 |
| user_level | INT DEFAULT 0 | 用户等级（0-3）|
| user_level_type | INT DEFAULT 0 | 等级类型 |
| referrer_id | BIGINT FK | 上级推荐人 ID |
| referrer_code | VARCHAR(255) UNIQUE | 邀请码 |
| balance | DECIMAL(20,8) | 旧字段（已废弃，实际余额在 user_balances）|
| created_at / updated_at | TIMESTAMPTZ | 时间戳 |

#### `user_balances` — 多代币余额表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| user_id | BIGINT | 用户 ID |
| chain_id | INT | 链 ID（默认 1）|
| token_symbol | VARCHAR | 代币符号（默认 TAKER）|
| token_address | VARCHAR | 代币合约地址 |
| balance | DECIMAL(20,8) | 总余额 |
| frozen_balance | DECIMAL(20,8) | 冻结余额（占用中）|

> **可用余额** = `balance - frozen_balance`

索引：`(user_id, chain_id, token_symbol)` 联合唯一索引

#### `positions` — 持仓表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| user_id | BIGINT FK | 用户 ID |
| symbol | VARCHAR(50) | 交易品种（如 BTCUSDT）|
| direction | VARCHAR(10) | LONG / SHORT |
| open_price | DECIMAL(20,8) | 开仓价格（含滑点后）|
| close_price | DECIMAL(20,8) | 结算/平仓价格 |
| amount | DECIMAL(20,8) | 开仓金额（保证金）|
| token_symbol | VARCHAR(20) | 保证金代币（默认 TAKER）|
| timeframe | VARCHAR(10) | K 线周期（1m/5m/15m/1h）|
| status | VARCHAR(20) | ACTIVE / SETTLED / CLOSED |
| type | INT | 0=普通仓位, 1=AI 预测仓位 |
| settlement_time | TIMESTAMPTZ | 预定结算时间（K 线边界）|
| settled_at | TIMESTAMPTZ | 实际结算时间 |
| profit_loss | DECIMAL(20,8) | 盈亏金额（正=盈利，负=亏损）|

索引：`user_id`, `symbol`, `status`, `settlement_time`

#### `user_balance_logs` — 余额变动日志

| 字段 | 类型 | 说明 |
|------|------|------|
| user_id | BIGINT | 用户 ID |
| chain_id | INT | 链 ID |
| token_symbol | VARCHAR | 代币符号 |
| trade_type | INT | 0=收入, 1=支出 |
| trade_item | INT | 操作类型（见下表）|
| value | DECIMAL | 变动金额 |
| before_balance | DECIMAL | 变动前余额 |
| after_balance | DECIMAL | 变动后余额 |
| title / note | VARCHAR | 描述信息 |

**trade_item 枚举**：

| 值 | 含义 |
|----|------|
| 1 | Freeze（冻结保证金）|
| 2 | Unfreeze（解冻保证金）|
| 3 | Profit（结算盈利）|
| 4 | Loss（结算亏损）|
| 5 | Recharge（充值）|
| 6 | Withdraw（提现）|
| 7 | Init（新用户初始化）|

### 5.2 其他表

| 表名 | 说明 |
|------|------|
| `user_login_nonces` | 登录 Nonce（防重放攻击）|
| `coin_infos` | 交易品种信息（名称、图标、类型）|
| `financing_products` | 理财产品（期限、收益率）|
| `member_financings` | 用户理财记录 |
| `flash_swap_records` | 闪兑记录 |
| `recharge_records` | 充值记录（需链上确认）|
| `withdraw_records` | 提现记录（需审核）|
| `rewards` | 推荐奖励记录 |
| `ai_predictions` | AI 预测记录 |
| `slippage_configs` | 滑点配置（按品种/方向/金额档位）|
| `user_insurance_wallets` | 用户保险钱包 |
| `price_snapshots` | 历史价格快照 |

### 5.3 数据库连接配置

```yaml
database:
  dsn: "host=localhost user=postgres password=xxx dbname=eventcontract port=5432 sslmode=disable TimeZone=UTC"
  max_idle: 10
  max_open: 100
```

---

## 6. 核心业务逻辑

### 6.1 开仓流程

```
用户请求
  ↓
参数校验
  ├── direction ∈ {LONG, SHORT}
  ├── timeframe ∈ {1m, 5m, 15m, 1h}（4h/30m/1d 不允许开仓）
  └── amount > 0
  ↓
市场时间检查（外汇/大宗商品）
  └── CoinInfo.type ∈ {1=forex, 2=commodity}
      → 仅允许 UTC 00:00-20:00 开仓
  ↓
滑点计算
  ├── LONG：open_price = market_price × (1 + slip_ratio)
  └── SHORT：open_price = market_price × (1 - slip_ratio)
  ↓
结算时间计算（K 线边界对齐）
  ├── 1m/5m/15m/30m/1h/4h：(floor(now/period) + 1) × period（Unix 纪元对齐）
  └── 1d：次日 UTC 00:00:00
  ↓
数据库事务
  ├── BalanceService.FreezeBalance
  │     ├── SELECT FOR UPDATE（获取行锁）
  │     ├── 检查 available = balance - frozen_balance >= amount
  │     └── UPDATE SET frozen_balance += amount
  └── PositionRepository.CreatePosition
```

### 6.2 自动结算流程（后台 Goroutine）

```
每 60 秒触发一次
  ↓
PositionRepository.GetPositionsBySettlementTime(now)
  → SELECT WHERE status='ACTIVE' AND settlement_time <= now
  ↓
foreach position:
  ├── PriceService.GetCurrentPrice(symbol)
  │     ├── 优先读 Redis 缓存（TTL=5min）
  │     └── 缓存未命中 → 调用数据源（Binance/Tiingo）
  ├── 判断盈亏
  │     ├── LONG + close > open → 盈利
  │     └── SHORT + close < open → 盈利
  ├── 计算 P&L
  │     ├── 盈利：profit_loss = amount × 0.8
  │     └── 亏损：profit_loss = -amount
  └── 数据库事务（原子性关键）
        ├── PositionRepository.UpdatePositionTx(tx, position)  ← 使用同一 tx
        └── BalanceService.SettleProfit/SettleLoss(tx, ...)
              ├── 盈利：UPDATE SET frozen_balance -= amount, balance += amount × 1.8
              └── 亏损：UPDATE SET frozen_balance -= amount, balance -= 0（余额不变，冻结金扣除）
```

> **关键：UpdatePositionTx 与余额变更必须在同一数据库事务中执行**，避免状态不一致。

### 6.3 手动平仓

与自动结算逻辑相同，区别：
- status 设置为 `CLOSED`（非 `SETTLED`）
- 无需等待 K 线结束，即时以当前市价平仓
- 同样执行 80% 盈利 / 100% 亏损规则

### 6.4 滑点规则

滑点配置存储在 `slippage_configs` 表中：

| 字段 | 说明 |
|------|------|
| symbol_pattern | 正则表达式，匹配交易品种 |
| min_amount / max_amount | 适用金额区间 |
| direction | LONG / SHORT / ALL |
| slip_ratio | 基础滑点比率 |
| additional_step_ratio | 每超出 step_amount 增加的额外滑点 |
| token_symbol | 适用代币 |
| position_type | 仓位类型（0=普通, 1=AI）|

### 6.5 等级推荐奖励

用户注册时填写邀请码绑定上级，系统支持多层推荐奖励：

```
等级差异奖励：
  上级等级 > 下级等级时，可获得佣金差额
  差额率 = CommissionRates[上级等级] - CommissionRates[下级等级]

等级升级阈值（直推用户数）：
  Level 0: 0人  Level 1: 1000人  Level 2: 5000人  Level 3: 20000人
```

---

## 7. 服务层设计

### 7.1 服务依赖关系

```
AuthService ──→ UserRepository + UserCache + JWTManager + BalanceService
UserService ──→ UserRepository + UserCache
BalanceService ──→ Database(tx) + UserBalanceRepository + Redis(lock)
PositionService ──→ PositionRepository + BalanceService + PriceService
              └──→ [可选] SlippageService + FinanceRepository(CoinInfo)
SettlementService ──→ PositionRepository + BalanceService + PriceService + Queue
FinanceService ──→ FinanceRepository + UserRepository + [可选] BalanceService
LevelRewardService ──→ UserRepository + RewardRepository
AIService ──→ PositionRepository + AIPredictionRepository + PriceService
```

### 7.2 分布式锁（余额操作）

关键余额操作使用 PostgreSQL `SELECT FOR UPDATE` 行锁，确保并发安全：

```sql
-- GetOrCreateBalance 内部执行
SELECT * FROM user_balances
WHERE user_id=? AND chain_id=? AND token_symbol=?
FOR UPDATE;
```

Redis 分布式锁用于跨服务的幂等操作（如结算去重）：

```go
token := uuid.New().String()
ok, _ := redis.AcquireLock("settle:lock:"+positionID, token, 30*time.Second)
defer redis.ReleaseLock("settle:lock:"+positionID, token) // Lua 脚本原子释放
```

### 7.3 缓存策略

| 数据 | 缓存 Key | TTL | 策略 |
|------|---------|-----|------|
| 用户信息（by ID）| `user:{id}` | 24h | 写后更新 |
| 用户信息（by 钱包）| HSet `user:wallet` → address | 24h | 写后更新 |
| 实时价格 | `price:{symbol}` | 5min | 读穿透，数据源回填 |
| K 线数据 | `klines:{symbol}:{interval}:{limit}` | 10min | 读穿透，数据源回填 |

---

## 8. API 接口文档

### 公开接口（无需认证）

#### 认证

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/v1/auth/nonce` | 获取登录 Nonce |
| POST | `/api/v1/auth/login` | MetaMask 签名登录 |
| POST | `/api/v1/auth/refresh` | 刷新 JWT Token |
| POST | `/api/v1/auth/register` | 注册（含邀请码）|

**登录流程：**
```
1. GET /auth/nonce?wallet_address=0x...  → 返回 nonce 字符串
2. 客户端用 MetaMask 对 nonce 签名
3. POST /auth/login { wallet_address, signature, nonce } → 返回 JWT
```

#### 行情

| Method | Path | 参数 | 说明 |
|--------|------|------|------|
| GET | `/api/v1/market/price` | `?symbol=BTCUSDT` | 获取当前价格 |
| GET | `/api/v1/market/klines` | `?symbol=BTCUSDT&interval=1m&limit=100` | 获取 K 线 |

#### 品种 / 产品信息

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/finance/coins` | 交易品种列表（分页）|
| GET | `/api/v1/finance/coins/:id` | 品种详情 |
| GET | `/api/v1/finance/products` | 理财产品列表 |
| GET | `/api/v1/finance/products/:id` | 理财产品详情 |

#### 其他

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/health` | 健康检查 |
| WS | `/ws/price` | WebSocket 实时价格推送 |

### 受保护接口（Bearer JWT）

#### 用户

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/users/me` | 当前用户信息 |
| PUT | `/api/v1/users/level` | 更新用户等级 |
| GET | `/api/v1/assets` | 查询所有代币余额 |

**GET /assets 响应示例：**
```json
{
  "balances": [
    {
      "token_symbol": "TAKER",
      "balance": "1800.00000000",
      "frozen_balance": "200.00000000",
      "available": "1600.00000000"
    }
  ]
}
```

#### 持仓

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/v1/positions` | 开仓 |
| GET | `/api/v1/positions` | 查询持仓（支持分页/过滤）|
| GET | `/api/v1/positions/:id` | 查询单个持仓 |
| PUT | `/api/v1/positions/:id/close` | 手动平仓 |

**POST /positions 请求体：**
```json
{
  "symbol": "BTCUSDT",
  "direction": "LONG",
  "open_price": "45000.00",
  "amount": "100.00",
  "token_symbol": "TAKER",
  "timeframe": "5m",
  "type": 0
}
```

**GET /positions 查询参数：**
```
?status=ACTIVE&type=0&page=1&limit=20
```
- status：ACTIVE / SETTLED / CLOSED / 空（全部）
- type：0=普通, 1=AI 预测, 空=全部
- limit 最大 100

#### AI 预测

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/v1/ai/predict` | 发起 AI 预测（生成仓位）|
| GET | `/api/v1/ai/history` | 查询 AI 预测历史 |

#### 推荐奖励

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/v1/rewards/calculate` | 计算并发放奖励 |
| GET | `/api/v1/rewards/tree` | 查询推荐树结构 |
| GET | `/api/v1/rewards/history` | 奖励历史 |

#### 理财

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/v1/finance/invest` | 购买理财产品 |
| POST | `/api/v1/finance/swap` | 闪兑 |
| POST | `/api/v1/finance/recharge` | 发起充值（链上确认后到账）|
| GET | `/api/v1/finance/recharge` | 充值记录 |
| POST | `/api/v1/finance/withdraw` | 发起提现申请（待审核）|
| GET | `/api/v1/finance/withdraw` | 提现记录 |

#### 保险钱包

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/insurance-wallet` | 获取/初始化保险钱包 |
| POST | `/api/v1/insurance-wallet` | 更新开关（AI 预测 / 事件合约）|

---

## 9. Redis 使用说明

### Key 命名规范

| 模式 | 用途 |
|------|------|
| `user:{id}` | 用户信息缓存（String, JSON）|
| `user:wallet` | 钱包地址→用户映射（Hash）|
| `price:{symbol}` | 实时价格（String, JSON, TTL=5min）|
| `klines:{symbol}:{interval}:{limit}` | K 线缓存（String, JSON, TTL=10min）|
| `lock:{key}` | 分布式锁（String, TTL=用户自定义）|
| `settlement:queue` | 结算任务队列（Set）|

### 分布式锁实现

```go
// 获取锁：SetNX + Expire
AcquireLock(key, token, ttl) → bool

// 释放锁：Lua 脚本保证原子性（仅持有者可释放）
ReleaseLock(key, token)
// Lua: if get(key)==token then del(key) end
```

---

## 10. 价格引擎设计

### DataSource 接口

```go
type DataSource interface {
    GetCurrentPrice(symbol string) (*model.PriceData, error)
    GetKlines(symbol string, interval string, limit int) ([]*model.Kline, error)
    GetPrevKlineClosePrice(symbol string, interval string, endTime time.Time) (decimal.Decimal, error)
    SupportsSymbol(symbol string) bool
}
```

### 内置数据源

#### BinanceDataSource（加密货币）
- 端点：`https://fapi.binance.com`（Binance 合约 API）
- 适用品种：BTCUSDT / ETHUSDT 等（以 USDT/BUSD/USDC 结尾）
- 免费使用，无需 API Key
- 价格缓存：5 分钟（价格波动快，TTL 较短）

#### TiingoDataSource（外汇 / 大宗商品）
- 端点：`https://api.tiingo.com`
- 适用品种：EURUSD / XAUUSD / XAGUSD / OILUSD 等
- 需要在 config 中配置 `price_engine.tiingo_api_token`
- 通过 Top of Book 接口获取 bid/ask 中间价

### 价格查询优先级

```
GetCurrentPrice(symbol)
  ├── 1. Redis 缓存（price:{symbol}）— 命中则直接返回
  └── 2. 遍历 DataSources
        ├── SupportsSymbol(symbol) ? 调用 GetCurrentPrice
        └── 成功 → 写入缓存 → 返回
```

### 注册数据源（main.go）

```go
priceService.AddDataSource(price.NewBinanceDataSource(cfg))
if cfg.PriceEngine.TiingoAPIToken != "" {
    priceService.AddDataSource(price.NewTiingoDataSource(cfg))
}
```

> 提示：也可以通过外部价格引擎直接写入 Redis `price:{symbol}` Key，无需注册数据源。

---

## 11. 认证与安全

### 登录流程（无密码，钱包签名）

```
1. 客户端发送 wallet_address，服务端生成随机 Nonce（UUID），写入 user_login_nonces，有效期 5 分钟
2. 客户端用 MetaMask 对 Nonce 文本签名（EIP-191 personal_sign）
3. 服务端验证签名：ecrecover(hash, signature) == wallet_address
4. 验证通过：签发 JWT（access_token + refresh_token），删除 Nonce
5. 后续请求：Authorization: Bearer <access_token>
```

### JWT 结构

```json
{
  "user_id": 123,
  "wallet_address": "0x...",
  "exp": 1234567890
}
```

### 中间件

- `JWTMiddleware.AuthMiddleware()`：解析 JWT，将 user_id 注入 gin.Context
- `JWTMiddleware.CORSMiddleware()`：处理跨域请求
- `middleware.ErrorHandler()`：统一错误响应格式

### 安全注意事项

- `config.yaml` 不提交真实密钥，生产使用环境变量覆盖
- 数据库连接使用 SSL（sslmode=require）
- Redis 连接建议启用 AUTH
- JWT Secret Key 建议使用 256 位随机字符串
- Nonce 验证后立即删除（一次性使用）

---

## 12. 配置说明

```yaml
server:
  port: 8080
  timeout: 30s

database:
  dsn: "host=... user=... password=... dbname=... port=5432 sslmode=disable TimeZone=UTC"
  max_idle: 10       # 最小连接池大小
  max_open: 100      # 最大连接池大小

redis:
  addr: "localhost:6379"
  password: ""
  db: 0

jwt:
  secret_key: "your-256-bit-secret"
  token_duration: 24h

price_engine:
  binance_base_url: "https://fapi.binance.com"
  tiingo_api_token: ""          # 填写后才启用 Tiingo（外汇/大宗商品）
  cache_max_age_sec: 2.0
  tiingo_symbols:               # Tiingo 支持的品种白名单
    - "xauusd"
    - "eurusd"
    - "gbpusd"
    # ...

reward:
  level_thresholds:             # 各等级所需直推人数
    0: 0
    1: 1000
    2: 5000
    3: 20000
  commission_rates:             # 各等级佣金率
    0: 0.005
    1: 0.01
    2: 0.015
    3: 0.02
```

**环境变量覆盖（生产推荐）：**

```bash
export DATABASE_DSN="host=prod-db ..."
export JWT_SECRET_KEY="xxx"
export TIINGO_API_TOKEN="xxx"
```

---

## 13. 部署指南

### 依赖服务

| 服务 | 版本要求 | 说明 |
|------|---------|------|
| PostgreSQL | 14+ | 主数据库 |
| Redis | 7+ | 缓存 + 队列 |

### 构建与运行

```bash
# 构建
go build -o eventcontract ./cmd/server

# 运行
./eventcontract
# 或指定配置文件
./eventcontract --config /etc/eventcontract/config.yaml
```

### 数据库初始化

```bash
# 执行迁移脚本
psql -U postgres -d eventcontract -f migrations/20240101000000_initial_schema.up.sql
```

> 程序启动时也会自动执行 `db.AutoMigrate()`（GORM 自动建表），**生产环境建议关闭自动迁移，改用手动执行 SQL 文件**。

### Docker 部署（参考）

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o eventcontract ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/eventcontract .
COPY config/config.yaml ./config/
EXPOSE 8080
CMD ["./eventcontract"]
```

### 健康检查

```bash
curl http://localhost:8080/api/v1/health
# → {"status":"healthy","version":"1.0.0"}
```

### 性能调优建议

1. **数据库连接池**：根据并发量调整 `max_idle` / `max_open`，建议 `max_open = 并发数 × 2`
2. **结算 Goroutine**：当持仓量大时，单 Goroutine 可能来不及在 55 秒内处理完毕，可改为并发批量处理（加 goroutine pool）
3. **价格缓存**：外部价格引擎（如 Binance WebSocket）可以直接写入 Redis，无需每次 REST 请求，大幅降低延迟
4. **推荐树查询**：`buildReferralTree` 目前是 N+1 查询，数据量大时建议改为递归 SQL CTE

---

*文档由系统自动生成，如有疑问请参阅源码或提交 Issue。*
