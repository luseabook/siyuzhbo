-- Watch Rewards Tables
-- Run this script to add watch rewards tables to tenant schema

-- Set the schema (replace with actual tenant schema)
SET search_path TO tenant_ffa8d2aa78b65459ed1f47c8ab9ebaf6;

-- Watch rewards configuration table
CREATE TABLE IF NOT EXISTS watch_rewards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL DEFAULT 'cash', -- cash, points, coupon
    status VARCHAR(50) NOT NULL DEFAULT 'draft', -- draft, active, paused, ended
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    watch_duration INTEGER NOT NULL DEFAULT 300, -- Required watch duration in seconds
    auto_claim BOOLEAN NOT NULL DEFAULT false,
    auto_claim_delay INTEGER NOT NULL DEFAULT 0, -- Delay in seconds before auto claim
    total_budget DECIMAL(12, 2) NOT NULL DEFAULT 0,
    used_budget DECIMAL(12, 2) NOT NULL DEFAULT 0,
    max_participants INTEGER NOT NULL DEFAULT 0, -- 0 = unlimited
    participants INTEGER NOT NULL DEFAULT 0,
    level_rewards JSONB DEFAULT '[]', -- Different rewards per member level
    coupon_id VARCHAR(255), -- Coupon ID for coupon type rewards
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Watch reward records table (user participation)
CREATE TABLE IF NOT EXISTS watch_reward_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reward_id UUID NOT NULL REFERENCES watch_rewards(id) ON DELETE CASCADE,
    room_id VARCHAR(255) NOT NULL,
    member_id VARCHAR(255) NOT NULL,
    watch_duration INTEGER NOT NULL DEFAULT 0, -- Actual watch duration in seconds
    amount DECIMAL(12, 2) NOT NULL DEFAULT 0, -- Reward amount
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, eligible, claimed, expired
    joined_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    eligible_at TIMESTAMP WITH TIME ZONE,
    claimed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(reward_id, member_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_watch_rewards_room_id ON watch_rewards(room_id);
CREATE INDEX IF NOT EXISTS idx_watch_rewards_status ON watch_rewards(status);
CREATE INDEX IF NOT EXISTS idx_watch_rewards_start_time ON watch_rewards(start_time);
CREATE INDEX IF NOT EXISTS idx_watch_reward_records_reward_id ON watch_reward_records(reward_id);
CREATE INDEX IF NOT EXISTS idx_watch_reward_records_member_id ON watch_reward_records(member_id);
CREATE INDEX IF NOT EXISTS idx_watch_reward_records_status ON watch_reward_records(status);

-- Comments
COMMENT ON TABLE watch_rewards IS '观看奖励配置表';
COMMENT ON COLUMN watch_rewards.type IS '奖励类型: cash=现金红包, points=积分, coupon=优惠券';
COMMENT ON COLUMN watch_rewards.status IS '状态: draft=草稿, active=进行中, paused=暂停, ended=已结束';
COMMENT ON COLUMN watch_rewards.watch_duration IS '需要观看的时长(秒)';
COMMENT ON COLUMN watch_rewards.auto_claim IS '是否自动领取';
COMMENT ON COLUMN watch_rewards.level_rewards IS '不同会员等级的奖励配置';

COMMENT ON TABLE watch_reward_records IS '观看奖励参与记录表';
COMMENT ON COLUMN watch_reward_records.status IS '状态: pending=等待中, eligible=可领取, claimed=已领取, expired=已过期';
