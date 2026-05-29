-- ============================================================
-- Migration 060: 商品评价表
-- ============================================================

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.product_reviews (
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
    is_anonymous BOOLEAN DEFAULT false,
    reply_content TEXT,
    reply_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'approved',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS order_id VARCHAR(36);
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS order_item_id VARCHAR(36);
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS member_nickname VARCHAR(100);
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS member_avatar VARCHAR(500);
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS images JSONB DEFAULT '[]';
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS spec_text VARCHAR(200);
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS is_anonymous BOOLEAN DEFAULT false;
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS reply_content TEXT;
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS reply_at TIMESTAMP;
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'approved';
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT NOW();
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW();
ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews ALTER COLUMN product_id TYPE VARCHAR(36) USING product_id::text;

CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews(product_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_member_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews(member_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_order_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews(order_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_status ON TENANT_SCHEMA_PLACEHOLDER.product_reviews(status);
CREATE INDEX IF NOT EXISTS idx_product_reviews_created_at ON TENANT_SCHEMA_PLACEHOLDER.product_reviews(created_at DESC);
