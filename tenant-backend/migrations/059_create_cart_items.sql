-- Ensure the user cart table exists for every tenant schema.
-- Older production tenants may predate tenant-scoped cart_items creation.

DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN
        SELECT schema_name
        FROM information_schema.schemata
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.cart_items (
                id VARCHAR(36) PRIMARY KEY,
                user_id VARCHAR(36) NOT NULL,
                product_id VARCHAR(36) NOT NULL,
                sku_id VARCHAR(36),
                quantity INT NOT NULL DEFAULT 1,
                selected BOOLEAN DEFAULT true,
                created_at TIMESTAMP DEFAULT NOW(),
                updated_at TIMESTAMP DEFAULT NOW()
            )', schema_rec.schema_name);

        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON %I.cart_items(user_id)', schema_rec.schema_name);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON %I.cart_items(product_id)', schema_rec.schema_name);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_user_product_sku ON %I.cart_items(user_id, product_id, sku_id)', schema_rec.schema_name);
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO live_user', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.cart_items OWNER TO live_user', schema_rec.schema_name);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %I.cart_items TO live_user', schema_rec.schema_name);
    END LOOP;
END $$;
