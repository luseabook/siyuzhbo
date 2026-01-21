-- 创建 DIY 页面表
SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610;

CREATE TABLE IF NOT EXISTS diy_pages (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'custom',
    config JSONB NOT NULL DEFAULT '{}',
    is_published BOOLEAN NOT NULL DEFAULT false,
    is_home BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_diy_pages_type ON diy_pages(type);
CREATE INDEX IF NOT EXISTS idx_diy_pages_is_home ON diy_pages(is_home);

-- 插入默认首页
INSERT INTO diy_pages (id, name, type, config, is_published, is_home)
VALUES (
    'default-home',
    '默认首页',
    'home',
    '{"page":{"title":"首页","backgroundColor":"#f5f5f5","backgroundImage":""},"components":[{"id":"banner_1","type":"banner","name":"轮播图","props":{"images":[],"height":300,"autoplay":true,"interval":3000,"indicatorType":"dot"}}]}',
    true,
    true
) ON CONFLICT (id) DO NOTHING;
