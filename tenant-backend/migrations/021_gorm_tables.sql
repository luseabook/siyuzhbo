-- GORM 需要的表（在 public schema 中）
-- 这些表用于定时任务和其他 GORM 功能

-- 设置 search_path 到 public
SET search_path TO public;

-- 库存锁定表
CREATE TABLE IF NOT EXISTS stock_locks (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    quantity INT NOT NULL,
    status VARCHAR(20) DEFAULT 'locked',
    expire_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_locks_order_id ON stock_locks(order_id);
CREATE INDEX IF NOT EXISTS idx_stock_locks_status ON stock_locks(status);

-- 秒杀活动表
CREATE TABLE IF NOT EXISTS seckill_activities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_activities_status ON seckill_activities(status);

-- 秒杀商品表
CREATE TABLE IF NOT EXISTS seckill_products (
    id SERIAL PRIMARY KEY,
    activity_id INT NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    seckill_price DECIMAL(10,2) NOT NULL,
    stock INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON seckill_products(activity_id);

-- 秒杀订单表
CREATE TABLE IF NOT EXISTS seckill_orders (
    id SERIAL PRIMARY KEY,
    activity_id INT NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_orders_activity_id ON seckill_orders(activity_id);

-- 拼团活动表
CREATE TABLE IF NOT EXISTS groupon_activities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    groupon_price DECIMAL(10,2) NOT NULL,
    group_size INT DEFAULT 2,
    time_limit INT DEFAULT 24,
    status VARCHAR(20) DEFAULT 'active',
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_activities_status ON groupon_activities(status);

-- 拼团组表
CREATE TABLE IF NOT EXISTS groupon_groups (
    id SERIAL PRIMARY KEY,
    activity_id INT NOT NULL,
    leader_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    status VARCHAR(20) DEFAULT 'pending',
    expire_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON groupon_groups(activity_id);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_status ON groupon_groups(status);

-- 拼团成员表
CREATE TABLE IF NOT EXISTS groupon_members (
    id SERIAL PRIMARY KEY,
    group_id INT NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    is_leader BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_members_group_id ON groupon_members(group_id);

-- 佣金表（public schema）
CREATE TABLE IF NOT EXISTS commissions (
    id SERIAL PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    order_item_id VARCHAR(36),
    amount DECIMAL(10,2) NOT NULL,
    level INT DEFAULT 1,
    status VARCHAR(20) DEFAULT 'pending',
    freeze_until TIMESTAMP,
    frozen_at TIMESTAMP,
    settled_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON commissions(promoter_id);
CREATE INDEX IF NOT EXISTS idx_commissions_status ON commissions(status);

-- 红包表
CREATE TABLE IF NOT EXISTS red_packets (
    id SERIAL PRIMARY KEY,
    room_id VARCHAR(36),
    name VARCHAR(255),
    total_amount DECIMAL(10,2) NOT NULL,
    total_count INT NOT NULL,
    claimed_amount DECIMAL(10,2) DEFAULT 0,
    claimed_count INT DEFAULT 0,
    type VARCHAR(20) DEFAULT 'random',
    status VARCHAR(20) DEFAULT 'pending',
    scheduled_at TIMESTAMP,
    sent_at TIMESTAMP,
    expired_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_red_packets_room_id ON red_packets(room_id);
CREATE INDEX IF NOT EXISTS idx_red_packets_status ON red_packets(status);

-- 完成
SELECT 'GORM tables created successfully!' as result;
