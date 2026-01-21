-- 营销活动表：秒杀、拼团
-- 配合前端已有的秒杀和拼团功能

SET search_path TO tenant_dev_tenant_001;

-- ==================== 秒杀活动 ====================

-- 秒杀活动表
CREATE TABLE IF NOT EXISTS seckill_activities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending, active, ended
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_seckill_activities_status ON seckill_activities(status);
CREATE INDEX idx_seckill_activities_time ON seckill_activities(start_time, end_time);

-- 秒杀商品表
CREATE TABLE IF NOT EXISTS seckill_products (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL REFERENCES seckill_activities(id),
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    sku_id VARCHAR(36),
    seckill_price DECIMAL(10,2) NOT NULL, -- 秒杀价
    original_price DECIMAL(10,2) NOT NULL, -- 原价
    stock INT NOT NULL, -- 秒杀库存
    sold INT DEFAULT 0, -- 已售数量
    limit_per_user INT DEFAULT 1, -- 每人限购
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_seckill_products_activity_id ON seckill_products(activity_id);
CREATE INDEX idx_seckill_products_product_id ON seckill_products(product_id);

-- 秒杀订单记录（用于限购校验）
CREATE TABLE IF NOT EXISTS seckill_orders (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    seckill_product_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    quantity INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(activity_id, seckill_product_id, member_id, order_id)
);

CREATE INDEX idx_seckill_orders_member ON seckill_orders(activity_id, seckill_product_id, member_id);

-- ==================== 拼团活动 ====================

-- 拼团活动表
CREATE TABLE IF NOT EXISTS groupon_activities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    sku_id VARCHAR(36),
    groupon_price DECIMAL(10,2) NOT NULL, -- 拼团价
    original_price DECIMAL(10,2) NOT NULL, -- 原价
    group_size INT NOT NULL DEFAULT 2, -- 成团人数
    time_limit INT NOT NULL DEFAULT 24, -- 成团时限（小时）
    stock INT NOT NULL, -- 活动库存
    sold INT DEFAULT 0,
    limit_per_user INT DEFAULT 1, -- 每人限购
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending, active, ended
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_groupon_activities_status ON groupon_activities(status);
CREATE INDEX idx_groupon_activities_product_id ON groupon_activities(product_id);

-- 拼团表
CREATE TABLE IF NOT EXISTS groupon_groups (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL REFERENCES groupon_activities(id),
    leader_id VARCHAR(36) NOT NULL, -- 团长（发起人）
    current_count INT DEFAULT 1, -- 当前人数
    target_count INT NOT NULL, -- 目标人数
    status VARCHAR(20) DEFAULT 'pending', -- pending(待成团), success(已成团), failed(已失败)
    expire_at TIMESTAMP NOT NULL, -- 过期时间
    success_at TIMESTAMP, -- 成团时间
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_groupon_groups_activity_id ON groupon_groups(activity_id);
CREATE INDEX idx_groupon_groups_leader_id ON groupon_groups(leader_id);
CREATE INDEX idx_groupon_groups_status ON groupon_groups(status);
CREATE INDEX idx_groupon_groups_expire ON groupon_groups(expire_at);

-- 拼团成员表
CREATE TABLE IF NOT EXISTS groupon_members (
    id VARCHAR(36) PRIMARY KEY,
    group_id VARCHAR(36) NOT NULL REFERENCES groupon_groups(id),
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    is_leader BOOLEAN DEFAULT false,
    joined_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(group_id, member_id)
);

CREATE INDEX idx_groupon_members_group_id ON groupon_members(group_id);
CREATE INDEX idx_groupon_members_member_id ON groupon_members(member_id);

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.seckill_activities IS '秒杀活动表';
COMMENT ON TABLE tenant_dev_tenant_001.seckill_products IS '秒杀商品表';
COMMENT ON TABLE tenant_dev_tenant_001.seckill_orders IS '秒杀订单记录表';
COMMENT ON TABLE tenant_dev_tenant_001.groupon_activities IS '拼团活动表';
COMMENT ON TABLE tenant_dev_tenant_001.groupon_groups IS '拼团表';
COMMENT ON TABLE tenant_dev_tenant_001.groupon_members IS '拼团成员表';
