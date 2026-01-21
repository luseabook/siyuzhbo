-- 为 promoters 表添加缺失的列
-- 执行前请先确认你的 schema 名称，将 {schema} 替换为实际的 schema 名

-- 添加 invite_code 列（邀请码）
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS invite_code VARCHAR(50);

-- 添加 parent_id 列（上级推广员）
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS parent_id VARCHAR(36);

-- 添加 level_id 列（推广员等级）
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS level_id VARCHAR(36);

-- 添加佣金相关列
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS total_sales DECIMAL(12,2) DEFAULT 0;
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS total_commission DECIMAL(12,2) DEFAULT 0;
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS withdrawn_amount DECIMAL(12,2) DEFAULT 0;
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS pending_amount DECIMAL(12,2) DEFAULT 0;
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS customer_count INT DEFAULT 0;
ALTER TABLE {schema}.promoters ADD COLUMN IF NOT EXISTS sub_promoter_count INT DEFAULT 0;

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_promoters_invite_code ON {schema}.promoters(invite_code);
CREATE INDEX IF NOT EXISTS idx_promoters_parent_id ON {schema}.promoters(parent_id);

-- 创建推广员等级表（如果不存在）
CREATE TABLE IF NOT EXISTS {schema}.promoter_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    commission_rate DECIMAL(5,2) DEFAULT 10,
    level2_rate DECIMAL(5,2) DEFAULT 5,
    sort_order INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认等级
INSERT INTO {schema}.promoter_levels (id, name, commission_rate, sort_order, created_at, updated_at)
SELECT gen_random_uuid()::text, '普通推广员', 10, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM {schema}.promoter_levels LIMIT 1);
