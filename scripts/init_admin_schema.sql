-- Admin schema tables

-- Roles table
CREATE TABLE IF NOT EXISTS admin.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Permissions table
CREATE TABLE IF NOT EXISTS admin.permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    code VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    module VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- User roles junction table
CREATE TABLE IF NOT EXISTS admin.user_roles (
    user_id UUID REFERENCES admin.users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES admin.roles(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

-- Role permissions junction table
CREATE TABLE IF NOT EXISTS admin.role_permissions (
    role_id UUID REFERENCES admin.roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES admin.permissions(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id)
);

-- Insert default super admin role
INSERT INTO admin.roles (name, description) 
VALUES ('super_admin', '超级管理员，拥有所有权限')
ON CONFLICT (name) DO NOTHING;

-- Insert default permissions
INSERT INTO admin.permissions (name, code, module, description) VALUES
('查看租户', 'tenant:view', 'tenant', '查看租户列表和详情'),
('创建租户', 'tenant:create', 'tenant', '创建新租户'),
('编辑租户', 'tenant:edit', 'tenant', '编辑租户信息'),
('删除租户', 'tenant:delete', 'tenant', '删除租户'),
('查看用户', 'user:view', 'user', '查看用户列表'),
('创建用户', 'user:create', 'user', '创建管理员用户'),
('编辑用户', 'user:edit', 'user', '编辑用户信息'),
('删除用户', 'user:delete', 'user', '删除用户'),
('查看角色', 'role:view', 'role', '查看角色列表'),
('管理角色', 'role:manage', 'role', '创建、编辑、删除角色'),
('查看流量', 'traffic:view', 'traffic', '查看流量统计'),
('管理流量', 'traffic:manage', 'traffic', '分配流量配额'),
('系统配置', 'system:config', 'system', '系统配置管理')
ON CONFLICT (code) DO NOTHING;

-- Assign all permissions to super_admin role
INSERT INTO admin.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM admin.roles r, admin.permissions p
WHERE r.name = 'super_admin'
ON CONFLICT DO NOTHING;

-- Assign super_admin role to admin user
INSERT INTO admin.user_roles (user_id, role_id)
SELECT u.id, r.id FROM admin.users u, admin.roles r
WHERE u.username = 'admin' AND r.name = 'super_admin'
ON CONFLICT DO NOTHING;
