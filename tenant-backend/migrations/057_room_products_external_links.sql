-- 057: support per-room external products with independent purchase links

DO $$
DECLARE
    v_schema TEXT;
BEGIN
    FOR v_schema IN
        SELECT schema_name
        FROM information_schema.schemata
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS product_type VARCHAR(20) DEFAULT ''internal''', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS external_url VARCHAR(1000)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS external_title VARCHAR(255)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS external_image VARCHAR(500)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS external_price VARCHAR(64)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS in_cart BOOLEAN DEFAULT FALSE', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS is_sold_out BOOLEAN DEFAULT FALSE', v_schema);
        EXECUTE format('ALTER TABLE %I.room_products ALTER COLUMN product_id DROP NOT NULL', v_schema);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_room_products_product_type ON %I.room_products(product_type)', v_schema);
    END LOOP;
END $$;
