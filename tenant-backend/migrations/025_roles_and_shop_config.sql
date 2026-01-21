-- Create roles table for operator permission management
CREATE TABLE IF NOT EXISTS roles (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    permissions TEXT[], -- Array of permission codes
    is_system BOOLEAN DEFAULT FALSE, -- System roles cannot be deleted
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_roles_name ON roles(name);
CREATE INDEX IF NOT EXISTS idx_roles_status ON roles(status);

-- Insert default roles
INSERT INTO roles (id, name, description, permissions, is_system, status) VALUES
('role-admin', '超级管理员', '拥有所有权限', ARRAY['*'], TRUE, 'active'),
('role-operator', '运营人员', '运营相关权限', ARRAY['product:view', 'product:edit', 'order:view', 'order:edit', 'live:view', 'live:edit'], TRUE, 'active'),
('role-customer-service', '客服人员', '客服相关权限', ARRAY['order:view', 'refund:view', 'refund:edit', 'member:view'], TRUE, 'active'),
('role-finance', '财务人员', '财务相关权限', ARRAY['finance:view', 'finance:edit', 'withdraw:view', 'withdraw:edit'], TRUE, 'active')
ON CONFLICT (id) DO NOTHING;

-- Create shop_configs table for shop settings
CREATE TABLE IF NOT EXISTS shop_configs (
    id VARCHAR(36) PRIMARY KEY DEFAULT 'default',
    shop_name VARCHAR(200) DEFAULT '我的店铺',
    shop_logo VARCHAR(500),
    shop_description TEXT,
    contact_phone VARCHAR(20),
    contact_email VARCHAR(100),
    contact_address TEXT,
    business_hours VARCHAR(100),
    -- Payment settings
    payment_wechat_enabled BOOLEAN DEFAULT FALSE,
    payment_alipay_enabled BOOLEAN DEFAULT FALSE,
    -- Order settings
    order_auto_cancel_minutes INTEGER DEFAULT 30,
    order_auto_receive_days INTEGER DEFAULT 15,
    order_auto_complete_days INTEGER DEFAULT 7,
    -- Refund settings
    refund_auto_agree_days INTEGER DEFAULT 7,
    refund_return_address TEXT,
    refund_return_phone VARCHAR(20),
    refund_return_name VARCHAR(100),
    -- Shipping settings
    shipping_free_amount DECIMAL(10,2) DEFAULT 0,
    shipping_default_template_id VARCHAR(36),
    -- Other settings
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Insert default shop config
INSERT INTO shop_configs (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;

-- Create permissions table for fine-grained permission control
CREATE TABLE IF NOT EXISTS permissions (
    id VARCHAR(36) PRIMARY KEY,
    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    module VARCHAR(50), -- Module grouping: product, order, live, finance, etc.
    parent_code VARCHAR(100),
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_permissions_code ON permissions(code);
CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions(module);

-- Insert default permissions
INSERT INTO permissions (id, code, name, module, sort_order) VALUES
-- Product module
('perm-product-view', 'product:view', '查看商品', 'product', 1),
('perm-product-edit', 'product:edit', '编辑商品', 'product', 2),
('perm-product-delete', 'product:delete', '删除商品', 'product', 3),
-- Order module
('perm-order-view', 'order:view', '查看订单', 'order', 1),
('perm-order-edit', 'order:edit', '编辑订单', 'order', 2),
('perm-order-ship', 'order:ship', '发货', 'order', 3),
-- Refund module
('perm-refund-view', 'refund:view', '查看退款', 'refund', 1),
('perm-refund-edit', 'refund:edit', '处理退款', 'refund', 2),
-- Live module
('perm-live-view', 'live:view', '查看直播', 'live', 1),
('perm-live-edit', 'live:edit', '管理直播', 'live', 2),
-- Member module
('perm-member-view', 'member:view', '查看会员', 'member', 1),
('perm-member-edit', 'member:edit', '编辑会员', 'member', 2),
-- Finance module
('perm-finance-view', 'finance:view', '查看财务', 'finance', 1),
('perm-finance-edit', 'finance:edit', '管理财务', 'finance', 2),
-- Withdraw module
('perm-withdraw-view', 'withdraw:view', '查看提现', 'withdraw', 1),
('perm-withdraw-edit', 'withdraw:edit', '处理提现', 'withdraw', 2),
-- Settings module
('perm-settings-view', 'settings:view', '查看设置', 'settings', 1),
('perm-settings-edit', 'settings:edit', '修改设置', 'settings', 2),
-- Operator module
('perm-operator-view', 'operator:view', '查看操作员', 'operator', 1),
('perm-operator-edit', 'operator:edit', '管理操作员', 'operator', 2)
ON CONFLICT (id) DO NOTHING;

-- Add role_id column to operators table if not exists
ALTER TABLE operators ADD COLUMN IF NOT EXISTS role_id VARCHAR(36);
ALTER TABLE operators ADD COLUMN IF NOT EXISTS permissions TEXT[];
