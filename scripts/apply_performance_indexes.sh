#!/bin/bash
# ============================================================================
# Apply Performance Optimization Indexes to All Tenant Schemas
# ============================================================================
# This script applies the performance optimization indexes from migration
# 999_performance_optimization_indexes.sql to all tenant schemas.
#
# Usage: ./scripts/apply_performance_indexes.sh
#
# Environment Variables (from .env or export):
#   DB_HOST      - Database host (default: localhost)
#   DB_PORT      - Database port (default: 5432)
#   DB_USER      - Database user (default: postgres)
#   DB_PASSWORD  - Database password (required)
#   DB_NAME      - Database name (default: live_commerce)
#
# Features:
#   - Applies indexes to all tenant_* schemas
#   - Uses CREATE INDEX IF NOT EXISTS (idempotent)
#   - Uses CREATE INDEX CONCURRENTLY where possible (no table locks)
#   - Runs ANALYZE after index creation
#   - Logs success/failure for each schema
#   - Tracks execution time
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

# Migration file path
MIGRATION_FILE="database/migrations/999_performance_optimization_indexes.sql"

# Check if migration file exists
if [ ! -f "$MIGRATION_FILE" ]; then
    echo -e "${RED}Error: Migration file not found: $MIGRATION_FILE${NC}"
    exit 1
fi

# Log file
LOG_DIR="logs"
mkdir -p "$LOG_DIR"
LOG_FILE="$LOG_DIR/apply_indexes_$(date +%Y%m%d_%H%M%S).log"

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

# Start
log "${BLUE}============================================================================${NC}"
log "${BLUE}Performance Index Migration - Started at $(date)${NC}"
log "${BLUE}============================================================================${NC}"
log ""
log "Database: ${DB_HOST}:${DB_PORT}/${DB_NAME}"
log "Migration file: $MIGRATION_FILE"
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

    # Apply migration to this schema
    if execute_sql "$SCHEMA" "$(cat $MIGRATION_FILE)" >> "$LOG_FILE" 2>&1; then
        # Run ANALYZE to update statistics
        if execute_sql "$SCHEMA" "ANALYZE;" >> "$LOG_FILE" 2>&1; then
            END_TIME=$(date +%s)
            DURATION=$((END_TIME - START_TIME))
            log "${GREEN}  ✓ Success (${DURATION}s)${NC}"
            SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        else
            log "${YELLOW}  ⚠ Indexes created but ANALYZE failed${NC}"
            SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        fi
    else
        END_TIME=$(date +%s)
        DURATION=$((END_TIME - START_TIME))
        log "${RED}  ✗ Failed (${DURATION}s)${NC}"
        FAILED_COUNT=$((FAILED_COUNT + 1))
        FAILED_SCHEMAS+=("$SCHEMA")
    fi

    log ""
done

# Summary
log "${BLUE}============================================================================${NC}"
log "${BLUE}Migration Summary${NC}"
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
log "${GREEN}All indexes applied successfully!${NC}"
log ""
log "${BLUE}Next steps:${NC}"
log "1. Run verification script: ./scripts/verify_indexes.sh"
log "2. Monitor index usage: SELECT * FROM pg_stat_user_indexes WHERE schemaname LIKE 'tenant_%';"
log "3. Check query performance improvements"
log ""
log "${BLUE}Completed at $(date)${NC}"
log "${BLUE}============================================================================${NC}"

exit 0
