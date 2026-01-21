-- 完整租户迁移脚本
-- 为指定租户 schema 创建所有必需的表

-- 设置目标 schema
SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610, public;

-- 1. 角色表
CREATE TABLE IF NOT EXISTS roles (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    permissions TEXT[],
    is_system BOOLEAN DEFAULT FALSE,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认角色
INSERT INTO roles (id, name, description, permissions, is_system, status) VALUES
('role-admin', '超级管理员', '拥有所有权限', ARRAY['*'], TRUE, 'active'),
('role-operator', '运营人员', '运营相关权限', ARRAY['product:view', 'product:edit', 'order:view', 'order:edit', 'live:view', 'live:edit'], TRUE, 'active'),
('role-customer-service', '客服人员', '客服相关权限', ARRAY['order:view', 'refund:view', 'refund:edit', 'member:view'], TRUE, 'active'),
('role-finance', '财务人员', '财务相关权限', ARRAY['finance:view', 'finance:edit', 'withdraw:view', 'withdraw:edit'], TRUE, 'active')
ON CONFLICT (id) DO NOTHING;

-- 2. 资金流水表
CREATE TABLE IF NOT EXISTS capital_flows (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(20) NOT NULL,
    trading_type VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    before_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    after_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    order_id VARCHAR(36),
    order_no VARCHAR(50),
    user_id VARCHAR(36),
    user_name VARCHAR(100),
    related_id VARCHAR(36),
    mark TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 3. 财务提现表
CREATE TABLE IF NOT EXISTS finance_withdraws (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    remark TEXT,
    reject_reason TEXT,
    payment_proof TEXT,
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 4. 优惠券表
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    value DECIMAL(10,2) NOT NULL,
    min_amount DECIMAL(10,2) DEFAULT 0,
    total_count INT DEFAULT 0,
    used_count INT DEFAULT 0,
    per_limit INT DEFAULT 1,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 5. 红包表
CREATE TABLE IF NOT EXISTS red_packets (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    total_amount DECIMAL(10,2) NOT NULL,
    total_count INT NOT NULL,
    claimed_count INT DEFAULT 0,
    claimed_amount DECIMAL(10,2) DEFAULT 0,
    min_amount DECIMAL(10,2) DEFAULT 0.01,
    max_amount DECIMAL(10,2),
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 6. 分销等级表
CREATE TABLE IF NOT EXISTS agent_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    level INT NOT NULL DEFAULT 1,
    commission_rate DECIMAL(5,2) DEFAULT 0,
    upgrade_condition JSONB,
    icon VARCHAR(500),
    description TEXT,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认等级
INSERT INTO agent_levels (id, name, level, commission_rate, status) VALUES
('level-1', '普通推广员', 1, 10.00, 'active'),
('level-2', '高级推广员', 2, 15.00, 'active'),
('level-3', '金牌推广员', 3, 20.00, 'active')
ON CONFLICT (id) DO NOTHING;

-- 7. 分佣政策表
CREATE TABLE IF NOT EXISTS commission_policies (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    description TEXT,
    level1_rate DECIMAL(5,2) DEFAULT 0,
    level2_rate DECIMAL(5,2) DEFAULT 0,
    team_rate DECIMAL(5,2) DEFAULT 0,
    director_rate DECIMAL(5,2) DEFAULT 0,
    is_default BOOLEAN DEFAULT FALSE,
    status INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 8. 换绑日志表
CREATE TABLE IF NOT EXISTS spread_rebind_logs (
    id VARCHAR(36) PRIMARY KEY,
    operation_type VARCHAR(32) NOT NULL,
    operator_id VARCHAR(36) NOT NULL,
    operator_name VARCHAR(64),
    target_ids TEXT[],
    old_value VARCHAR(64),
    new_value VARCHAR(64),
    affected_count INT DEFAULT 0,
    remark TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 9. 观看奖励表
CREATE TABLE IF NOT EXISTS watch_rewards (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36),
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'points',
    value DECIMAL(10,2) NOT NULL,
    watch_duration INT NOT NULL DEFAULT 60,
    total_count INT DEFAULT 0,
    claimed_count INT DEFAULT 0,
    coupon_id VARCHAR(36),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 10. 店铺配置表
CREATE TABLE IF NOT EXISTS shop_configs (
    id VARCHAR(36) PRIMARY KEY DEFAULT 'default',
    shop_name VARCHAR(200) DEFAULT '我的店铺',
    shop_logo VARCHAR(500),
    shop_description TEXT,
    contact_phone VARCHAR(20),
    contact_email VARCHAR(100),
    contact_address TEXT,
    business_hours VARCHAR(100),
    payment_wechat_enabled BOOLEAN DEFAULT FALSE,
    payment_alipay_enabled BOOLEAN DEFAULT FALSE,
    order_auto_cancel_minutes INTEGER DEFAULT 30,
    order_auto_receive_days INTEGER DEFAULT 15,
    order_auto_complete_days INTEGER DEFAULT 7,
    refund_auto_agree_days INTEGER DEFAULT 7,
    refund_return_address TEXT,
    refund_return_phone VARCHAR(20),
    refund_return_name VARCHAR(100),
    shipping_free_amount DECIMAL(10,2) DEFAULT 0,
    shipping_default_template_id VARCHAR(36),
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

INSERT INTO shop_configs (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;

-- 11. 添加缺失的列到现有表

-- orders 表添加缺失列
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS pay_amount DECIMAL(10,2) DEFAULT 0;

-- order_items 表添加缺失列
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS total_amount DECIMAL(10,2) DEFAULT 0;

-- members 表添加缺失列
ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter BOOLEAN DEFAULT FALSE;
ALTER TABLE members ADD COLUMN IF NOT EXISTS policy_id VARCHAR(36);

-- commissions 表添加缺失列
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_no VARCHAR(50);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS promoter_name VARCHAR(100);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2) DEFAULT 0;

-- operators 表添加缺失列
ALTER TABLE operators ADD COLUMN IF NOT EXISTS role_id VARCHAR(36);
ALTER TABLE operators ADD COLUMN IF NOT EXISTS permissions TEXT[];

-- 12. 分销提现表 (extracts)
CREATE TABLE IF NOT EXISTS extracts (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    remark TEXT,
    reject_reason TEXT,
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 13. 分销佣金记录表 (brokerages)
CREATE TABLE IF NOT EXISTS brokerages (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36),
    order_no VARCHAR(50),
    amount DECIMAL(10,2) NOT NULL,
    type VARCHAR(20) DEFAULT 'order',
    status VARCHAR(20) DEFAULT 'pending',
    level INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 重置 search_path
RESET search_path;

SELECT '租户迁移完成!' as result;
