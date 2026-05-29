-- 032: Add live room anchor binding field for mini program anchor display.

CREATE OR REPLACE FUNCTION add_live_room_anchor_id(schema_name TEXT)
RETURNS void AS $$
BEGIN
    EXECUTE format('
        ALTER TABLE %I.live_rooms
        ADD COLUMN IF NOT EXISTS anchor_id VARCHAR(36)
    ', schema_name);

    EXECUTE format('
        CREATE INDEX IF NOT EXISTS idx_live_rooms_anchor_id
        ON %I.live_rooms(anchor_id)
    ', schema_name);
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN
        SELECT schema_name FROM information_schema.schemata
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM add_live_room_anchor_id(schema_rec.schema_name);
    END LOOP;
END $$;

DROP FUNCTION IF EXISTS add_live_room_anchor_id(TEXT);
