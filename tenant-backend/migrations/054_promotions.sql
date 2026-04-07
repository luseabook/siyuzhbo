-- ============================================================
-- Migration 054: 满减满折促销系统
-- ============================================================

-- 促销活动
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.promotions (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(30) NOT NULL,
    rules JSONB NOT NULL DEFAULT '[]',
    scope VARCHAR(20) DEFAULT 'all',
    scope_ids TEXT[] DEFAULT '{}',
    status VARCHAR(20) DEFAULT 'draft',
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    priority INT DEFAULT 0,
    stackable BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_promotions_status ON TENANT_SCHEMA_PLACEHOLDER.promotions(status, start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_promotions_type ON TENANT_SCHEMA_PLACEHOLDER.promotions(type);

-- 促销参与记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.promotion_records (
    id BIGSERIAL PRIMARY KEY,
    promotion_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    member_id VARCHAR(100),
    discount_amount DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_promo_records_promo ON TENANT_SCHEMA_PLACEHOLDER.promotion_records(promotion_id);
CREATE INDEX IF NOT EXISTS idx_promo_records_order ON TENANT_SCHEMA_PLACEHOLDER.promotion_records(order_id);
