# 租户数据导出 - 简单命令

## 在服务器上执行以下命令

### 1. 设置环境变量

```bash
export PGPASSWORD='***REMOVED***'
export DB_HOST='pgm-bp1srt41c0ppoe1k.pg.rds.aliyuncs.com'
export DB_USER='live_user'
export DB_NAME='live_commerce'
export TENANT_ID='69947e17bf10cf53de12a6082a1fe610'

# 创建导出目录
mkdir -p /tmp/tenant_export
cd /tmp/tenant_export
```

### 2. 导出租户 Schema（结构+数据）

```bash
# 导出完整的租户 schema（包含结构和数据）
pg_dump -h $DB_HOST -U $DB_USER -d $DB_NAME \
    --schema="tenant_$TENANT_ID" \
    --no-owner \
    --no-privileges \
    -f tenant_schema_full.sql

echo "导出完成: tenant_schema_full.sql"
ls -lh tenant_schema_full.sql
```

### 3. 导出租户基础信息（可选）

```bash
# 导出 tenants 表中的记录
psql -h $DB_HOST -U $DB_USER -d $DB_NAME -c \
    "COPY (SELECT * FROM public.tenants WHERE id = '$TENANT_ID') TO STDOUT WITH CSV HEADER" \
    > tenant_info.csv

# 导出 tenant_configs 表中的记录
psql -h $DB_HOST -U $DB_USER -d $DB_NAME -c \
    "COPY (SELECT * FROM public.tenant_configs WHERE tenant_id = '$TENANT_ID') TO STDOUT WITH CSV HEADER" \
    > tenant_config.csv

echo "导出完成"
ls -lh *.csv
```

### 4. 打包下载

```bash
cd /tmp
tar -czvf tenant_export.tar.gz tenant_export/
ls -lh tenant_export.tar.gz

# 可以用 scp 或宝塔文件管理下载
```

---

## 在新数据库导入

### 1. 上传文件到新服务器

### 2. 解压并导入

```bash
cd /tmp
tar -xzvf tenant_export.tar.gz
cd tenant_export

export PGPASSWORD='新数据库密码'
export NEW_DB_HOST='新数据库地址'
export DB_USER='live_user'
export DB_NAME='live_commerce'

# 导入 schema（结构+数据）
psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -f tenant_schema_full.sql
```

### 3. 如果是独立部署（不需要 public.tenants）

独立部署时，`tenant_id` 写在配置文件里，不需要 `public.tenants` 表。

但如果你想保留，可以手动插入：

```sql
-- 连接新数据库
psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME

-- 创建表（如果不存在）
CREATE TABLE IF NOT EXISTS public.tenants (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_name VARCHAR(50),
    contact_phone VARCHAR(20),
    email VARCHAR(100),
    status VARCHAR(20) DEFAULT 'active',
    secret_key VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入租户记录
INSERT INTO public.tenants (id, name, status, created_at)
VALUES ('69947e17bf10cf53de12a6082a1fe610', '商户名称', 'active', NOW());
```

---

## 验证导入成功

```bash
# 检查 schema 是否存在
psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -c \
    "SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant_%';"

# 检查表数量
psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -c \
    "SELECT COUNT(*) as table_count FROM information_schema.tables WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610';"

# 检查关键表数据
psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -c \
    "SELECT COUNT(*) as members FROM tenant_69947e17bf10cf53de12a6082a1fe610.members;"

psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -c \
    "SELECT COUNT(*) as products FROM tenant_69947e17bf10cf53de12a6082a1fe610.products;"

psql -h $NEW_DB_HOST -U $DB_USER -d $DB_NAME -c \
    "SELECT COUNT(*) as orders FROM tenant_69947e17bf10cf53de12a6082a1fe610.orders;"
```

---

## 常见问题

### Q: 导出时报错 "permission denied"
确保 `live_user` 有该 schema 的读取权限。

### Q: 导入时报错 "schema already exists"
先删除旧 schema：
```sql
DROP SCHEMA IF EXISTS tenant_69947e17bf10cf53de12a6082a1fe610 CASCADE;
```

### Q: 独立部署需要改租户ID吗？
不需要！保持原来的 `tenant_id` 即可，只需要在新服务器的 `config.yaml` 中配置：
```yaml
tenant_id: "69947e17bf10cf53de12a6082a1fe610"
```
