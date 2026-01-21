-- 042_add_payment_config_tables.sql
-- 添加支付配置表

DO $$ 
DECLARE 
    schema_record RECORD;
BEGIN 
    FOR schema_record IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP 
        -- 微信支付配置表
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.wechat_pay_config (
                id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
                app_id VARCHAR(100) DEFAULT '''',
                mch_id VARCHAR(100) DEFAULT '''',
                api_key VARCHAR(100) DEFAULT '''',
                api_key_v3 VARCHAR(100) DEFAULT '''',
                serial_no VARCHAR(100) DEFAULT '''',
                private_key TEXT DEFAULT '''',
                certificate TEXT DEFAULT '''',
                notify_url VARCHAR(500) DEFAULT '''',
                enabled BOOLEAN DEFAULT FALSE,
                created_at TIMESTAMP DEFAULT NOW(),
                updated_at TIMESTAMP DEFAULT NOW()
            )
        ', schema_record.schema_name);
        
        -- 支付宝配置表
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.alipay_config (
                id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
                app_id VARCHAR(100) DEFAULT '''',
                private_key TEXT DEFAULT '''',
                public_key TEXT DEFAULT '''',
                alipay_public_key TEXT DEFAULT '''',
                notify_url VARCHAR(500) DEFAULT '''',
                return_url VARCHAR(500) DEFAULT '''',
                sign_type VARCHAR(20) DEFAULT ''RSA2'',
                enabled BOOLEAN DEFAULT FALSE,
                created_at TIMESTAMP DEFAULT NOW(),
                updated_at TIMESTAMP DEFAULT NOW()
            )
        ', schema_record.schema_name);
        
        -- 插入默认配置记录
        EXECUTE format('
            INSERT INTO %I.wechat_pay_config (id) 
            SELECT ''default'' WHERE NOT EXISTS (SELECT 1 FROM %I.wechat_pay_config)
        ', schema_record.schema_name, schema_record.schema_name);
        
        EXECUTE format('
            INSERT INTO %I.alipay_config (id) 
            SELECT ''default'' WHERE NOT EXISTS (SELECT 1 FROM %I.alipay_config)
        ', schema_record.schema_name, schema_record.schema_name);
        
    END LOOP; 
END $$;
