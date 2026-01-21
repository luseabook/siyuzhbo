-- Key management tables

-- System keys table for storing encrypted keys
CREATE TABLE IF NOT EXISTS admin.system_keys (
    id VARCHAR(36) PRIMARY KEY,
    key_type VARCHAR(50) NOT NULL,
    key_name VARCHAR(100) NOT NULL,
    key_value TEXT NOT NULL,  -- Encrypted value
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create unique index on key_type and key_name
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_keys_type_name ON admin.system_keys(key_type, key_name);
CREATE INDEX IF NOT EXISTS idx_system_keys_type ON admin.system_keys(key_type);
CREATE INDEX IF NOT EXISTS idx_system_keys_active ON admin.system_keys(is_active);

-- Tenant push permissions table
CREATE TABLE IF NOT EXISTS admin.tenant_push_permissions (
    tenant_id VARCHAR(36) PRIMARY KEY,
    is_enabled BOOLEAN DEFAULT true,
    disabled_at TIMESTAMP,
    disabled_by VARCHAR(36),
    reason TEXT,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Add indexes to push_url_logs table
CREATE INDEX IF NOT EXISTS idx_push_url_logs_tenant ON admin.push_url_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_push_url_logs_room ON admin.push_url_logs(room_id);
CREATE INDEX IF NOT EXISTS idx_push_url_logs_status ON admin.push_url_logs(status);
CREATE INDEX IF NOT EXISTS idx_push_url_logs_created ON admin.push_url_logs(created_at);

-- Add traffic_consumed column to push_url_logs if not exists
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'admin' 
                   AND table_name = 'push_url_logs' 
                   AND column_name = 'traffic_consumed') THEN
        ALTER TABLE admin.push_url_logs ADD COLUMN traffic_consumed DECIMAL(12,4) DEFAULT 0;
    END IF;
END $$;

-- Add stream_name column to push_url_logs if not exists
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'admin' 
                   AND table_name = 'push_url_logs' 
                   AND column_name = 'stream_name') THEN
        ALTER TABLE admin.push_url_logs ADD COLUMN stream_name VARCHAR(100);
    END IF;
END $$;

-- Insert default Aliyun Live configuration keys (placeholder values)
INSERT INTO admin.system_keys (id, key_type, key_name, key_value, description, is_active)
VALUES 
    ('aliyun_live_push_domain', 'aliyun_live', 'push_domain', '', 'Aliyun Live Push Domain', true),
    ('aliyun_live_play_domain', 'aliyun_live', 'play_domain', '', 'Aliyun Live Play Domain', true),
    ('aliyun_live_app_name', 'aliyun_live', 'app_name', 'live', 'Aliyun Live App Name', true),
    ('aliyun_live_auth_key', 'aliyun_live', 'auth_key', '', 'Aliyun Live Authentication Key', true)
ON CONFLICT (key_type, key_name) DO NOTHING;
