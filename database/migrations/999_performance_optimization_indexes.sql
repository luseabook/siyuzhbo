-- Performance Optimization: Add Missing Indexes
-- This migration adds critical indexes identified during performance audit
-- Expected improvement: 10-100x faster for common operations

-- ============================================================================
-- CRITICAL: Missing Foreign Key Indexes
-- Impact: 100-1000x slower JOIN operations
-- ============================================================================

-- Orders table: Add index on member_id (foreign key)
CREATE INDEX IF NOT EXISTS idx_orders_member_id ON orders(member_id);

-- Commissions table: Add index on order_item_id (foreign key)
CREATE INDEX IF NOT EXISTS idx_commissions_order_item_id ON commissions(order_item_id);

-- Order items table: Add indexes on foreign keys
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);
CREATE INDEX IF NOT EXISTS idx_order_items_sku_id ON order_items(sku_id);

-- ============================================================================
-- HIGH PRIORITY: Composite Indexes for Common Query Patterns
-- Impact: 5-10x faster filtered queries
-- ============================================================================

-- Members: Filter by status + level + created_at (common in member listing)
CREATE INDEX IF NOT EXISTS idx_members_status_level_created
    ON members(status, level, created_at)
    WHERE status != 'removed';

-- Members: Filter by status + created_at (common in analytics)
CREATE INDEX IF NOT EXISTS idx_members_status_created
    ON members(status, created_at)
    WHERE status != 'removed';

-- Stock locks: Cleanup query for expired locks
CREATE INDEX IF NOT EXISTS idx_stock_locks_status_expire
    ON stock_locks(status, expire_at)
    WHERE status = 'locked';

-- Products: Active products by category (most common query)
CREATE INDEX IF NOT EXISTS idx_products_active_category
    ON products(category_id, status)
    WHERE status != 'deleted';

-- Products: Active products by brand
CREATE INDEX IF NOT EXISTS idx_products_active_brand
    ON products(brand_id, status)
    WHERE status != 'deleted';

-- ============================================================================
-- MEDIUM PRIORITY: Partial Indexes for Soft Deletes
-- Impact: 20-50% smaller indexes, faster writes
-- ============================================================================

-- Products: Partial index for active products only
CREATE INDEX IF NOT EXISTS idx_products_active_sort
    ON products(sort, created_at)
    WHERE status != 'deleted';

-- Orders: Partial index for non-cancelled orders
CREATE INDEX IF NOT EXISTS idx_orders_active_created
    ON orders(created_at DESC)
    WHERE status NOT IN ('cancelled', 'refunded');

-- ============================================================================
-- MEDIUM PRIORITY: Payment Tables Indexes
-- Impact: Faster payment lookups and analytics
-- ============================================================================

-- Merchant payment stats: Date + merchant lookup
CREATE INDEX IF NOT EXISTS idx_merchant_stats_date_merchant
    ON merchant_payment_stats(date, merchant_id);

-- User payment behavior: User + last payment lookup
CREATE INDEX IF NOT EXISTS idx_user_behavior_user_last_payment
    ON user_payment_behavior(user_id, last_payment_at);

-- ============================================================================
-- MEDIUM PRIORITY: JSONB Indexes
-- Impact: Faster JSONB queries
-- ============================================================================

-- Products: GIN index for labels (for queries like: labels ? 'hot')
CREATE INDEX IF NOT EXISTS idx_products_labels_gin
    ON products USING gin (labels);

-- Products: GIN index for virtual_fields
CREATE INDEX IF NOT EXISTS idx_products_virtual_fields_gin
    ON products USING gin (virtual_fields);

-- Products: Expression index for hot label lookup
CREATE INDEX IF NOT EXISTS idx_products_label_hot
    ON products ((labels ? 'hot'))
    WHERE status != 'deleted';

-- ============================================================================
-- NOTES
-- ============================================================================
-- 1. These indexes should be applied to ALL tenant schemas
-- 2. Run ANALYZE after creating indexes to update statistics
-- 3. Monitor index usage with pg_stat_user_indexes
-- 4. Consider REINDEX CONCURRENTLY if indexes become bloated
