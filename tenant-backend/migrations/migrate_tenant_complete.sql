-- 完整租户Schema迁移脚本
-- 为租户 tenant_69947e17bf10cf53de12a6082a1fe610 创建所有必需的表

SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610, public;

-- ============================================
-- 1. 主播表
-- ============================================
CREATE TABLE IF NOT EXISTS anchors (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    avatar VARCHAR(500),
    phone VARCHAR(20),
    description TEXT,
    status VARCHAR(20) DEFAULT 'active',
    live_count INT DEFAULT 0,
    total_sales DECIMAL(12,2) DEFAULT 0,
    total_viewers INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 2. 直播间主播关联表
-- ============================================
CREATE TABLE IF NOT EXISTS room_anchors (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    anchor_id VARCHAR(36) NOT NULL,
    is_online BOOLEAN DEFAULT FALSE,
    joined_at TIMESTAMP DEFAULT NOW(),
    left_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 3. live_rooms 补充字段
-- ============================================
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS anchor_id VARCHAR(36);
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS type VARCHAR(20) DEFAULT 'video';

-- ============================================
-- 4. 用户佣金表 (user_brokerages)
-- ============================================
CREATE TABLE IF NOT EXISTS user_brokerages (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,
    link_id VARCHAR(36),
    order_uid VARCHAR(36),
    order_price DECIMAL(10,2) DEFAULT 0,
    type VARCHAR(20) DEFAULT 'order',
    title VARCHAR(200),
    number DECIMAL(10,2) NOT NULL DEFAULT 0,
    balance DECIMAL(10,2) DEFAULT 0,
    mark TEXT,
    status INT DEFAULT 1,
    frozen_time INT DEFAULT 0,
    pm INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 5. 用户提现表 (user_extracts)
-- ============================================
CREATE TABLE IF NOT EXISTS user_extracts (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,
    real_name VARCHAR(100),
    extract_type VARCHAR(20) DEFAULT 'weixin',
    bank_code VARCHAR(50),
    bank_name VARCHAR(100),
    bank_address TEXT,
    alipay_code VARCHAR(100),
    wechat VARCHAR(100),
    qrcode_url VARCHAR(500),
    extract_price DECIMAL(10,2) NOT NULL DEFAULT 0,
    balance DECIMAL(10,2) DEFAULT 0,
    mark TEXT,
    status INT DEFAULT 0,
    fail_msg TEXT,
    fail_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 6. members 表补充字段
-- ============================================
ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter INT DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_count INT DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(10,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS total_brokerage DECIMAL(10,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS frozen_brokerage DECIMAL(10,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS withdraw_brokerage DECIMAL(10,2) DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS policy_id VARCHAR(36);

-- 修复 agent_level 字段类型
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
        AND table_name = 'members' 
        AND column_name = 'agent_level'
        AND data_type = 'integer'
    ) THEN
        ALTER TABLE members DROP COLUMN agent_level;
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
    ELSIF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
        AND table_name = 'members' 
        AND column_name = 'agent_level'
    ) THEN
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
    END IF;
END $$;

-- ============================================
-- 7. orders 表补充字段
-- ============================================
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_two_uid VARCHAR(36);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS pay_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS commission_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS is_commission BOOLEAN DEFAULT FALSE;

-- ============================================
-- 8. order_items 表补充字段
-- ============================================
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS total_amount DECIMAL(10,2) DEFAULT 0;

-- ============================================
-- 9. products 表补充字段
-- ============================================
ALTER TABLE products ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2) DEFAULT 0;
ALTER TABLE products ADD COLUMN IF NOT EXISTS is_commission BOOLEAN DEFAULT FALSE;

-- ============================================
-- 10. operators 表补充字段
-- ============================================
ALTER TABLE operators ADD COLUMN IF NOT EXISTS role_id VARCHAR(36);
ALTER TABLE operators ADD COLUMN IF NOT EXISTS permissions TEXT[];

-- ============================================
-- 11. commissions 表补充字段
-- ============================================
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_no VARCHAR(50);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS promoter_name VARCHAR(100);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2) DEFAULT 0;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS user_id VARCHAR(36);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS user_name VARCHAR(100);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS user_avatar VARCHAR(500);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS from_user_id VARCHAR(36);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS from_user_name VARCHAR(100);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS title VARCHAR(200);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS pm INT DEFAULT 1;

-- ============================================
-- 12. 角色表
-- ============================================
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

INSERT INTO roles (id, name, description, permissions, is_system, status) VALUES
('role-admin', '超级管理员', '拥有所有权限', ARRAY['*'], TRUE, 'active'),
('role-operator', '运营人员', '运营相关权限', ARRAY['product:view', 'product:edit', 'order:view', 'order:edit', 'live:view', 'live:edit'], TRUE, 'active'),
('role-customer-service', '客服人员', '客服相关权限', ARRAY['order:view', 'refund:view', 'refund:edit', 'member:view'], TRUE, 'active'),
('role-finance', '财务人员', '财务相关权限', ARRAY['finance:view', 'finance:edit', 'withdraw:view', 'withdraw:edit'], TRUE, 'active')
ON CONFLICT (id) DO NOTHING;

-- ============================================
-- 13. 资金流水表
-- ============================================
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

-- ============================================
-- 14. 优惠券表补充字段
-- ============================================
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS use_start_time TIMESTAMP;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS use_end_time TIMESTAMP;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS coupon_type VARCHAR(20) DEFAULT 'general';
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS sort INT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS total INT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS remain INT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS receive_count INT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS receive_type VARCHAR(20) DEFAULT 'manual';
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS min_price DECIMAL(10,2) DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS use_count INT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS scope VARCHAR(20) DEFAULT 'all';
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS scope_ids TEXT[];
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS description TEXT;

-- ============================================
-- 15. 红包表补充字段
-- ============================================
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS total_num INT DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS receive_num INT DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS receive_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS remain_num INT DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS room_id VARCHAR(36);
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMP;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS sent_at TIMESTAMP;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS cashout_type VARCHAR(20) DEFAULT 'balance';
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS remain_amount DECIMAL(10,2) DEFAULT 0;

-- ============================================
-- 16. 分销等级表
-- ============================================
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

INSERT INTO agent_levels (id, name, level, commission_rate, status) VALUES
('level-1', '普通推广员', 1, 10.00, 'active'),
('level-2', '高级推广员', 2, 15.00, 'active'),
('level-3', '金牌推广员', 3, 20.00, 'active')
ON CONFLICT (id) DO NOTHING;

-- ============================================
-- 17. 分佣政策表
-- ============================================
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

-- ============================================
-- 18. 换绑日志表
-- ============================================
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

-- ============================================
-- 19. 店铺配置表
-- ============================================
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

-- ============================================
-- 20. 用户优惠券表
-- ============================================
CREATE TABLE IF NOT EXISTS user_coupons (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL,
    status VARCHAR(20) DEFAULT 'unused',
    used_at TIMESTAMP,
    order_id VARCHAR(36),
    expire_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 21. 用户红包表
-- ============================================
CREATE TABLE IF NOT EXISTS user_red_packets (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    red_packet_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'received',
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================
-- 22. 分销设置表
-- ============================================
CREATE TABLE IF NOT EXISTS distribution_settings (
    id VARCHAR(36) PRIMARY KEY DEFAULT 'default',
    is_enabled BOOLEAN DEFAULT TRUE,
    auto_become_promoter BOOLEAN DEFAULT FALSE,
    become_promoter_condition VARCHAR(50) DEFAULT 'apply',
    become_promoter_amount DECIMAL(10,2) DEFAULT 0,
    commission_type VARCHAR(20) DEFAULT 'percent',
    level1_rate DECIMAL(5,2) DEFAULT 10,
    level2_rate DECIMAL(5,2) DEFAULT 5,
    settlement_days INT DEFAULT 7,
    extract_min_price DECIMAL(10,2) DEFAULT 10,
    extract_max_price DECIMAL(10,2) DEFAULT 5000,
    extract_fee_rate DECIMAL(5,2) DEFAULT 0,
    extract_methods JSONB DEFAULT '["wechat"]',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

INSERT INTO distribution_settings (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;

RESET search_path;
SELECT '完整迁移完成!' as result;
