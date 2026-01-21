-- ============================================
-- 导出租户模板的 SQL 脚本
-- 在数据库中执行此脚本，然后手动导出结果
-- ============================================

-- 步骤 1: 创建临时 schema 用于存放干净的模板
DROP SCHEMA IF EXISTS tenant_template CASCADE;
CREATE SCHEMA tenant_template;

-- 步骤 2: 从测试租户复制表结构（不含数据）
-- 使用 pg_dump 命令导出：
-- pg_dump "postgresql://live_user:***REMOVED***@pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com:5432/live_commerce" \
--   --schema=tenant_69947e17bf10cf53de12a6082a1fe610 \
--   --schema-only \
--   -f tenant_schema.sql

-- 步骤 3: 导出基础配置数据（排除用户/订单相关）
-- pg_dump "postgresql://live_user:***REMOVED***@pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com:5432/live_commerce" \
--   --schema=tenant_69947e17bf10cf53de12a6082a1fe610 \
--   --data-only \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.categories \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.brands \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.product_labels \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.spec_templates \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.freight_templates \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.freight_regions \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.freight_free_rules \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.express_companies \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.distribution_settings \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.agent_levels \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.promoter_levels \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.robots \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.sensitive_words \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.user_tags \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.user_groups \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.roles \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.wechat_pay_config \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.alipay_config \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.huifu_pay_config \
--   --table=tenant_69947e17bf10cf53de12a6082a1fe610.feature_switch_configs \
--   -f tenant_data.sql
