#!/bin/bash

# Security Cleanup Script
# This script removes hardcoded credentials from documentation and scripts

echo "=== Security Cleanup Script ==="
echo "Removing hardcoded credentials from files..."

# Files to clean up
FILES_TO_CLEAN=(
    "database/migrations/add_invite_code_to_members.sql"
    "DEPLOYMENT_STEPS.md"
    "docs/租户端单机部署教程.md"
    "docs/管理端独立部署教程.md"
    "scripts/README_payment_debug.md"
    "scripts/quick_payment_check.md"
    "scripts/test_frontend_api.md"
    "scripts/export_tenant_simple.md"
    "scripts/check_random_amount.sh"
    "scripts/create_tenant_template.sh"
    "scripts/export_tenant_data.sh"
    "scripts/export_tenant_template.sql"
    "scripts/generate_tenant_template.sh"
    "scripts/optimize_payment_config.sh"
)

# Backup directory
BACKUP_DIR="./security_cleanup_backup_$(date +%Y%m%d_%H%M%S)"
mkdir -p "$BACKUP_DIR"

echo "Creating backups in: $BACKUP_DIR"

# Function to clean a file
clean_file() {
    local file=$1
    if [ -f "$file" ]; then
        echo "Processing: $file"

        # Create backup
        cp "$file" "$BACKUP_DIR/$(basename $file).bak"

        # Replace hardcoded credentials with environment variables
        sed -i.tmp \
            -e 's#postgresql://[^:@/]\+:[^@/]\+@[^/]\+/#postgresql://${DB_USER}:${DB_PASSWORD}@${DB_HOST}/#g' \
            -e 's/[A-Za-z0-9.-]*\.pg\.rds\.aliyuncs\.com/${DB_HOST}/g' \
            -e 's/live_user/${DB_USER}/g' \
            -e "s/PGPASSWORD='[^']*'/PGPASSWORD=\${DB_PASSWORD}/g" \
            -e 's/password: "[^"]*"/password: "${DB_PASSWORD}"/g' \
            -e 's/密码: [^\n]*/密码: ${DB_PASSWORD}/g' \
            "$file"

        # Remove temp file
        rm -f "${file}.tmp"

        echo "  ✓ Cleaned: $file"
    else
        echo "  ⚠ File not found: $file"
    fi
}

# Clean each file
for file in "${FILES_TO_CLEAN[@]}"; do
    clean_file "$file"
done

echo ""
echo "=== Cleanup Summary ==="
echo "✓ Backups created in: $BACKUP_DIR"
echo "✓ Hardcoded credentials replaced with environment variables"
echo ""
echo "Next steps:"
echo "1. Review the changes: git diff"
echo "2. Set environment variables before running scripts:"
echo "   export DB_HOST=your_host"
echo "   export DB_USER=your_user"
echo "   export DB_PASSWORD=your_password"
echo "3. Test the scripts with environment variables"
echo "4. Commit the changes: git add . && git commit -m 'security: Remove hardcoded credentials'"
echo ""
echo "⚠️  IMPORTANT: Rotate the exposed credentials immediately!"
