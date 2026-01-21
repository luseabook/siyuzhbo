#!/bin/bash
# Database backup script
# Validates: Requirements 14.1, 14.2

set -e

# Configuration
BACKUP_DIR="${BACKUP_DIR:-/tmp/backup}"
OSS_BUCKET="${OSS_BUCKET:-oss://live-commerce-backup}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-live_commerce}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"
DINGTALK_WEBHOOK="${DINGTALK_WEBHOOK:-}"

# Generate timestamp
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="postgres_full_${DATE}.sql.gz"

# Create backup directory
mkdir -p "${BACKUP_DIR}"

echo "[$(date)] Starting database backup..."

# Execute backup
# Validates: Requirements 14.1 - create full database backup daily at 3:00 AM
pg_dump -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" | gzip > "${BACKUP_DIR}/${BACKUP_FILE}"

if [ $? -ne 0 ]; then
    echo "[$(date)] ERROR: Database backup failed!"
    
    # Send alert
    # Validates: Requirements 14.3 - send alert notification on failure
    if [ -n "${DINGTALK_WEBHOOK}" ]; then
        curl -s -X POST "${DINGTALK_WEBHOOK}" \
            -H 'Content-Type: application/json' \
            -d "{\"msgtype\":\"text\",\"text\":{\"content\":\"🔴 数据库备份失败！时间: $(date)\"}}"
    fi
    exit 1
fi

echo "[$(date)] Backup created: ${BACKUP_FILE}"

# Upload to OSS
# Validates: Requirements 14.2 - upload to OSS with 30 day retention
echo "[$(date)] Uploading to OSS..."
ossutil cp "${BACKUP_DIR}/${BACKUP_FILE}" "${OSS_BUCKET}/postgres/${BACKUP_FILE}"

if [ $? -ne 0 ]; then
    echo "[$(date)] ERROR: OSS upload failed!"
    if [ -n "${DINGTALK_WEBHOOK}" ]; then
        curl -s -X POST "${DINGTALK_WEBHOOK}" \
            -H 'Content-Type: application/json' \
            -d "{\"msgtype\":\"text\",\"text\":{\"content\":\"🔴 备份上传OSS失败！时间: $(date)\"}}"
    fi
    exit 1
fi

# Clean up local file
rm -f "${BACKUP_DIR}/${BACKUP_FILE}"

# Clean up old backups in OSS (keep last 30 days)
echo "[$(date)] Cleaning up old backups..."
ossutil rm "${OSS_BUCKET}/postgres/" --include "*.sql.gz" --older-than "${RETENTION_DAYS}d" -r -f 2>/dev/null || true

# Send success notification
if [ -n "${DINGTALK_WEBHOOK}" ]; then
    curl -s -X POST "${DINGTALK_WEBHOOK}" \
        -H 'Content-Type: application/json' \
        -d "{\"msgtype\":\"text\",\"text\":{\"content\":\"✅ 数据库备份完成: ${BACKUP_FILE}\"}}"
fi

echo "[$(date)] Backup completed successfully!"
