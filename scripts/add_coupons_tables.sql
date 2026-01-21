-- Coupons Tables
-- Run this script to add coupons tables to tenant schema

-- Set the schema (replace with actual tenant schema)
SET search_path TO tenant_ffa8d2aa78b65459ed1f47c8ab9ebaf6;

-- Coupons table (coupon templates)
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL DEFAULT 'full_reduce', -- full_reduce, discount, product
    value DECIMAL(12, 2) NOT NULL DEFAULT 0, -- 优惠金额或折扣率
    min_price DECIMAL(12, 2) NOT NULL DEFAULT 0, -- 最低消费金额
    use_start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    use_end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    total INTEGER NOT NULL DEFAULT 0, -- 发放总量，0表示不限量
    remain INTEGER NOT NULL DEFAULT 0, -- 剩余数量
    per_limit INTEGER NOT NULL DEFAULT 1, -- 每人限领数量
    scope VARCHAR(50) NOT NULL DEFAULT 'all', -- all, category, product
    scope_ids TEXT DEFAULT '', -- 适用范围ID，逗号分隔
    receive_type VARCHAR(50) NOT NULL DEFAULT 'manual', -- manual, auto, admin
    status VARCHAR(50) NOT NULL DEFAULT 'draft', -- draft, active, paused, expired, finished
    receive_count INTEGER NOT NULL DEFAULT 0, -- 已领取数量
    use_count INTEGER NOT NULL DEFAULT 0, -- 已使用数量
    description TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User coupons table (user's received coupons)
CREATE TABLE IF NOT EXISTS user_coupons (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'unused', -- unused, used, expired
    used_at TIMESTAMP WITH TIME ZONE,
    used_order_id VARCHAR(36),
    source VARCHAR(50) DEFAULT 'claim', -- claim, admin, activity, system
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, coupon_id, created_at)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_coupons_status ON coupons(status);
CREATE INDEX IF NOT EXISTS idx_coupons_type ON coupons(type);
CREATE INDEX IF NOT EXISTS idx_coupons_use_end_time ON coupons(use_end_time);
CREATE INDEX IF NOT EXISTS idx_user_coupons_user_id ON user_coupons(user_id);
CREATE INDEX IF NOT EXISTS idx_user_coupons_coupon_id ON user_coupons(coupon_id);
CREATE INDEX IF NOT EXISTS idx_user_coupons_status ON user_coupons(status);

-- Comments
COMMENT ON TABLE coupons IS '优惠券模板表';
COMMENT ON COLUMN coupons.type IS '优惠券类型: full_reduce=满减券, discount=折扣券, product=商品券';
COMMENT ON COLUMN coupons.value IS '优惠金额(满减券)或折扣率(折扣券，如0.8表示8折)';
COMMENT ON COLUMN coupons.min_price IS '最低消费金额，0表示无门槛';
COMMENT ON COLUMN coupons.scope IS '适用范围: all=全场通用, category=指定分类, product=指定商品';
COMMENT ON COLUMN coupons.receive_type IS '领取方式: manual=用户领取, auto=自动发放, admin=管理员发放';
COMMENT ON COLUMN coupons.status IS '状态: draft=草稿, active=进行中, paused=已暂停, expired=已过期, finished=已领完';

COMMENT ON TABLE user_coupons IS '用户优惠券表';
COMMENT ON COLUMN user_coupons.status IS '状态: unused=未使用, used=已使用, expired=已过期';
COMMENT ON COLUMN user_coupons.source IS '来源: claim=用户领取, admin=管理员发放, activity=活动发放, system=系统发放';
