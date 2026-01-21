-- System Configuration Management Tables
-- This migration creates comprehensive system configuration tables with support for:
-- - Multiple value types (STRING, INTEGER, FLOAT, BOOLEAN, JSON, ARRAY)
-- - Configuration categories
-- - Encryption for sensitive values
-- - Validation rules
-- - Change history tracking

-- Drop the old simple system_configs table if it exists and is empty
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables 
               WHERE table_schema = 'admin' AND table_name = 'system_configs') THEN
        -- Check if the old table has data
        IF NOT EXISTS (SELECT 1 FROM admin.system_configs LIMIT 1) THEN
            DROP TABLE admin.system_configs;
        ELSE
            -- Rename old table to preserve data
            ALTER TABLE admin.system_configs RENAME TO system_configs_legacy;
        END IF;
    END IF;
END $$;

-- Create new comprehensive system_configs table
CREATE TABLE IF NOT EXISTS admin.system_configs (
    id VARCHAR(36) PRIMARY KEY,
    category VARCHAR(50) NOT NULL,
    key VARCHAR(100) NOT NULL,
    value TEXT,
    value_type VARCHAR(20) NOT NULL,
    description VARCHAR(500),
    is_encrypted BOOLEAN DEFAULT FALSE,
    is_required BOOLEAN DEFAULT FALSE,
    is_readonly BOOLEAN DEFAULT FALSE,
    default_value TEXT,
    validation TEXT,  -- JSON format validation rules
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36),
    updated_by VARCHAR(36),
    CONSTRAINT chk_value_type CHECK (value_type IN ('STRING', 'INTEGER', 'FLOAT', 'BOOLEAN', 'JSON', 'ARRAY'))
);

-- Create unique constraint on category + key combination
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_configs_category_key 
    ON admin.system_configs(category, key);

-- Create index on category for efficient category-based queries
CREATE INDEX IF NOT EXISTS idx_system_configs_category 
    ON admin.system_configs(category);

-- Create index on updated_at for sorting by last update
CREATE INDEX IF NOT EXISTS idx_system_configs_updated_at 
    ON admin.system_configs(updated_at);

-- Create index on is_encrypted for filtering encrypted configs
CREATE INDEX IF NOT EXISTS idx_system_configs_encrypted 
    ON admin.system_configs(is_encrypted) WHERE is_encrypted = TRUE;



-- ============================================================================
-- System Configuration History Table
-- Tracks all changes to system configurations for audit and rollback purposes
-- ============================================================================

CREATE TABLE IF NOT EXISTS admin.system_config_histories (
    id VARCHAR(36) PRIMARY KEY,
    config_id VARCHAR(36) NOT NULL,
    old_value TEXT,
    new_value TEXT,
    change_reason VARCHAR(500),
    changed_by VARCHAR(36) NOT NULL,
    changed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    CONSTRAINT fk_config_histories_config 
        FOREIGN KEY (config_id) REFERENCES admin.system_configs(id) ON DELETE CASCADE
);

-- Create index on config_id for efficient history lookups by config
CREATE INDEX IF NOT EXISTS idx_config_histories_config_id 
    ON admin.system_config_histories(config_id);

-- Create index on changed_at for time-based queries and sorting
CREATE INDEX IF NOT EXISTS idx_config_histories_changed_at 
    ON admin.system_config_histories(changed_at);

-- Create index on changed_by for filtering by operator
CREATE INDEX IF NOT EXISTS idx_config_histories_changed_by 
    ON admin.system_config_histories(changed_by);

-- Create composite index for common query pattern (config_id + changed_at DESC)
CREATE INDEX IF NOT EXISTS idx_config_histories_config_time 
    ON admin.system_config_histories(config_id, changed_at DESC);

-- ============================================================================
-- Comments for documentation
-- ============================================================================

COMMENT ON TABLE admin.system_configs IS 'System configuration storage with support for multiple value types, encryption, and validation';
COMMENT ON COLUMN admin.system_configs.category IS 'Configuration category: PLATFORM, SECURITY, DATABASE, REDIS, JWT, OSS, SMS, RATE_LIMIT, MONITORING, FEATURE_FLAGS';
COMMENT ON COLUMN admin.system_configs.value_type IS 'Value type: STRING, INTEGER, FLOAT, BOOLEAN, JSON, ARRAY';
COMMENT ON COLUMN admin.system_configs.is_encrypted IS 'Whether the value is encrypted for sensitive data';
COMMENT ON COLUMN admin.system_configs.is_required IS 'Whether this configuration is required and cannot be deleted';
COMMENT ON COLUMN admin.system_configs.is_readonly IS 'Whether this configuration is read-only and cannot be modified';
COMMENT ON COLUMN admin.system_configs.validation IS 'JSON validation rules: minValue, maxValue, minLength, maxLength, pattern, enum, format';

COMMENT ON TABLE admin.system_config_histories IS 'Audit trail for all system configuration changes';
COMMENT ON COLUMN admin.system_config_histories.old_value IS 'Previous value before the change';
COMMENT ON COLUMN admin.system_config_histories.new_value IS 'New value after the change';
COMMENT ON COLUMN admin.system_config_histories.change_reason IS 'Reason for the configuration change';
