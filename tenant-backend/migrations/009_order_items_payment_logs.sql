-- 订单明细表和支付流水表
-- 用于完善订单系统和财务对账

SET search_path TO tenant_dev_tenant_001;

-- 订单明细表
CREATE TABLE IF NOT EXISTS order_items (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL REFERENCES orders(id),
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    product_name VARCHAR(255) NOT NULL,
    product_image VARCHAR(500),
    sku_specs JSONB,
    price DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    total_amount DECIMAL(10,2) NOT NULL,
    refund_status VARCHAR(20) DEFAULT 'none', -- none, partial, full
    refund_amount DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- 支付流水表
CREATE TABLE IF NOT EXISTS payment_logs (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL REFERENCES orders(id),
    order_no VARCHAR(50) NOT NULL,
    transaction_no VARCHAR(100), -- 第三方支付流水号
    pay_channel VARCHAR(20) NOT NULL, -- wechat, alipay, balance
    pay_type VARCHAR(20) NOT NULL, -- pay, refund
    amount DECIMAL(10,2) NOT NULL,
    original_amount DECIMAL(10,2), -- 原始订单金额
    actual_amount DECIMAL(10,2), -- 实际支付金额（含随机零头）
    random_cents INTEGER DEFAULT 0, -- 随机零头（单位：分）
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, success, failed
    raw_data JSONB, -- 第三方回调原始数据
    remark TEXT,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_payment_logs_order_id ON payment_logs(order_id);
CREATE INDEX idx_payment_logs_order_no ON payment_logs(order_no);
CREATE INDEX idx_payment_logs_transaction_no ON payment_logs(transaction_no);
CREATE INDEX idx_payment_logs_status ON payment_logs(status);
CREATE INDEX idx_payment_logs_created_at ON payment_logs(created_at);

-- 库存变动日志表
CREATE TABLE IF NOT EXISTS stock_logs (
    id VARCHAR(36) PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    type VARCHAR(20) NOT NULL, -- in(入库), out(出库), lock(锁定), unlock(解锁), sale(销售扣减)
    quantity INT NOT NULL, -- 正数增加，负数减少
    before_stock INT NOT NULL,
    after_stock INT NOT NULL,
    related_order_id VARCHAR(36),
    remark TEXT,
    operator_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_stock_logs_product_id ON stock_logs(product_id);
CREATE INDEX idx_stock_logs_sku_id ON stock_logs(sku_id);
CREATE INDEX idx_stock_logs_type ON stock_logs(type);
CREATE INDEX idx_stock_logs_created_at ON stock_logs(created_at);

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.order_items IS '订单明细表';
COMMENT ON TABLE tenant_dev_tenant_001.payment_logs IS '支付流水表';
COMMENT ON TABLE tenant_dev_tenant_001.stock_logs IS '库存变动日志表';
