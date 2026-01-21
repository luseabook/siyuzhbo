-- 检查 RTC 表是否存在的脚本
-- 运行方式: psql -U postgres -d your_database -f scripts/check_rtc_tables.sql

-- 查看所有租户 schema
SELECT schema_name 
FROM information_schema.schemata 
WHERE schema_name LIKE 'tenant_%';

-- 检查 live_rtc_sessions 表是否存在于各个租户 schema
SELECT 
    table_schema,
    table_name
FROM information_schema.tables 
WHERE table_name = 'live_rtc_sessions'
ORDER BY table_schema;

-- 如果表不存在，需要执行迁移
-- 可以手动执行 tenant-backend/migrations/031_live_rtc_tables.sql
