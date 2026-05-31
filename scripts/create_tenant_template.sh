#!/bin/bash
# ============================================
# 创建租户数据库模板
# 从测试租户导出完整结构 + 基础配置数据
# 排除：用户数据、订单数据、直播间数据
# ============================================

set -e

DB_HOST="${DB_HOST:?DB_HOST is required}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-live_user}"
DB_PASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}"
DB_NAME="${DB_NAME:-live_commerce}"
DB_URL="postgresql://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
SOURCE_SCHEMA="${SOURCE_SCHEMA:?SOURCE_SCHEMA is required}"
OUTPUT_FILE="tenant_template.sql"

echo "=========================================="
echo "开始生成租户模板..."
echo "源 Schema: $SOURCE_SCHEMA"
echo "=========================================="

# 1. 导出表结构
echo "步骤 1/4: 导出表结构..."
pg_dump "$DB_URL" \
  --schema=$SOURCE_SCHEMA \
  --schema-only \
  --no-owner \
  --no-privileges \
  -f schema_only.sql

# 2. 导出基础配置数据（只包含需要的表）
echo "步骤 2/4: 导出基础配置数据..."
pg_dump "$DB_URL" \
  --schema=$SOURCE_SCHEMA \
  --data-only \
  --no-owner \
  --table="${SOURCE_SCHEMA}.categories" \
  --table="${SOURCE_SCHEMA}.brands" \
  --table="${SOURCE_SCHEMA}.product_labels" \
  --table="${SOURCE_SCHEMA}.spec_templates" \
  --table="${SOURCE_SCHEMA}.freight_templates" \
  --table="${SOURCE_SCHEMA}.freight_regions" \
  --table="${SOURCE_SCHEMA}.freight_free_rules" \
  --table="${SOURCE_SCHEMA}.express_companies" \
  --table="${SOURCE_SCHEMA}.distribution_settings" \
  --table="${SOURCE_SCHEMA}.agent_levels" \
  --table="${SOURCE_SCHEMA}.agent_level_tasks" \
  --table="${SOURCE_SCHEMA}.promoter_levels" \
  --table="${SOURCE_SCHEMA}.commission_policies" \
  --table="${SOURCE_SCHEMA}.diy_pages" \
  --table="${SOURCE_SCHEMA}.robots" \
  --table="${SOURCE_SCHEMA}.sensitive_words" \
  --table="${SOURCE_SCHEMA}.user_tags" \
  --table="${SOURCE_SCHEMA}.user_groups" \
  --table="${SOURCE_SCHEMA}.auto_tag_rules" \
  --table="${SOURCE_SCHEMA}.roles" \
  --table="${SOURCE_SCHEMA}.wechat_pay_config" \
  --table="${SOURCE_SCHEMA}.alipay_config" \
  --table="${SOURCE_SCHEMA}.huifu_pay_config" \
  --table="${SOURCE_SCHEMA}.feature_switch_configs" \
  --table="${SOURCE_SCHEMA}.complaint_quick_replies" \
  --table="${SOURCE_SCHEMA}.coupons" \
  --table="${SOURCE_SCHEMA}.products" \
  --table="${SOURCE_SCHEMA}.product_skus" \
  --table="${SOURCE_SCHEMA}.anchors" \
  -f data_only.sql 2>/dev/null || echo "部分表可能不存在，继续..."

# 3. 合并文件
echo "步骤 3/4: 合并文件..."
cat schema_only.sql > $OUTPUT_FILE
echo "" >> $OUTPUT_FILE
echo "-- ============================================" >> $OUTPUT_FILE
echo "-- 基础配置数据" >> $OUTPUT_FILE
echo "-- ============================================" >> $OUTPUT_FILE
cat data_only.sql >> $OUTPUT_FILE 2>/dev/null || true

# 4. 替换 schema 名称为占位符
echo "步骤 4/4: 替换 schema 名称..."
sed -i "s/${SOURCE_SCHEMA}/TENANT_SCHEMA_PLACEHOLDER/g" $OUTPUT_FILE

# 清理临时文件
rm -f schema_only.sql data_only.sql

# 显示结果
echo "=========================================="
echo "模板生成完成！"
echo "文件: $OUTPUT_FILE"
echo "大小: $(du -h $OUTPUT_FILE | cut -f1)"
echo ""
echo "使用方法："
echo "1. 将文件复制到 admin-backend 的 migrations 目录"
echo "2. 设置环境变量 TENANT_TEMPLATE_PATH 指向该文件"
echo "3. 或将文件放到 /app/migrations/tenant_template.sql"
echo "=========================================="
