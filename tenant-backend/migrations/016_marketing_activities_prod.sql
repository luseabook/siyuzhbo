-- 营销活动表：秒杀、拼团
-- 生产环境迁移脚本

SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610;

-- ==================== 秒杀活动 ====================

-- 秒杀活动表
CREATE TABLE IF NOT EXISTS seckill_activities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_activities_status ON seckill_activities(status);
CREATE INDEX IF NOT EXISTS idx_seckill_activities_time ON seckill_activities(start_time, end_time);

-- 秒杀商品表
CREATE TABLE IF NOT EXISTS seckill_products (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL REFERENCES seckill_activities(id),
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    seckill_price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2) NOT NULL,
    stock INT NOT NULL,
    sold INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON seckill_products(activity_id);
CREATE INDEX IF NOT EXISTS idx_seckill_products_product_id ON seckill_products(product_id);

-- 秒杀订单记录
CREATE TABLE IF NOT EXISTS seckill_orders (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    seckill_product_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    quantity INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seckill_orders_member ON seckill_orders(activity_id, seckill_product_id, member_id);

-- ==================== 拼团活动 ====================

-- 拼团活动表
CREATE TABLE IF NOT EXISTS groupon_activities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    groupon_price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2) NOT NULL,
    group_size INT NOT NULL DEFAULT 2,
    time_limit INT NOT NULL DEFAULT 24,
    stock INT NOT NULL,
    sold INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_activities_status ON groupon_activities(status);
CREATE INDEX IF NOT EXISTS idx_groupon_activities_product_id ON groupon_activities(product_id);

-- 拼团表
CREATE TABLE IF NOT EXISTS groupon_groups (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL REFERENCES groupon_activities(id),
    leader_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    current_count INT DEFAULT 1,
    target_count INT NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    expire_at TIMESTAMP NOT NULL,
    success_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON groupon_groups(activity_id);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_leader_id ON groupon_groups(leader_id);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_status ON groupon_groups(status);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_expire ON groupon_groups(expire_at);

-- 拼团成员表
CREATE TABLE IF NOT EXISTS groupon_members (
    id VARCHAR(36) PRIMARY KEY,
    group_id VARCHAR(36) NOT NULL REFERENCES groupon_groups(id),
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    is_leader BOOLEAN DEFAULT false,
    joined_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_groupon_members_group_id ON groupon_members(group_id);
CREATE INDEX IF NOT EXISTS idx_groupon_members_member_id ON groupon_members(member_id);

RESET search_path;
