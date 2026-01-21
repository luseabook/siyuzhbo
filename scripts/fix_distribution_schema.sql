-- 修复分销系统数据库结构
-- 确保所有分销相关的表和字段都存在
-- 在租户 schema 下执行

-- 1. 系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT NOT NULL,
    description VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 2. 分销员等级表
CREATE TABLE IF NOT EXISTS agent_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    grade INT NOT NULL DEFAULT 0,
    icon VARCHAR(255),
    image VARCHAR(255),
    one_brokerage DECIMAL(5,2) DEFAULT 0,
    two_brokerage DECIMAL(5,2) DEFAULT 0,
    status INT DEFAULT 1,
    is_del INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 3. 分销员等级任务表
CREATE TABLE IF NOT EXISTS agent_level_tasks (
    id VARCHAR(36) PRIMARY KEY,
    level_id VARCHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL,
    number DECIMAL(12,2) NOT NULL DEFAULT 0,
    description VARCHAR(255),
    status INT DEFAULT 1,
    is_del INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 4. 佣金记录表
CREATE TABLE IF NOT EXISTS user_brokerages (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,
    link_id VARCHAR(36),
    order_uid VARCHAR(36),
    order_price DECIMAL(12,2) DEFAULT 0,
    type VARCHAR(50) NOT NULL,
    title VARCHAR(100),
    number DECIMAL(12,2) NOT NULL DEFAULT 0,
    balance DECIMAL(12,2) DEFAULT 0,
    mark TEXT,
    status INT DEFAULT 1,
    frozen_time INT DEFAULT 0,
    pm INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_brokerages_uid ON user_brokerages(uid);
CREATE INDEX IF NOT EXISTS idx_user_brokerages_link_id ON user_brokerages(link_id);

-- 5. 提现记录表
CREATE TABLE IF NOT EXISTS user_extracts (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,
    real_name VARCHAR(50),
    extract_type VARCHAR(20) NOT NULL,
    bank_code VARCHAR(50),
    bank_name VARCHAR(100),
    bank_address VARCHAR(255),
    alipay_code VARCHAR(100),
    extract_price DECIMAL(12,2) NOT NULL,
    balance DECIMAL(12,2) DEFAULT 0,
    mark TEXT,
    status INT DEFAULT 0,
    fail_msg VARCHAR(255),
    fail_time TIMESTAMP,
    wechat VARCHAR(100),
    qrcode_url VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_extracts_uid ON user_extracts(uid);
CREATE INDEX IF NOT EXISTS idx_user_extracts_status ON user_extracts(status);

-- 6. Members 表扩展字段
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter INT DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_level VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(12,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_type INT DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_percent DECIMAL(5,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_end_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_status INT DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON members(spread_uid);
CREATE INDEX IF NOT EXISTS idx_members_is_promoter ON members(is_promoter);

-- 7. Orders 表扩展字段
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_two_uid VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS one_brokerage DECIMAL(12,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS two_brokerage DECIMAL(12,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_brokerage DECIMAL(12,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_brokerage DECIMAL(12,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_brokerage DECIMAL(12,2) DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_orders_spread_uid ON orders(spread_uid);
CREATE INDEX IF NOT EXISTS idx_orders_spread_two_uid ON orders(spread_two_uid);

-- 8. 插入默认分销员等级
INSERT INTO agent_levels (id, name, grade, one_brokerage, two_brokerage, status) VALUES
    ('level_default', '普通分销员', 0, 0, 0, 1),
    ('level_silver', '银牌分销员', 1, 5, 5, 1),
    ('level_gold', '金牌分销员', 2, 10, 10, 1),
    ('level_diamond', '钻石分销员', 3, 15, 15, 1)
ON CONFLICT (id) DO NOTHING;

-- 完成
SELECT 'Distribution schema fixed successfully' as result;
