-- 041_add_room_product_in_cart.sql
-- 为直播间商品添加 in_cart 字段，控制商品是否显示在小程序购物袋中

DO $$ 
DECLARE 
    schema_record RECORD;
BEGIN 
    FOR schema_record IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP 
        -- 添加 in_cart 字段，默认为 false（添加商品时不自动加入购物袋）
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS in_cart BOOLEAN DEFAULT false', schema_record.schema_name);
        
        -- 为已存在的商品设置 in_cart = true（兼容旧数据）
        EXECUTE format('UPDATE %I.room_products SET in_cart = true WHERE in_cart IS NULL', schema_record.schema_name);
    END LOOP; 
END $$;
