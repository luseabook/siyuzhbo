-- 商品独立分佣策略表 (租户schema)
-- Requirements: 2.1, 6.2

CREATE TABLE IF NOT EXISTS product_commission_policy (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    enabled BOOLEAN DEFAULT false,
    first_rate DECIMAL(5,2) DEFAULT 0 CHECK (first_rate >= 0 AND first_rate <= 100),
    second_rate DECIMAL(5,2) DEFAULT 0 CHECK (second_rate >= 0 AND second_rate <= 100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id)
);

ALTER TABLE product_commission_policy
    ALTER COLUMN product_id TYPE VARCHAR(36) USING product_id::text;

-- 索引
CREATE INDEX IF NOT EXISTS idx_pcp_tenant_id ON product_commission_policy(tenant_id);
CREATE INDEX IF NOT EXISTS idx_pcp_product_id ON product_commission_policy(product_id);

-- 注释
COMMENT ON TABLE product_commission_policy IS '商品独立分佣策略表';
COMMENT ON COLUMN product_commission_policy.enabled IS '是否启用独立分佣策略';
COMMENT ON COLUMN product_commission_policy.first_rate IS '一级分佣比例(0-100)';
COMMENT ON COLUMN product_commission_policy.second_rate IS '二级分佣比例(0-100)';

ALTER TABLE product_commission_policy OWNER TO live_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE product_commission_policy TO live_user;
