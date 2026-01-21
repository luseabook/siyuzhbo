-- 修复 shop_diy_configs 表结构
-- tenant_id 应该是 VARCHAR 而不是 BIGINT，因为代码中使用 'default' 作为值

SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610;

-- 删除旧表
DROP TABLE IF EXISTS shop_diy_configs;

-- 创建新表，tenant_id 使用 VARCHAR
CREATE TABLE shop_diy_configs (
    id SERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL DEFAULT 'default',
    config_type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, config_type)
);

CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_tenant ON shop_diy_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_type ON shop_diy_configs(config_type);
