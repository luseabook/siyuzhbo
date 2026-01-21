-- 043_add_huifu_pay_config.sql
-- 添加汇付天下支付配置表

DO $$ 
DECLARE 
    schema_record RECORD;
BEGIN 
    FOR schema_record IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP 
        -- 汇付天下支付配置表
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.huifu_pay_config (
                id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
                sys_id VARCHAR(100) DEFAULT '''',
                product_id VARCHAR(100) DEFAULT '''',
                huifu_id VARCHAR(100) DEFAULT '''',
                private_key TEXT DEFAULT '''',
                public_key TEXT DEFAULT '''',
                notify_url VARCHAR(500) DEFAULT '''',
                sub_appid VARCHAR(100) DEFAULT '''',
                enabled BOOLEAN DEFAULT FALSE,
                created_at TIMESTAMP DEFAULT NOW(),
                updated_at TIMESTAMP DEFAULT NOW()
            )
        ', schema_record.schema_name);
        
        -- 插入默认配置记录
        EXECUTE format('
            INSERT INTO %I.huifu_pay_config (id) 
            SELECT ''default'' WHERE NOT EXISTS (SELECT 1 FROM %I.huifu_pay_config)
        ', schema_record.schema_name, schema_record.schema_name);
        
    END LOOP; 
END $$;
