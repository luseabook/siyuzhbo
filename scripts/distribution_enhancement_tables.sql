-- Distribution Enhancement Tables
-- 分销系统增强功能数据库表

-- 1. 操作员表 (operators)
CREATE TABLE IF NOT EXISTS operators (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    username VARCHAR(64) NOT NULL,
    password_hash VARCHAR(256) NOT NULL,
    name VARCHAR(64),
    phone VARCHAR(20),
    email VARCHAR(128),
    role_id UUID,
    status INT DEFAULT 1,  -- 1:启用 0:禁用
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username)
);

-- 2. 角色表 (roles)
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    description TEXT,
    permissions JSONB DEFAULT '[]',
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);

-- 3. 分佣政策表 (commission_policies)
CREATE TABLE IF NOT EXISTS commission_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    description TEXT,
    level1_rate DECIMAL(5,2) DEFAULT 0,      -- 一级佣金比例(%)
    level2_rate DECIMAL(5,2) DEFAULT 0,      -- 二级佣金比例(%)
    team_rate DECIMAL(5,2) DEFAULT 0,        -- 团队佣金比例(%)
    director_rate DECIMAL(5,2) DEFAULT 0,    -- 总监佣金比例(%)
    is_default BOOLEAN DEFAULT FALSE,
    status INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);

-- 4. 推广员政策关联表 (promoter_policies)
CREATE TABLE IF NOT EXISTS promoter_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    promoter_id UUID NOT NULL,
    policy_id UUID NOT NULL,
    effective_from TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    effective_to TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, promoter_id, policy_id)
);

-- 5. 换绑日志表 (spread_rebind_logs)
CREATE TABLE IF NOT EXISTS spread_rebind_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    operation_type VARCHAR(32) NOT NULL,  -- rebind_customer, clear_customer, rebind_promoter, clear_promoter
    operator_id UUID NOT NULL,
    operator_name VARCHAR(64),
    target_ids TEXT[],                     -- 受影响的用户ID列表
    old_value VARCHAR(64),                 -- 原推广员ID
    new_value VARCHAR(64),                 -- 新推广员ID
    affected_count INT DEFAULT 0,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_rebind_logs_tenant_time ON spread_rebind_logs(tenant_id, created_at DESC);

-- 6. Members表扩展字段 (如果不存在则添加)
DO $$
BEGIN
    -- 添加 parent_promoter_id 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'members' AND column_name = 'parent_promoter_id') THEN
        ALTER TABLE members ADD COLUMN parent_promoter_id UUID;
    END IF;
    
    -- 添加 policy_id 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'members' AND column_name = 'policy_id') THEN
        ALTER TABLE members ADD COLUMN policy_id UUID;
    END IF;
    
    -- 添加 promoter_level 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'members' AND column_name = 'promoter_level') THEN
        ALTER TABLE members ADD COLUMN promoter_level INT DEFAULT 0;
    END IF;
    
    -- 添加 team_count 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'members' AND column_name = 'team_count') THEN
        ALTER TABLE members ADD COLUMN team_count INT DEFAULT 0;
    END IF;
END $$;

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_operators_tenant ON operators(tenant_id);
CREATE INDEX IF NOT EXISTS idx_roles_tenant ON roles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_commission_policies_tenant ON commission_policies(tenant_id);
CREATE INDEX IF NOT EXISTS idx_promoter_policies_tenant ON promoter_policies(tenant_id);
CREATE INDEX IF NOT EXISTS idx_promoter_policies_promoter ON promoter_policies(promoter_id);
CREATE INDEX IF NOT EXISTS idx_members_parent_promoter ON members(parent_promoter_id);
CREATE INDEX IF NOT EXISTS idx_members_policy ON members(policy_id);
