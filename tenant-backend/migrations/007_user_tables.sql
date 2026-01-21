-- 用户地址表
CREATE TABLE IF NOT EXISTS user_addresses (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    name VARCHAR(50) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    province VARCHAR(50) NOT NULL,
    city VARCHAR(50) NOT NULL,
    district VARCHAR(50) NOT NULL,
    detail VARCHAR(255) NOT NULL,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_addresses_user_id ON user_addresses(user_id);

-- 购物车表
CREATE TABLE IF NOT EXISTS cart_items (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    sku_id VARCHAR(36) REFERENCES product_skus(id),
    quantity INT NOT NULL DEFAULT 1,
    selected BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_cart_items_user_id ON cart_items(user_id);
CREATE UNIQUE INDEX idx_cart_items_user_product_sku ON cart_items(user_id, product_id, sku_id);

-- 用户收藏表
CREATE TABLE IF NOT EXISTS user_collections (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, product_id)
);

CREATE INDEX idx_user_collections_user_id ON user_collections(user_id);

-- 优惠券模板表
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'fixed', -- fixed: 固定金额, percent: 百分比
    amount DECIMAL(10,2) NOT NULL, -- 优惠金额或百分比
    min_amount DECIMAL(10,2) NOT NULL DEFAULT 0, -- 最低消费金额
    max_discount DECIMAL(10,2), -- 最大优惠金额(百分比券用)
    total_count INT NOT NULL DEFAULT 0, -- 发放总量, 0表示不限
    used_count INT NOT NULL DEFAULT 0, -- 已领取数量
    per_limit INT NOT NULL DEFAULT 1, -- 每人限领数量
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, inactive
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 用户优惠券表
CREATE TABLE IF NOT EXISTS user_coupons (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL REFERENCES coupons(id),
    status VARCHAR(20) NOT NULL DEFAULT 'unused', -- unused, used, expired
    used_at TIMESTAMP,
    used_order_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_coupons_user_id ON user_coupons(user_id);
CREATE INDEX idx_user_coupons_status ON user_coupons(user_id, status);

-- 推广员等级表
CREATE TABLE IF NOT EXISTS promoter_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    icon VARCHAR(255),
    sort_order INT NOT NULL DEFAULT 0,
    commission_rate_1 DECIMAL(5,4) NOT NULL DEFAULT 0.1, -- 一级佣金比例
    commission_rate_2 DECIMAL(5,4) NOT NULL DEFAULT 0.05, -- 二级佣金比例
    upgrade_type VARCHAR(20) NOT NULL DEFAULT 'sales', -- sales, orders, sub_count, manual
    upgrade_sales_amount DECIMAL(10,2) DEFAULT 0,
    upgrade_order_count INT DEFAULT 0,
    upgrade_sub_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 推广员表
CREATE TABLE IF NOT EXISTS promoters (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    phone VARCHAR(20),
    level_id VARCHAR(36) NOT NULL REFERENCES promoter_levels(id),
    parent_id VARCHAR(36) REFERENCES promoters(id),
    total_sales DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_commission DECIMAL(12,2) NOT NULL DEFAULT 0,
    withdrawn_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    pending_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    customer_count INT NOT NULL DEFAULT 0,
    sub_promoter_count INT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, disabled
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_promoters_member_id ON promoters(member_id);
CREATE INDEX idx_promoters_parent_id ON promoters(parent_id);

-- 分佣记录表
CREATE TABLE IF NOT EXISTS commissions (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL REFERENCES orders(id),
    promoter_id VARCHAR(36) NOT NULL REFERENCES promoters(id),
    level INT NOT NULL DEFAULT 1, -- 1: 一级佣金, 2: 二级佣金
    order_amount DECIMAL(10,2) NOT NULL,
    commission_rate DECIMAL(5,4) NOT NULL,
    commission_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, settled, withdrawn, rollback
    settled_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_commissions_promoter_id ON commissions(promoter_id);
CREATE INDEX idx_commissions_order_id ON commissions(order_id);
CREATE INDEX idx_commissions_status ON commissions(promoter_id, status);

-- 提现记录表
CREATE TABLE IF NOT EXISTS withdraws (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL REFERENCES promoters(id),
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, approved, rejected, paid
    remark TEXT,
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_withdraws_promoter_id ON withdraws(promoter_id);
CREATE INDEX idx_withdraws_status ON withdraws(status);
