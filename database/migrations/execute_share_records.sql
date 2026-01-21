-- 在租户schema中创建 share_records 表
-- 直接在阿里云RDS PostgreSQL中执行此脚本

-- 设置租户schema
SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610;

-- Share records table (分享记录)
CREATE TABLE IF NOT EXISTS share_records (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    share_type VARCHAR(20) NOT NULL DEFAULT 'product',
    target_id VARCHAR(36) NOT NULL,
    share_channel VARCHAR(20) NOT NULL DEFAULT 'friend',
    click_count INT DEFAULT 0,
    order_count INT DEFAULT 0,
    order_amount DECIMAL(12,2) DEFAULT 0,
    commission_amount DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Share records indexes
CREATE INDEX IF NOT EXISTS idx_share_records_promoter_id ON share_records(promoter_id);
CREATE INDEX IF NOT EXISTS idx_share_records_share_type ON share_records(share_type);
CREATE INDEX IF NOT EXISTS idx_share_records_target_id ON share_records(target_id);
CREATE INDEX IF NOT EXISTS idx_share_records_created_at ON share_records(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_share_records_promoter_type ON share_records(promoter_id, share_type);

-- 验证表创建成功
SELECT 'share_records 表创建成功' as result 
WHERE EXISTS (
    SELECT FROM information_schema.tables 
    WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
    AND table_name = 'share_records'
);
