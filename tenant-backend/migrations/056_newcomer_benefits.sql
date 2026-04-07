-- ============================================================
-- Migration 056: 新人专享优惠系统
-- ============================================================

-- 新人福利配置
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.newcomer_benefits (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    type VARCHAR(30) NOT NULL,
    name VARCHAR(200) NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    is_enabled BOOLEAN DEFAULT true,
    valid_days INT DEFAULT 7,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 新人领取记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.newcomer_records (
    id BIGSERIAL PRIMARY KEY,
    member_id VARCHAR(100) NOT NULL,
    benefit_id VARCHAR(36) NOT NULL,
    received_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    used_at TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS idx_newcomer_records_member ON TENANT_SCHEMA_PLACEHOLDER.newcomer_records(member_id);
CREATE INDEX IF NOT EXISTS idx_newcomer_records_benefit ON TENANT_SCHEMA_PLACEHOLDER.newcomer_records(benefit_id);
