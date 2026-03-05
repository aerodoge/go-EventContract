-- Migration: initial_schema
-- Created: 2024-01-01 00:00:00

BEGIN;

-- 删除表
DROP TABLE IF EXISTS ai_predictions;
DROP TABLE IF EXISTS rewards;
DROP TABLE IF EXISTS price_snapshots;
DROP TABLE IF EXISTS positions;
DROP TABLE IF EXISTS users;

-- 删除索引（如果需要）
-- DROP INDEX idx_users_wallet_address;
-- DROP INDEX idx_positions_user_id;
-- DROP INDEX idx_positions_symbol;
-- DROP INDEX idx_positions_status;
-- DROP INDEX idx_price_snapshots_symbol;
-- DROP INDEX idx_rewards_referrer_id;
-- DROP INDEX idx_rewards_referral_id;
-- DROP INDEX idx_ai_predictions_symbol;

COMMIT;