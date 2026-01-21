-- 为所有租户添加 user_addresses 表（收货地址）

DO $$
DECLARE
    schema_name TEXT;
BEGIN
    -- 遍历所有租户 schema
    FOR schema_name IN 
        SELECT nspname FROM pg_namespace 
        WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 创建 user_addresses 表（如果不存在）
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.user_addresses (
                id VARCHAR(36) PRIMARY KEY,
                user_id VARCHAR(36) NOT NULL,
                name VARCHAR(50) NOT NULL,
                phone VARCHAR(20) NOT NULL,
                province VARCHAR(50),
                city VARCHAR(50),
                district VARCHAR(50),
                detail VARCHAR(500),
                is_default BOOLEAN DEFAULT FALSE,
                created_at TIMESTAMP DEFAULT NOW(),
                updated_at TIMESTAMP DEFAULT NOW()
            )
        ', schema_name);
        
        -- 创建索引
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_user_addresses_user_id ON %I.user_addresses(user_id)', schema_name);
        
        RAISE NOTICE 'Created user_addresses table in schema %', schema_name;
    END LOOP;
END $$;
