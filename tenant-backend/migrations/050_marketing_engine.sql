-- ============================================================
-- Migration 050: 营销中心增长引擎
-- 营销活动统一表、签到配置、积分商品、任务中心
-- ============================================================

-- 营销活动统一表（插件注册中心数据源）
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.marketing_activities (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    type VARCHAR(30) NOT NULL,           -- sign_in/points_mall/task/lottery/bargain/presale
    name VARCHAR(200) NOT NULL,
    description TEXT,
    status VARCHAR(20) DEFAULT 'draft',  -- draft/active/paused/ended
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    config JSONB NOT NULL DEFAULT '{}',
    sort INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_marketing_activities_type ON TENANT_SCHEMA_PLACEHOLDER.marketing_activities(type, status);

-- 签到配置
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.sign_in_config (
    id VARCHAR(36) DEFAULT 'default' NOT NULL PRIMARY KEY,
    is_enabled BOOLEAN DEFAULT false,
    reward_type VARCHAR(20) DEFAULT 'points',  -- points/coupon
    daily_reward INT DEFAULT 1,
    continuous_bonus JSONB DEFAULT '[]',  -- [{day:7, reward:10}, {day:14, reward:30}]
    auto_reset_days INT DEFAULT 0,        -- 0=不重置
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 签到记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.sign_in_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    sign_date DATE NOT NULL,
    continuous_days INT DEFAULT 1,
    reward_amount INT DEFAULT 0,
    reward_type VARCHAR(20) DEFAULT 'points',
    created_at TIMESTAMP DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_sign_in_user_date ON TENANT_SCHEMA_PLACEHOLDER.sign_in_records(user_id, sign_date);
CREATE INDEX IF NOT EXISTS idx_sign_in_date ON TENANT_SCHEMA_PLACEHOLDER.sign_in_records(sign_date DESC);

-- 积分商城商品
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.points_goods (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    image VARCHAR(500),
    points_price INT NOT NULL,
    cash_price DECIMAL(10,2) DEFAULT 0,   -- 积分+现金模式时的现金部分
    exchange_type VARCHAR(20) DEFAULT 'points_only',  -- points_only/points_cash
    stock INT DEFAULT 0,
    sold_count INT DEFAULT 0,
    limit_per_user INT DEFAULT 0,          -- 0=不限
    status VARCHAR(20) DEFAULT 'draft',    -- draft/on_sale/off_sale
    product_id VARCHAR(36),                -- 关联实物商品（可选）
    sort INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_points_goods_status ON TENANT_SCHEMA_PLACEHOLDER.points_goods(status, sort);

-- 积分商品兑换记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.points_exchange_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    goods_id VARCHAR(36) NOT NULL,
    goods_name VARCHAR(200),
    points_cost INT NOT NULL,
    cash_cost DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',  -- pending/completed/cancelled
    order_id VARCHAR(36),                  -- 关联订单
    created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_points_exchange_user ON TENANT_SCHEMA_PLACEHOLDER.points_exchange_records(user_id, created_at DESC);

-- 任务中心配置
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.task_configs (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(30) NOT NULL,             -- daily_sign/share/browse/purchase/invite/review
    description TEXT,
    reward_type VARCHAR(20) DEFAULT 'points',
    reward_amount INT DEFAULT 0,
    daily_limit INT DEFAULT 1,
    is_enabled BOOLEAN DEFAULT true,
    sort INT DEFAULT 0,
    config JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 任务完成记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.task_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    task_id VARCHAR(36) NOT NULL,
    task_type VARCHAR(30) NOT NULL,
    reward_amount INT DEFAULT 0,
    completed_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_task_records_user ON TENANT_SCHEMA_PLACEHOLDER.task_records(user_id, task_type, completed_at DESC);
