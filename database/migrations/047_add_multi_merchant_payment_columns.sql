-- 047_add_multi_merchant_payment_columns.sql
-- Add original_amount, actual_amount, random_cents, and merchant_account_id to payment_records
-- Fixes "Failed to create payment record" errors in multi-merchant payment flow

DO $$ 
DECLARE 
    schema_record RECORD;
BEGIN 
    FOR schema_record IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP 
        -- Add original_amount
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS original_amount numeric(10,2)', schema_record.schema_name);
        
        -- Add actual_amount
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS actual_amount numeric(10,2)', schema_record.schema_name);
        
        -- Add random_cents
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS random_cents integer DEFAULT 0', schema_record.schema_name);
        
        -- Add merchant_account_id
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS merchant_account_id character varying(36)', schema_record.schema_name);
        
    END LOOP; 
END $$;
