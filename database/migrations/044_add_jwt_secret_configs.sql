-- Migration: Add JWT secret configurations to admin.system_configs
-- This allows JWT secrets to be managed from the admin panel instead of config files

-- Insert JWT secret configurations (encrypted storage)
INSERT INTO admin.system_configs (id, category, key, value, value_type, description, is_encrypted, is_required, is_readonly, default_value, validation, created_at, updated_at, created_by, updated_by)
VALUES 
    (gen_random_uuid()::text, 'JWT', 'admin_jwt_secret', '', 'STRING', '管理端JWT密钥(留空则使用配置文件)', true, false, false, '', '{"minLength":16,"maxLength":128}', NOW(), NOW(), 'system', 'system'),
    (gen_random_uuid()::text, 'JWT', 'tenant_operator_jwt_secret', '', 'STRING', '租户运营端JWT密钥(留空则使用配置文件)', true, false, false, '', '{"minLength":16,"maxLength":128}', NOW(), NOW(), 'system', 'system'),
    (gen_random_uuid()::text, 'JWT', 'tenant_user_jwt_secret', '', 'STRING', '租户用户端JWT密钥(留空则使用配置文件)', true, false, false, '', '{"minLength":16,"maxLength":128}', NOW(), NOW(), 'system', 'system')
ON CONFLICT (category, key) DO NOTHING;

-- Add comment
COMMENT ON TABLE admin.system_configs IS 'System configurations including JWT secrets (encrypted)';
