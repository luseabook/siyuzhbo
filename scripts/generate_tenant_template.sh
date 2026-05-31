#!/bin/bash
# ============================================
# 生成租户数据库模板脚本
# 从测试租户导出完整结构和基础数据
# 排除用户数据和订单数据
# ============================================

DB_HOST="${DB_HOST:?DB_HOST is required}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-live_user}"
DB_NAME="${DB_NAME:-live_commerce}"
SOURCE_SCHEMA="${SOURCE_SCHEMA:?SOURCE_SCHEMA is required}"
OUTPUT_FILE="tenant_template.sql"

echo "正在从 $SOURCE_SCHEMA 导出模板..."

# 导出表结构（所有表）
pg_dump "postgresql://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}" \
  --schema=${SOURCE_SCHEMA} \
  --schema-only \
  -f schema_only.sql

# 导出基础配置数据（排除用户和订单相关表）
pg_dump "postgresql://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}" \
  --schema=${SOURCE_SCHEMA} \
  --data-only \
  --exclude-table="${SOURCE_SCHEMA}.members" \
  --exclude-table="${SOURCE_SCHEMA}.orders" \
  --exclude-table="${SOURCE_SCHEMA}.order_items" \
  --exclude-table="${SOURCE_SCHEMA}.order_shipments" \
  --exclude-table="${SOURCE_SCHEMA}.order_shipment_items" \
  --exclude-table="${SOURCE_SCHEMA}.order_status_logs" \
  --exclude-table="${SOURCE_SCHEMA}.payment_records" \
  --exclude-table="${SOURCE_SCHEMA}.refund_records" \
  --exclude-table="${SOURCE_SCHEMA}.refunds" \
  --exclude-table="${SOURCE_SCHEMA}.refund_items" \
  --exclude-table="${SOURCE_SCHEMA}.after_sales" \
  --exclude-table="${SOURCE_SCHEMA}.after_sale_logs" \
  --exclude-table="${SOURCE_SCHEMA}.commissions" \
  --exclude-table="${SOURCE_SCHEMA}.commission_withdrawals" \
  --exclude-table="${SOURCE_SCHEMA}.brokerages" \
  --exclude-table="${SOURCE_SCHEMA}.extracts" \
  --exclude-table="${SOURCE_SCHEMA}.user_extracts" \
  --exclude-table="${SOURCE_SCHEMA}.promoters" \
  --exclude-table="${SOURCE_SCHEMA}.user_addresses" \
  --exclude-table="${SOURCE_SCHEMA}.user_coupons" \
  --exclude-table="${SOURCE_SCHEMA}.user_red_packets" \
  --exclude-table="${SOURCE_SCHEMA}.carts" \
  --exclude-table="${SOURCE_SCHEMA}.cart_items" \
  --exclude-table="${SOURCE_SCHEMA}.collections" \
  --exclude-table="${SOURCE_SCHEMA}.addresses" \
  --exclude-table="${SOURCE_SCHEMA}.feedbacks" \
  --exclude-table="${SOURCE_SCHEMA}.member_tags" \
  --exclude-table="${SOURCE_SCHEMA}.member_purchase_records" \
  --exclude-table="${SOURCE_SCHEMA}.group_members" \
  --exclude-table="${SOURCE_SCHEMA}.watch_reward_records" \
  --exclude-table="${SOURCE_SCHEMA}.room_users" \
  --exclude-table="${SOURCE_SCHEMA}.room_comments" \
  --exclude-table="${SOURCE_SCHEMA}.room_user_statuses" \
  --exclude-table="${SOURCE_SCHEMA}.live_rooms" \
  --exclude-table="${SOURCE_SCHEMA}.live_room_schemes" \
  --exclude-table="${SOURCE_SCHEMA}.room_products" \
  --exclude-table="${SOURCE_SCHEMA}.room_robots" \
  --exclude-table="${SOURCE_SCHEMA}.room_statistics" \
  --exclude-table="${SOURCE_SCHEMA}.playbacks" \
  --exclude-table="${SOURCE_SCHEMA}.watch_rewards" \
  --exclude-table="${SOURCE_SCHEMA}.capital_flows" \
  --exclude-table="${SOURCE_SCHEMA}.stock_locks" \
  --exclude-table="${SOURCE_SCHEMA}.groupon_activities" \
  --exclude-table="${SOURCE_SCHEMA}.groupon_groups" \
  --exclude-table="${SOURCE_SCHEMA}.groupon_members" \
  --exclude-table="${SOURCE_SCHEMA}.seckill_activities" \
  --exclude-table="${SOURCE_SCHEMA}.seckill_orders" \
  --exclude-table="${SOURCE_SCHEMA}.seckill_products" \
  --exclude-table="${SOURCE_SCHEMA}.combination_activities" \
  --exclude-table="${SOURCE_SCHEMA}.combination_products" \
  --exclude-table="${SOURCE_SCHEMA}.complaints" \
  --exclude-table="${SOURCE_SCHEMA}.complaint_media" \
  --exclude-table="${SOURCE_SCHEMA}.complaint_notifications" \
  --exclude-table="${SOURCE_SCHEMA}.complaint_operation_logs" \
  --exclude-table="${SOURCE_SCHEMA}.complaint_orders" \
  -f data_only.sql

# 合并文件
cat schema_only.sql data_only.sql > ${OUTPUT_FILE}

# 替换 schema 名称为占位符
sed -i "s/${SOURCE_SCHEMA}/TENANT_SCHEMA_PLACEHOLDER/g" ${OUTPUT_FILE}

# 清理临时文件
rm -f schema_only.sql data_only.sql

echo "模板已生成: ${OUTPUT_FILE}"
echo "使用时将 TENANT_SCHEMA_PLACEHOLDER 替换为实际的租户 schema 名称"
