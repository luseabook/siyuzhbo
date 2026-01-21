-- 创建商品评价表
-- 租户Schema: tenant_69947e17bf10cf53de12a6082a1fe610

CREATE TABLE IF NOT EXISTS tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews (
    id VARCHAR(36) PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    order_item_id VARCHAR(36),
    member_id VARCHAR(36) NOT NULL,
    member_nickname VARCHAR(100),
    member_avatar VARCHAR(500),
    rating INT NOT NULL DEFAULT 5,
    content TEXT,
    images JSONB DEFAULT '[]',
    spec_text VARCHAR(200),
    is_anonymous BOOLEAN DEFAULT FALSE,
    reply_content TEXT,
    reply_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'approved',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews(product_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews(member_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_order_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews(order_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_status ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews(status);
CREATE INDEX IF NOT EXISTS idx_product_reviews_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews(created_at DESC);
