-- 库存预扣机制
-- 用于直播秒杀场景，用户下单时预扣库存，超时未支付自动释放

SET search_path TO tenant_dev_tenant_001;

-- 库存锁定表
CREATE TABLE IF NOT EXISTS stock_locks (
    id VARCHAR(36) PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    order_id VARCHAR(36), -- 关联订单，下单时生成
    member_id VARCHAR(36) NOT NULL,
    quantity INT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'locked', -- locked, confirmed, released, expired
    lock_reason VARCHAR(20) NOT NULL DEFAULT 'order', -- order(下单), cart(购物车)
    expire_at TIMESTAMP NOT NULL, -- 锁定过期时间
    confirmed_at TIMESTAMP, -- 确认时间（支付成功）
    released_at TIMESTAMP, -- 释放时间
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_stock_locks_product_id ON stock_locks(product_id);
CREATE INDEX idx_stock_locks_sku_id ON stock_locks(sku_id);
CREATE INDEX idx_stock_locks_order_id ON stock_locks(order_id);
CREATE INDEX idx_stock_locks_member_id ON stock_locks(member_id);
CREATE INDEX idx_stock_locks_status ON stock_locks(status);
CREATE INDEX idx_stock_locks_expire_at ON stock_locks(expire_at);

-- 给商品表和SKU表添加锁定库存字段
ALTER TABLE products ADD COLUMN IF NOT EXISTS locked_stock INT DEFAULT 0;
ALTER TABLE product_skus ADD COLUMN IF NOT EXISTS locked_stock INT DEFAULT 0;

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.stock_locks IS '库存锁定表';
COMMENT ON COLUMN tenant_dev_tenant_001.stock_locks.expire_at IS '锁定过期时间，默认15分钟';
COMMENT ON COLUMN tenant_dev_tenant_001.products.locked_stock IS '锁定库存数量';
