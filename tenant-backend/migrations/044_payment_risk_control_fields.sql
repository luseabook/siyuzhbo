-- 支付风控优化：添加随机零头相关字段到 payment_logs 表
-- Requirements: 1.2 - 记录原始金额和实际支付金额

-- 为单租户模式执行（开发环境）
SET search_path TO tenant_dev_tenant_001;

-- 添加原始金额字段（订单原始金额）
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS original_amount DECIMAL(10,2);

-- 添加实际支付金额字段（含随机零头）
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS actual_amount DECIMAL(10,2);

-- 添加随机零头字段（单位：分）
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS random_cents INTEGER DEFAULT 0;

-- 添加字段注释
COMMENT ON COLUMN payment_logs.original_amount IS '原始订单金额';
COMMENT ON COLUMN payment_logs.actual_amount IS '实际支付金额（含随机零头）';
COMMENT ON COLUMN payment_logs.random_cents IS '随机零头（单位：分）';

RESET search_path;

-- 创建函数为所有租户 schema 添加字段
CREATE OR REPLACE FUNCTION add_payment_risk_control_fields(schema_name TEXT) RETURNS VOID AS $
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 添加原始金额字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.payment_logs ADD COLUMN IF NOT EXISTS original_amount DECIMAL(10,2)', schema_name);
    EXCEPTION WHEN undefined_table THEN
        RAISE NOTICE 'Table payment_logs does not exist in schema %', schema_name;
    END;
    
    -- 添加实际支付金额字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.payment_logs ADD COLUMN IF NOT EXISTS actual_amount DECIMAL(10,2)', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    -- 添加随机零头字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.payment_logs ADD COLUMN IF NOT EXISTS random_cents INTEGER DEFAULT 0', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    RAISE NOTICE 'Payment risk control fields added for schema: %', schema_name;
END;
$ LANGUAGE plpgsql;

-- 为所有租户 schema 执行迁移
DO $
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM add_payment_risk_control_fields(schema_rec.schema_name);
    END LOOP;
END $;

-- 清理函数
DROP FUNCTION IF EXISTS add_payment_risk_control_fields(TEXT);

SELECT '044_payment_risk_control_fields migration completed!' as result;
