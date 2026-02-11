#!/bin/bash
# ============================================================================
# Verify Performance Optimization Indexes
# ============================================================================
# This script verifies that all performance optimization indexes have been
# successfully created across all tenant schemas.
#
# Usage: ./scripts/verify_indexes.sh
#
# Environment Variables (from .env or export):
#   DB_HOST      - Database host (default: localhost)
#   DB_PORT      - Database port (default: 5432)
#   DB_USER      - Database user (default: postgres)
#   DB_PASSWORD  - Database password (required)
#   DB_NAME      - Database name (default: live_commerce)
#
# Features:
#   - Checks all expected indexes exist
#   - Reports missing indexes per schema
#   - Shows index sizes
#   - Displays index usage statistics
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

# Expected indexes from migration file
EXPECTED_INDEXES=(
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
LOG_FILE="$LOG_DIR/verify_indexes_$(date +%Y%m%d_%H%M%S).log"

# Function to log messages
log() {
    echo -e "$1" | tee -a "$LOG_FILE"
}

# Function to execute SQL
execute_sql() {
    local schema=$1
    local sql=$2
    psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
         -t -c "SET search_path TO $schema; $sql" 2>&1
}

# Start
log "${BLUE}============================================================================${NC}"
log "${BLUE}Index Verification - Started at $(date)${NC}"
log "${BLUE}============================================================================${NC}"
log ""
log "Database: ${DB_HOST}:${DB_PORT}/${DB_NAME}"
log "Expected indexes: ${#EXPECTED_INDEXES[@]}"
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
TOTAL_SCHEMAS=0
SCHEMAS_OK=0
SCHEMAS_MISSING=0
SCHEMAS_WITH_ISSUES=()

# Process each tenant schema
for SCHEMA in $TENANT_SCHEMAS; do
    TOTAL_SCHEMAS=$((TOTAL_SCHEMAS + 1))
    log "${BLUE}Checking schema: $SCHEMA${NC}"

    MISSING_INDEXES=()

    # Check each expected index
    for INDEX_NAME in "${EXPECTED_INDEXES[@]}"; do
        EXISTS=$(execute_sql "$SCHEMA" \
            "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = '$SCHEMA' AND indexname = '$INDEX_NAME';" \
            | tr -d ' ')

        if [ "$EXISTS" != "1" ]; then
            MISSING_INDEXES+=("$INDEX_NAME")
        fi
    done

    # Report results for this schema
    if [ ${#MISSING_INDEXES[@]} -eq 0 ]; then
        log "${GREEN}  ✓ All ${#EXPECTED_INDEXES[@]} indexes present${NC}"
        SCHEMAS_OK=$((SCHEMAS_OK + 1))
    else
        log "${RED}  ✗ Missing ${#MISSING_INDEXES[@]} index(es):${NC}"
        for MISSING in "${MISSING_INDEXES[@]}"; do
            log "${RED}    - $MISSING${NC}"
        done
        SCHEMAS_MISSING=$((SCHEMAS_MISSING + 1))
        SCHEMAS_WITH_ISSUES+=("$SCHEMA")
    fi

    log ""
done

# Summary
log "${BLUE}============================================================================${NC}"
log "${BLUE}Verification Summary${NC}"
log "${BLUE}============================================================================${NC}"
log "Total schemas checked: $TOTAL_SCHEMAS"
log "${GREEN}Schemas with all indexes: $SCHEMAS_OK${NC}"
log "${RED}Schemas with missing indexes: $SCHEMAS_MISSING${NC}"

if [ $SCHEMAS_MISSING -gt 0 ]; then
    log ""
    log "${RED}Schemas with issues:${NC}"
    for SCHEMA in "${SCHEMAS_WITH_ISSUES[@]}"; do
        log "  - $SCHEMA"
    done
    log ""
    log "${YELLOW}Action required: Run apply_performance_indexes.sh to fix missing indexes${NC}"
fi

log ""

# Show index sizes for first tenant (sample)
FIRST_SCHEMA=$(echo "$TENANT_SCHEMAS" | head -n 1)
log "${BLUE}Index Sizes (sample from $FIRST_SCHEMA):${NC}"
log ""

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << EOF | tee -a "$LOG_FILE"
SET search_path TO $FIRST_SCHEMA;
SELECT
    indexname,
    pg_size_pretty(pg_relation_size(schemaname||'.'||indexname)) as size
FROM pg_indexes
WHERE schemaname = '$FIRST_SCHEMA'
    AND indexname LIKE 'idx_%'
ORDER BY pg_relation_size(schemaname||'.'||indexname) DESC
LIMIT 20;
EOF

log ""

# Show index usage statistics
log "${BLUE}Index Usage Statistics (sample from $FIRST_SCHEMA):${NC}"
log ""

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << EOF | tee -a "$LOG_FILE"
SET search_path TO $FIRST_SCHEMA;
SELECT
    indexrelname as index_name,
    idx_scan as scans,
    idx_tup_read as tuples_read,
    idx_tup_fetch as tuples_fetched
FROM pg_stat_user_indexes
WHERE schemaname = '$FIRST_SCHEMA'
    AND indexrelname LIKE 'idx_%'
ORDER BY idx_scan DESC
LIMIT 20;
EOF

log ""
log "${BLUE}Completed at $(date)${NC}"
log "${BLUE}============================================================================${NC}"

# Exit with error if any schemas have missing indexes
if [ $SCHEMAS_MISSING -gt 0 ]; then
    exit 1
fi

exit 0
