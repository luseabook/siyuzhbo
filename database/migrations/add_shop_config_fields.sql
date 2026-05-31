-- 添加 shop_configs 表缺失的字段
-- 执行方式: psql -h "$DB_HOST" -U "${DB_USER:-live_user}" -d "${DB_NAME:-live_commerce}" -f add_shop_config_fields.sql

-- 添加客服配置字段
ALTER TABLE tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs 
ADD COLUMN IF NOT EXISTS customer_service_corp_id VARCHAR(100),
ADD COLUMN IF NOT EXISTS customer_service_url VARCHAR(500);

-- 确认修改
SELECT column_name, data_type 
FROM information_schema.columns 
WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
AND table_name = 'shop_configs'
ORDER BY ordinal_position;
