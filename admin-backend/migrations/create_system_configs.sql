-- 创建 admin.system_configs 表
-- 用于存储系统配置（OSS、直播、安全等）

-- 确保 admin schema 存在
CREATE SCHEMA IF NOT EXISTS admin;

-- 创建 system_configs 表
CREATE TABLE IF NOT EXISTS admin.system_configs (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::varchar,
    category VARCHAR(50) NOT NULL,
    key VARCHAR(100) NOT NULL,
    value TEXT,
    value_type VARCHAR(20) NOT NULL DEFAULT 'STRING',
    description VARCHAR(500),
    is_encrypted BOOLEAN DEFAULT FALSE,
    is_required BOOLEAN DEFAULT FALSE,
    is_readonly BOOLEAN DEFAULT FALSE,
    default_value TEXT,
    validation TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by VARCHAR(36),
    updated_by VARCHAR(36),
    UNIQUE(category, key)
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_system_configs_category ON admin.system_configs(category);

-- 创建 system_config_histories 表（配置变更历史）
CREATE TABLE IF NOT EXISTS admin.system_config_histories (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::varchar,
    config_id VARCHAR(36) NOT NULL,
    old_value TEXT,
    new_value TEXT,
    change_reason VARCHAR(500),
    changed_by VARCHAR(36) NOT NULL,
    changed_at TIMESTAMP DEFAULT NOW(),
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    FOREIGN KEY (config_id) REFERENCES admin.system_configs(id) ON DELETE CASCADE
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_system_config_histories_config_id ON admin.system_config_histories(config_id);
CREATE INDEX IF NOT EXISTS idx_system_config_histories_changed_at ON admin.system_config_histories(changed_at);

-- 添加注释
COMMENT ON TABLE admin.system_configs IS '系统配置表';
COMMENT ON COLUMN admin.system_configs.category IS '配置分类：PLATFORM/SECURITY/OSS/LIVE等';
COMMENT ON COLUMN admin.system_configs.key IS '配置键';
COMMENT ON COLUMN admin.system_configs.value IS '配置值';
COMMENT ON COLUMN admin.system_configs.value_type IS '值类型：STRING/INTEGER/FLOAT/BOOLEAN/JSON/ARRAY';
COMMENT ON COLUMN admin.system_configs.is_encrypted IS '是否加密存储';
COMMENT ON COLUMN admin.system_configs.is_required IS '是否必需配置';
COMMENT ON COLUMN admin.system_configs.is_readonly IS '是否只读配置';

COMMENT ON TABLE admin.system_config_histories IS '系统配置变更历史表';
