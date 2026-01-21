-- 040: Fix missing tables and columns for tenant schemas
-- This migration ensures all required tables and columns exist

DO $$
DECLARE
    schema_record RECORD;
BEGIN
    -- Loop through all tenant schemas
    FOR schema_record IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        -- 1. Add balance column to members table if not exists
        EXECUTE format('
            ALTER TABLE %I.members 
            ADD COLUMN IF NOT EXISTS balance DECIMAL(10,2) DEFAULT 0
        ', schema_record.schema_name);
        
        -- 2. Add used_order_id column to user_coupons table if not exists
        EXECUTE format('
            ALTER TABLE %I.user_coupons 
            ADD COLUMN IF NOT EXISTS used_order_id VARCHAR(36)
        ', schema_record.schema_name);
        
        -- 3. Create user_collections table if not exists
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.user_collections (
                id VARCHAR(36) PRIMARY KEY,
                user_id VARCHAR(36) NOT NULL,
                product_id VARCHAR(36) NOT NULL,
                created_at TIMESTAMP DEFAULT NOW(),
                UNIQUE(user_id, product_id)
            )
        ', schema_record.schema_name);
        
        -- 4. Create index on user_collections if not exists
        EXECUTE format('
            CREATE INDEX IF NOT EXISTS idx_user_collections_user_id 
            ON %I.user_collections(user_id)
        ', schema_record.schema_name);
        
        -- 5. Create red_packet_claims table if not exists
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.red_packet_claims (
                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                red_packet_id VARCHAR(36) NOT NULL,
                member_id VARCHAR(36) NOT NULL,
                amount DECIMAL(10,2) NOT NULL,
                claimed_at TIMESTAMP DEFAULT NOW()
            )
        ', schema_record.schema_name);
        
        -- 6. Create indexes on red_packet_claims if not exists
        EXECUTE format('
            CREATE INDEX IF NOT EXISTS idx_red_packet_claims_packet_id 
            ON %I.red_packet_claims(red_packet_id)
        ', schema_record.schema_name);
        
        EXECUTE format('
            CREATE INDEX IF NOT EXISTS idx_red_packet_claims_member_id 
            ON %I.red_packet_claims(member_id)
        ', schema_record.schema_name);
        
        RAISE NOTICE 'Fixed tables and columns in schema: %', schema_record.schema_name;
    END LOOP;
END $$;
