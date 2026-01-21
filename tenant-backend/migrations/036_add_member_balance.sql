-- 036: Add balance column to members table
-- This migration adds the balance column if it doesn't exist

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
        -- Add balance column if not exists
        EXECUTE format('
            ALTER TABLE %I.members 
            ADD COLUMN IF NOT EXISTS balance DECIMAL(10,2) DEFAULT 0
        ', schema_record.schema_name);
        
        RAISE NOTICE 'Added balance column to %.members', schema_record.schema_name;
    END LOOP;
END $$;
