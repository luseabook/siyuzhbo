-- 添加 DIY 页面表
-- 此迁移需要在每个租户 schema 中执行

-- DIY Pages table (店铺装修页面)
CREATE TABLE IF NOT EXISTS diy_pages (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'home',
    config JSONB NOT NULL DEFAULT '{}',
    is_published BOOLEAN NOT NULL DEFAULT false,
    is_home BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- DIY Pages indexes
CREATE INDEX IF NOT EXISTS idx_diy_pages_type ON diy_pages(type);
CREATE INDEX IF NOT EXISTS idx_diy_pages_is_home ON diy_pages(is_home);
CREATE INDEX IF NOT EXISTS idx_diy_pages_is_published ON diy_pages(is_published);

-- Shop DIY Configs table (店铺装修配置)
CREATE TABLE IF NOT EXISTS shop_diy_configs (
    id SERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL DEFAULT 'default',
    config_type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, config_type)
);

-- Shop DIY Configs index
CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_type ON shop_diy_configs(config_type);
