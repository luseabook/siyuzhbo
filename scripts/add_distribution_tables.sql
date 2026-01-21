-- 分销系统数据库表
-- 执行方式: 在租户 schema 下执行

-- 系统配置表（用于存储分销配置）
CREATE TABLE IF NOT EXISTS system_configs (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 推广员等级表
CREATE TABLE IF NOT EXISTS promoter_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    level INT NOT NULL DEFAULT 1,
    commission_rate DECIMAL(5,2) NOT NULL DEFAULT 0,
    team_commission_rate DECIMAL(5,2) NOT NULL DEFAULT 0,
    upgrade_condition TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认等级
INSERT INTO promoter_levels (id, name, level, commission_rate, team_commission_rate) VALUES
    ('level_employee', '员工', 1, 10.00, 0.00),
    ('level_director', '总监', 2, 10.00, 5.00)
ON CONFLICT (id) DO NOTHING;

-- 推广员表
CREATE TABLE IF NOT EXISTS promoters (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL UNIQUE,
    name VARCHAR(50),
    phone VARCHAR(20),
    level VARCHAR(36) DEFAULT 'level_employee',
    parent_id VARCHAR(36) REFERENCES promoters(id),
    total_sales DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_commission DECIMAL(12,2) NOT NULL DEFAULT 0,
    withdrawn_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    pending_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    pending_commission DECIMAL(12,2) NOT NULL DEFAULT 0,
    withdrawn_commission DECIMAL(12,2) NOT NULL DEFAULT 0,
    customer_count INT NOT NULL DEFAULT 0,
    sub_promoter_count INT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_promoters_member_id ON promoters(member_id);
CREATE INDEX IF NOT EXISTS idx_promoters_parent_id ON promoters(parent_id);
CREATE INDEX IF NOT EXISTS idx_promoters_level ON promoters(level);
CREATE INDEX IF NOT EXISTS idx_promoters_status ON promoters(status);

-- 分佣记录表
CREATE TABLE IF NOT EXISTS commissions (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    promoter_id VARCHAR(36) NOT NULL,
    level INT NOT NULL DEFAULT 1,  -- 1: 个人销售佣金, 2: 团队佣金（上级获得）
    order_amount DECIMAL(10,2) NOT NULL,
    commission_rate DECIMAL(5,4) NOT NULL,
    commission_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, settled, withdrawn, rollback
    settled_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON commissions(promoter_id);
CREATE INDEX IF NOT EXISTS idx_commissions_order_id ON commissions(order_id);
CREATE INDEX IF NOT EXISTS idx_commissions_status ON commissions(promoter_id, status);

-- 提现记录表
CREATE TABLE IF NOT EXISTS withdraws (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, approved, rejected, paid
    remark TEXT,
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_withdraws_promoter_id ON withdraws(promoter_id);
CREATE INDEX IF NOT EXISTS idx_withdraws_status ON withdraws(status);

-- 确保 orders 表有 promoter_id 字段
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'orders' AND column_name = 'promoter_id'
    ) THEN
        ALTER TABLE orders ADD COLUMN promoter_id VARCHAR(36);
        CREATE INDEX idx_orders_promoter_id ON orders(promoter_id);
    END IF;
END $$;

-- 确保 members 表有 promoter_id 字段（用于绑定推广员）
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'members' AND column_name = 'promoter_id'
    ) THEN
        ALTER TABLE members ADD COLUMN promoter_id VARCHAR(36);
        CREATE INDEX idx_members_promoter_id ON members(promoter_id);
    END IF;
END $$;
