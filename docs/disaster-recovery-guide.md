# 灾难恢复指南

本文档描述私域直播带货SaaS系统的灾难恢复流程。
Validates: Requirements 14.4, 14.5

## 1. 恢复目标

- **RTO (Recovery Time Objective)**: 1小时内完成恢复
- **RPO (Recovery Point Objective)**: 最多丢失5分钟数据

## 2. 备份策略

### 2.1 全量备份
- 频率: 每天凌晨3:00
- 保留期: 30天
- 存储位置: 阿里云OSS

### 2.2 增量备份 (WAL归档)
- 频率: 实时
- 保留期: 7天
- 存储位置: 阿里云OSS

## 3. 恢复流程

### 3.1 准备工作
1. 确认故障类型和影响范围
2. 通知相关团队
3. 准备恢复环境

### 3.2 恢复步骤

#### Step 1: 停止应用服务 (5分钟)
```bash
kubectl scale deployment admin-backend --replicas=0 -n live-commerce
kubectl scale deployment tenant-backend --replicas=0 -n live-commerce
```

#### Step 2: 下载备份文件 (10分钟)
```bash
# 下载最近的全量备份
ossutil cp oss://live-commerce-backup/postgres/postgres_full_YYYYMMDD.sql.gz /tmp/backup/

# 解压备份文件
gunzip /tmp/backup/postgres_full_YYYYMMDD.sql.gz
```

#### Step 3: 恢复数据库 (20分钟)
```bash
# 创建新数据库
psql -h $DB_HOST -U postgres -c "CREATE DATABASE live_commerce_restore;"

# 恢复数据
psql -h $DB_HOST -U postgres -d live_commerce_restore < /tmp/backup/postgres_full_YYYYMMDD.sql
```

#### Step 4: 应用WAL日志 (15分钟)
```bash
# 下载WAL日志
ossutil cp oss://live-commerce-backup/wal/ /tmp/wal/ -r

# 应用WAL日志到目标时间点
pg_restore --target-time="2024-01-01 12:00:00" ...
```

#### Step 5: 验证数据完整性 (5分钟)
```bash
# 检查表数量
psql -h $DB_HOST -U postgres -d live_commerce_restore -c "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public';"

# 检查关键数据
psql -h $DB_HOST -U postgres -d live_commerce_restore -c "SELECT count(*) FROM tenants;"
psql -h $DB_HOST -U postgres -d live_commerce_restore -c "SELECT count(*) FROM orders;"
```

#### Step 6: 切换数据库 (5分钟)
```bash
# 重命名数据库
psql -h $DB_HOST -U postgres -c "ALTER DATABASE live_commerce RENAME TO live_commerce_old;"
psql -h $DB_HOST -U postgres -c "ALTER DATABASE live_commerce_restore RENAME TO live_commerce;"
```

#### Step 7: 启动应用服务 (5分钟)
```bash
kubectl scale deployment admin-backend --replicas=2 -n live-commerce
kubectl scale deployment tenant-backend --replicas=2 -n live-commerce

# 验证服务状态
kubectl get pods -n live-commerce
```

## 4. 时间点恢复

Validates: Requirements 14.5 - 支持7天内任意时间点恢复

```bash
# 恢复到指定时间点
pg_restore \
  --target-time="2024-01-01 12:00:00" \
  --recovery-target-action=promote \
  /tmp/backup/postgres_full_YYYYMMDD.sql
```

## 5. 验证清单

- [ ] 数据库连接正常
- [ ] 所有表已恢复
- [ ] 关键数据完整
- [ ] 应用服务正常启动
- [ ] API响应正常
- [ ] 监控告警正常

## 6. 联系人

- DBA: [联系方式]
- 运维: [联系方式]
- 开发: [联系方式]
