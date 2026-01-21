-- Migration: Add JWT configuration to tenant shop_configs table
-- This allows each tenant to have their own JWT secrets (SaaS multi-tenant architecture)

-- Add JWT configuration columns to shop_configs table
-- Note: This migration should be run for each tenant schema

-- Function to add JWT columns to a tenant schema
CREATE OR REPLACE FUNCTION add_jwt_columns_to_tenant(schema_name TEXT) RETURNS VOID AS $$
BEGIN
    -- Add operator JWT secret column
    EXECUTE format('ALTER TABLE %I.shop_configs ADD COLUMN IF NOT EXISTS jwt_operator_secret VARCHAR(256)', schema_name);
    
    -- Add user JWT secret column
    EXECUTE format('ALTER TABLE %I.shop_configs ADD COLUMN IF NOT EXISTS jwt_user_secret VARCHAR(256)', schema_name);
    
    -- Add JWT expire time columns
    EXECUTE format('ALTER TABLE %I.shop_configs ADD COLUMN IF NOT EXISTS jwt_operator_expire_hours INTEGER DEFAULT 168', schema_name);
    EXECUTE format('ALTER TABLE %I.shop_configs ADD COLUMN IF NOT EXISTS jwt_user_expire_hours INTEGER DEFAULT 168', schema_name);
    
    -- Add comments
    EXECUTE format('COMMENT ON COLUMN %I.shop_configs.jwt_operator_secret IS ''租户运营端JWT密钥(留空则使用全局配置)''', schema_name);
    EXECUTE format('COMMENT ON COLUMN %I.shop_configs.jwt_user_secret IS ''租户用户端JWT密钥(留空则使用全局配置)''', schema_name);
    EXECUTE format('COMMENT ON COLUMN %I.shop_configs.jwt_operator_expire_hours IS ''运营端JWT过期时间(小时)''', schema_name);
    EXECUTE format('COMMENT ON COLUMN %I.shop_configs.jwt_user_expire_hours IS ''用户端JWT过期时间(小时)''', schema_name);
END;
$$ LANGUAGE plpgsql;

-- Apply to all existing tenant schemas
DO $$
DECLARE
    tenant_record RECORD;
    schema_name TEXT;
BEGIN
    -- Get all tenant schemas (format: tenant_xxx)
    FOR tenant_record IN 
        SELECT nspname FROM pg_namespace 
        WHERE nspname LIKE 'tenant_%'
    LOOP
        schema_name := tenant_record.nspname;
        RAISE NOTICE 'Adding JWT columns to schema: %', schema_name;
        PERFORM add_jwt_columns_to_tenant(schema_name);
    END LOOP;
END $$;

-- Also update the table creation template in database/tables.go
-- (This is just a comment reminder - actual code change needed in Go file)
