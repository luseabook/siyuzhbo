-- 修复秒杀和拼团表缺失的列和表
-- 此脚本需要在租户 schema 下执行
-- 使用方法: SET search_path TO your_tenant_schema; 然后执行此脚本

-- ==================== 秒杀活动表 ====================

-- 创建秒杀活动表（如果不存在）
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

-- 为秒杀活动表添加 sort_order 列（如果不存在）
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'seckill_activities' AND column_name = 'sort_order'
    ) THEN
        ALTER TABLE seckill_activities ADD COLUMN sort_order INT DEFAULT 0;
    END IF;
END $$;

-- 创建秒杀商品表（如果不存在）
CREATE TABLE IF NOT EXISTS seckill_products (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36),
    sku_id VARCHAR(36),
    seckill_price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    sold INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 为秒杀商品表添加 sort_order 列（如果不存在）
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'seckill_products' AND column_name = 'sort_order'
    ) THEN
        ALTER TABLE seckill_products ADD COLUMN sort_order INT DEFAULT 0;
    END IF;
END $$;

-- 创建秒杀订单表（如果不存在）
CREATE TABLE IF NOT EXISTS seckill_orders (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    seckill_product_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ==================== 拼团活动表 ====================

-- 创建拼团活动表（如果不存在）
CREATE TABLE IF NOT EXISTS groupon_activities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    product_id VARCHAR(36),
    sku_id VARCHAR(36),
    groupon_price DECIMAL(10,2) NOT NULL DEFAULT 0,
    original_price DECIMAL(10,2) NOT NULL DEFAULT 0,
    group_size INT NOT NULL DEFAULT 2,
    time_limit INT NOT NULL DEFAULT 24,
    stock INT NOT NULL DEFAULT 0,
    sold INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    start_time TIMESTAMP NOT NULL DEFAULT NOW(),
    end_time TIMESTAMP NOT NULL DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'pending',
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 创建拼团组表（如果不存在）
CREATE TABLE IF NOT EXISTS groupon_groups (
    id VARCHAR(36) PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    leader_id VARCHAR(36) NOT NULL,
    current_count INT DEFAULT 1,
    target_count INT NOT NULL DEFAULT 2,
    status VARCHAR(20) DEFAULT 'pending',
    expire_at TIMESTAMP NOT NULL DEFAULT NOW(),
    success_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 创建拼团成员表（如果不存在）
CREATE TABLE IF NOT EXISTS groupon_members (
    id VARCHAR(36) PRIMARY KEY,
    group_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    is_leader BOOLEAN DEFAULT false,
    joined_at TIMESTAMP DEFAULT NOW()
);

-- ==================== 创建索引 ====================

CREATE INDEX IF NOT EXISTS idx_seckill_activities_status ON seckill_activities(status);
CREATE INDEX IF NOT EXISTS idx_seckill_activities_time ON seckill_activities(start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON seckill_products(activity_id);
CREATE INDEX IF NOT EXISTS idx_seckill_orders_member ON seckill_orders(activity_id, member_id);

CREATE INDEX IF NOT EXISTS idx_groupon_activities_status ON groupon_activities(status);
CREATE INDEX IF NOT EXISTS idx_groupon_activities_time ON groupon_activities(start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON groupon_groups(activity_id);
CREATE INDEX IF NOT EXISTS idx_groupon_groups_status ON groupon_groups(status);
CREATE INDEX IF NOT EXISTS idx_groupon_members_group_id ON groupon_members(group_id);
