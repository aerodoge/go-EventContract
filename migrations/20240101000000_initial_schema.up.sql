-- Migration: initial_schema
-- Created: 2024-01-01 00:00:00

BEGIN;

-- 用户表
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    wallet_address VARCHAR(255) UNIQUE NOT NULL,
    user_level INT DEFAULT 0,
    user_level_type INT DEFAULT 0,
    referrer_id BIGINT,
    referrer_code VARCHAR(255) UNIQUE,
    balance DECIMAL(20, 8) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 持仓表
CREATE TABLE positions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    open_price DECIMAL(20, 8) NOT NULL,
    close_price DECIMAL(20, 8),
    amount DECIMAL(20, 8) NOT NULL,
    token_symbol VARCHAR(20) DEFAULT 'TAKER',
    timeframe VARCHAR(10) NOT NULL,
    status VARCHAR(20) DEFAULT 'ACTIVE',
    type INT DEFAULT 0,
    ai_prediction_ref VARCHAR(255),
    settlement_time TIMESTAMP WITH TIME ZONE,
    settled_at TIMESTAMP WITH TIME ZONE,
    profit_loss DECIMAL(20, 8),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 价格快照表
CREATE TABLE price_snapshots (
    id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(50) NOT NULL,
    price DECIMAL(20, 8) NOT NULL,
    source VARCHAR(100) NOT NULL,
    position_id BIGINT,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    FOREIGN KEY (position_id) REFERENCES positions(id) ON DELETE SET NULL
);

-- 奖励表
CREATE TABLE rewards (
    id BIGSERIAL PRIMARY KEY,
    referrer_id BIGINT NOT NULL,
    referral_id BIGINT NOT NULL,
    amount DECIMAL(20, 8) NOT NULL,
    reward_type VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'PENDING',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    FOREIGN KEY (referrer_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (referral_id) REFERENCES users(id) ON DELETE CASCADE
);

-- AI预测表
CREATE TABLE ai_predictions (
    id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(50) NOT NULL,
    timeframe VARCHAR(10) NOT NULL,
    prediction VARCHAR(10) NOT NULL,
    confidence DECIMAL(5, 4) NOT NULL,
    reference_id VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_users_wallet_address ON users(wallet_address);
CREATE INDEX idx_positions_user_id ON positions(user_id);
CREATE INDEX idx_positions_symbol ON positions(symbol);
CREATE INDEX idx_positions_status ON positions(status);
CREATE INDEX idx_price_snapshots_symbol ON price_snapshots(symbol);
CREATE INDEX idx_rewards_referrer_id ON rewards(referrer_id);
CREATE INDEX idx_rewards_referral_id ON rewards(referral_id);
CREATE INDEX idx_ai_predictions_symbol ON ai_predictions(symbol);

COMMIT;