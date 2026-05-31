#!/bin/bash

# ============================================
# 租户数据导出脚本
# 用于独立部署时迁移租户数据
# ============================================

# 配置 - 源数据库（现有环境）
SRC_HOST="${SRC_HOST:?SRC_HOST is required}"
SRC_PORT="${SRC_PORT:-5432}"
SRC_USER="${SRC_USER:-live_user}"
SRC_PASS="${SRC_PASS:?SRC_PASS is required}"
SRC_DB="${SRC_DB:-live_commerce}"

# 要导出的租户ID
TENANT_ID="${TENANT_ID:?TENANT_ID is required}"
SCHEMA_NAME="tenant_${TENANT_ID}"

# 导出目录
EXPORT_DIR="./tenant_export_$(date +%Y%m%d_%H%M%S)"
mkdir -p "$EXPORT_DIR"

echo "============================================"
echo "租户数据导出工具"
echo "============================================"
echo "源数据库: $SRC_HOST"
echo "租户ID: $TENANT_ID"
echo "Schema: $SCHEMA_NAME"
echo "导出目录: $EXPORT_DIR"
echo "============================================"

export PGPASSWORD="$SRC_PASS"

# 1. 导出租户 Schema 结构（不含数据）
echo ""
echo "[1/4] 导出 Schema 结构..."
pg_dump -h "$SRC_HOST" -p "$SRC_PORT" -U "$SRC_USER" -d "$SRC_DB" \
    --schema="$SCHEMA_NAME" \
    --schema-only \
    --no-owner \
    --no-privileges \
    -f "$EXPORT_DIR/01_schema_structure.sql"

if [ $? -eq 0 ]; then
    echo "✓ Schema 结构导出成功"
else
    echo "✗ Schema 结构导出失败"
    exit 1
fi

# 2. 导出租户 Schema 数据
echo ""
echo "[2/4] 导出 Schema 数据..."
pg_dump -h "$SRC_HOST" -p "$SRC_PORT" -U "$SRC_USER" -d "$SRC_DB" \
    --schema="$SCHEMA_NAME" \
    --data-only \
    --no-owner \
    --no-privileges \
    -f "$EXPORT_DIR/02_schema_data.sql"

if [ $? -eq 0 ]; then
    echo "✓ Schema 数据导出成功"
else
    echo "✗ Schema 数据导出失败"
    exit 1
fi

# 3. 导出 public.tenants 中该租户的记录
echo ""
echo "[3/4] 导出租户基础信息..."
psql -h "$SRC_HOST" -p "$SRC_PORT" -U "$SRC_USER" -d "$SRC_DB" \
    -c "COPY (SELECT * FROM public.tenants WHERE id = '$TENANT_ID') TO STDOUT WITH CSV HEADER" \
    > "$EXPORT_DIR/03_tenant_info.csv"

if [ $? -eq 0 ]; then
    echo "✓ 租户基础信息导出成功"
else
    echo "✗ 租户基础信息导出失败"
fi

# 4. 导出 public.tenant_configs 中该租户的配置
echo ""
echo "[4/4] 导出租户配置..."
psql -h "$SRC_HOST" -p "$SRC_PORT" -U "$SRC_USER" -d "$SRC_DB" \
    -c "COPY (SELECT * FROM public.tenant_configs WHERE tenant_id = '$TENANT_ID') TO STDOUT WITH CSV HEADER" \
    > "$EXPORT_DIR/04_tenant_config.csv"

if [ $? -eq 0 ]; then
    echo "✓ 租户配置导出成功"
else
    echo "✗ 租户配置导出失败"
fi

# 5. 生成导入脚本
echo ""
echo "生成导入脚本..."

cat > "$EXPORT_DIR/import_to_new_db.sh" << 'IMPORT_SCRIPT'
#!/bin/bash

# ============================================
# 租户数据导入脚本
# 在新数据库上执行此脚本
# ============================================

# 配置 - 目标数据库（新环境）
DST_HOST="新数据库地址"
DST_PORT="5432"
DST_USER="live_user"
DST_PASS="新数据库密码"
DST_DB="live_commerce"

export PGPASSWORD="$DST_PASS"

echo "开始导入数据到新数据库..."

# 1. 创建 Schema 结构
echo "[1/4] 创建 Schema 结构..."
psql -h "$DST_HOST" -p "$DST_PORT" -U "$DST_USER" -d "$DST_DB" \
    -f "01_schema_structure.sql"

# 2. 导入数据
echo "[2/4] 导入 Schema 数据..."
psql -h "$DST_HOST" -p "$DST_PORT" -U "$DST_USER" -d "$DST_DB" \
    -f "02_schema_data.sql"

# 3. 导入租户基础信息（如果是独立部署，可能不需要）
echo "[3/4] 导入租户基础信息..."
# 如果新数据库没有 public.tenants 表，先创建
psql -h "$DST_HOST" -p "$DST_PORT" -U "$DST_USER" -d "$DST_DB" << 'EOF'
CREATE TABLE IF NOT EXISTS public.tenants (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_name VARCHAR(50),
    contact_phone VARCHAR(20),
    email VARCHAR(100),
    logo VARCHAR(500),
    status VARCHAR(20) DEFAULT 'active',
    secret_key VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.tenant_configs (
    tenant_id VARCHAR(36) PRIMARY KEY,
    traffic_quota DECIMAL(12,2) DEFAULT 0,
    used_traffic DECIMAL(12,2) DEFAULT 0,
    prepaid_balance DECIMAL(12,2) DEFAULT 0,
    max_rooms INT DEFAULT 10,
    max_products INT DEFAULT 1000,
    max_members INT DEFAULT 100000,
    config JSONB,
    updated_at TIMESTAMP DEFAULT NOW()
);
EOF

# 从 CSV 导入
psql -h "$DST_HOST" -p "$DST_PORT" -U "$DST_USER" -d "$DST_DB" \
    -c "\COPY public.tenants FROM '03_tenant_info.csv' WITH CSV HEADER"

echo "[4/4] 导入租户配置..."
psql -h "$DST_HOST" -p "$DST_PORT" -U "$DST_USER" -d "$DST_DB" \
    -c "\COPY public.tenant_configs FROM '04_tenant_config.csv' WITH CSV HEADER"

echo ""
echo "============================================"
echo "导入完成！"
echo "============================================"
IMPORT_SCRIPT

chmod +x "$EXPORT_DIR/import_to_new_db.sh"

# 6. 统计导出数据
echo ""
echo "============================================"
echo "导出完成！统计信息："
echo "============================================"

# 统计各表数据量
echo ""
echo "各表数据量："
psql -h "$SRC_HOST" -p "$SRC_PORT" -U "$SRC_USER" -d "$SRC_DB" << EOF
SELECT 
    table_name,
    (SELECT COUNT(*) FROM ${SCHEMA_NAME}."" || table_name || "") as row_count
FROM information_schema.tables 
WHERE table_schema = '${SCHEMA_NAME}'
ORDER BY table_name;
EOF

# 显示文件大小
echo ""
echo "导出文件："
ls -lh "$EXPORT_DIR"

echo ""
echo "============================================"
echo "导出目录: $EXPORT_DIR"
echo ""
echo "下一步操作："
echo "1. 将 $EXPORT_DIR 目录复制到新服务器"
echo "2. 修改 import_to_new_db.sh 中的数据库连接信息"
echo "3. 执行 ./import_to_new_db.sh"
echo "============================================"
