-- 店铺装修配置表
CREATE TABLE IF NOT EXISTS shop_diy_configs (
    id SERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    config_type VARCHAR(50) NOT NULL, -- theme, floating_menu, user_center, category, product_detail
    config JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, config_type)
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_tenant ON shop_diy_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_type ON shop_diy_configs(config_type);

-- 注释
COMMENT ON TABLE shop_diy_configs IS '店铺装修配置表';
COMMENT ON COLUMN shop_diy_configs.tenant_id IS '租户ID';
COMMENT ON COLUMN shop_diy_configs.config_type IS '配置类型: theme-主题风格, floating_menu-悬浮菜单, user_center-个人中心, category-商品分类, product_detail-商品详情';
COMMENT ON COLUMN shop_diy_configs.config IS '配置内容JSON';
