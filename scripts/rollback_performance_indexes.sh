#!/bin/bash
# ============================================================================
# Rollback Performance Optimization Indexes
# ============================================================================
# This script removes all performance optimization indexes created by
# 999_performance_optimization_indexes.sql from all tenant schemas.
#
# Usage: ./scripts/rollback_performance_indexes.sh
#
# Environment Variables (from .env or export):
#   DB_HOST      - Database host (default: localhost)
#   DB_PORT      - Database port (default: 5432)
#   DB_USER      - Database user (default: postgres)
#   DB_PASSWORD  - Database password (required)
#   DB_NAME      - Database name (default: live_commerce)
#
# Features:
#   - Removes indexes from all tenant_* schemas
#   - Uses DROP INDEX IF EXISTS (idempotent)
#   - Uses DROP INDEX CONCURRENTLY where possible (no table locks)
#   - Logs success/failure for each schema
#   - Tracks execution time
#
# WARNING: This will remove performance optimizations. Only use if:
#   - Indexes are causing issues
#   - Need to recreate indexes with different settings
#   - Rolling back a failed migration
# ============================================================================

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Load environment variables from .env if exists
if [ -f .env ]; then
    echo -e "${BLUE}Loading environment variables from .env${NC}"
    export $(grep -v '^#' .env | xargs)
fi

# Database connection parameters
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-}"
DB_NAME="${DB_NAME:-live_commerce}"

# Validate required parameters
if [ -z "$DB_PASSWORD" ]; then
    echo -e "${RED}Error: DB_PASSWORD is required${NC}"
    echo "Set it via environment variable or .env file"
    exit 1
fi

# Export PGPASSWORD for psql
export PGPASSWORD="$DB_PASSWORD"

# Indexes to remove (from migration file)
INDEXES_TO_DROP=(
    "idx_orders_member_id"
    "idx_commissions_order_item_id"
    "idx_order_items_product_id"
    "idx_order_items_sku_id"
    "idx_members_status_level_created"
    "idx_members_status_created"
    "idx_stock_locks_status_expire"
    "idx_products_active_category"
    "idx_products_active_brand"
    "idx_products_active_sort"
    "idx_orders_active_created"
    "idx_merchant_stats_date_merchant"
    "idx_user_behavior_user_last_payment"
    "idx_products_labels_gin"
    "idx_products_virtual_fields_gin"
    "idx_products_label_hot"
)

# Log file
LOG_DIR="logs"
mkdir -p "$LOG_DIR"
LOG_FILE="$LOG_DIR/rollback_indexes_$(date +%Y%m%d_%H%M%S).log"

# Function to log messages
log() {
    echo -e "$1" | tee -a "$LOG_FILE"
}

# Function to execute SQL
execute_sql() {
    local schema=$1
    local sql=$2
    psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
         -c "SET search_path TO $schema; $sql" 2>&1
}

# Confirmation prompt
log "${YELLOW}============================================================================${NC}"
log "${YELLOW}WARNING: Index Rollback${NC}"
log "${YELLOW}============================================================================${NC}"
log ""
log "This will remove ${#INDEXES_TO_DROP[@]} performance optimization indexes from all tenant schemas."
log ""
log "Database: ${DB_HOST}:${DB_PORT}/${DB_NAME}"
log "Indexes to remove: ${#INDEXES_TO_DROP[@]}"
log ""
log "${RED}This will impact query performance!${NC}"
log ""

# Ask for confirmation
read -p "Are you sure you want to proceed? (yes/no): " CONFIRM
if [ "$CONFIRM" != "yes" ]; then
    log "${BLUE}Rollback cancelled by user${NC}"
    exit 0
fi

log ""
log "${BLUE}============================================================================${NC}"
log "${BLUE}Index Rollback - Started at $(date)${NC}"
log "${BLUE}============================================================================${NC}"
log ""
log "Log file: $LOG_FILE"
log ""

# Get list of all tenant schemas
log "${BLUE}Fetching tenant schemas...${NC}"
TENANT_SCHEMAS=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
    -t -c "SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant_%' ORDER BY schema_name;" \
    | tr -d ' ')

if [ -z "$TENANT_SCHEMAS" ]; then
    log "${YELLOW}Warning: No tenant schemas found (tenant_*)${NC}"
    exit 0
fi

SCHEMA_COUNT=$(echo "$TENANT_SCHEMAS" | wc -l)
log "${GREEN}Found $SCHEMA_COUNT tenant schema(s)${NC}"
log ""

# Counters
SUCCESS_COUNT=0
FAILED_COUNT=0
FAILED_SCHEMAS=()

# Process each tenant schema
CURRENT=0
for SCHEMA in $TENANT_SCHEMAS; do
    CURRENT=$((CURRENT + 1))
    log "${BLUE}[$CURRENT/$SCHEMA_COUNT] Processing schema: $SCHEMA${NC}"

    START_TIME=$(date +%s)
    SCHEMA_FAILED=false

    # Drop each index
    for INDEX_NAME in "${INDEXES_TO_DROP[@]}"; do
        # Try CONCURRENTLY first (doesn't lock table)
        if execute_sql "$SCHEMA" "DROP INDEX CONCURRENTLY IF EXISTS $INDEX_NAME;" >> "$LOG_FILE" 2>&1; then
            log "${GREEN}  ✓ Dropped: $INDEX_NAME${NC}"
        else
            # Fallback to regular DROP (may lock table briefly)
            if execute_sql "$SCHEMA" "DROP INDEX IF EXISTS $INDEX_NAME;" >> "$LOG_FILE" 2>&1; then
                log "${YELLOW}  ⚠ Dropped (with lock): $INDEX_NAME${NC}"
            else
                log "${RED}  ✗ Failed to drop: $INDEX_NAME${NC}"
                SCHEMA_FAILED=true
            fi
        fi
    done

    END_TIME=$(date +%s)
    DURATION=$((END_TIME - START_TIME))

    if [ "$SCHEMA_FAILED" = false ]; then
        log "${GREEN}  Schema completed successfully (${DURATION}s)${NC}"
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
    else
        log "${RED}  Schema completed with errors (${DURATION}s)${NC}"
        FAILED_COUNT=$((FAILED_COUNT + 1))
        FAILED_SCHEMAS+=("$SCHEMA")
    fi

    log ""
done

# Summary
log "${BLUE}============================================================================${NC}"
log "${BLUE}Rollback Summary${NC}"
log "${BLUE}============================================================================${NC}"
log "Total schemas: $SCHEMA_COUNT"
log "${GREEN}Successful: $SUCCESS_COUNT${NC}"
log "${RED}Failed: $FAILED_COUNT${NC}"

if [ $FAILED_COUNT -gt 0 ]; then
    log ""
    log "${RED}Failed schemas:${NC}"
    for SCHEMA in "${FAILED_SCHEMAS[@]}"; do
        log "  - $SCHEMA"
    done
    log ""
    log "${YELLOW}Check log file for details: $LOG_FILE${NC}"
    exit 1
fi

log ""
log "${GREEN}All indexes removed successfully!${NC}"
log ""
log "${BLUE}Next steps:${NC}"
log "1. Monitor query performance for degradation"
log "2. If needed, reapply indexes: ./scripts/apply_performance_indexes.sh"
log "3. Run ANALYZE on affected tables if needed"
log ""
log "${BLUE}Completed at $(date)${NC}"
log "${BLUE}============================================================================${NC}"

exit 0
