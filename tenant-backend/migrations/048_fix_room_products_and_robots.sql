-- 048: 修复 room_products 缺失字段，并确保 robots/room_robots 表存在
-- 解决以下 500 错误：
--   1. GET /api/v1/operator/rooms/{id}/products          -> in_cart 等列缺失
--   2. GET /api/v1/operator/screen/{id}/robots           -> room_robots 表不存在

DO $$
DECLARE
    v_schema TEXT;
BEGIN
    FOR v_schema IN
        SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- ====================================================
        -- 1. 确保 robots 表存在（机器人主表）
        -- ====================================================
        EXECUTE format($sql$
            CREATE TABLE IF NOT EXISTS %I.robots (
                id          VARCHAR(36) PRIMARY KEY,
                nickname    VARCHAR(100) NOT NULL,
                avatar      VARCHAR(500),
                gender      INT DEFAULT 1,
                content     JSONB DEFAULT '[]',
                created_at  TIMESTAMP DEFAULT NOW(),
                updated_at  TIMESTAMP DEFAULT NOW()
            )
        $sql$, v_schema);

        -- ====================================================
        -- 2. 确保 room_robots 表存在（直播间机器人关联表）
        -- ====================================================
        EXECUTE format($sql$
            CREATE TABLE IF NOT EXISTS %I.room_robots (
                id            VARCHAR(36) PRIMARY KEY,
                room_id       VARCHAR(36) NOT NULL,
                robot_id      VARCHAR(36) NOT NULL,
                content       JSONB,
                auto_send     BOOLEAN DEFAULT FALSE,
                send_interval INT DEFAULT 30,
                is_active     BOOLEAN DEFAULT FALSE,
                updated_at    TIMESTAMP DEFAULT NOW(),
                created_at    TIMESTAMP DEFAULT NOW(),
                UNIQUE(room_id, robot_id)
            )
        $sql$, v_schema);

        -- 补全 room_robots 可能缺少的列（兼容旧数据库）
        EXECUTE format('ALTER TABLE %I.room_robots ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT FALSE', v_schema);
        EXECUTE format('ALTER TABLE %I.room_robots ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW()', v_schema);

        -- ====================================================
        -- 3. room_products 表：补全代码依赖但迁移中缺失的列
        -- ====================================================

        -- 3.1 is_online：商品是否上架显示
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS is_online BOOLEAN DEFAULT TRUE', v_schema);

        -- 3.2 is_explaining：是否正在讲解
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS is_explaining BOOLEAN DEFAULT FALSE', v_schema);

        -- 3.3 sales_count：销售数量
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS sales_count INT DEFAULT 0', v_schema);

        -- 3.4 in_cart：是否已加入购物袋 ← 这是导致 /rooms/{id}/products 500 的根本原因
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS in_cart BOOLEAN DEFAULT FALSE', v_schema);

        -- 3.5 live_price：直播特价
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS live_price DECIMAL(10,2)', v_schema);

        -- 3.6 is_sold_out：是否已售罄
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS is_sold_out BOOLEAN DEFAULT FALSE', v_schema);

        -- 3.7 sort：代码 Create/ListByRoom 用的是 sort 字段（014建表时用的是 sort_order，两者均保留）
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS sort INT DEFAULT 0', v_schema);

        -- 3.8 updated_at
        EXECUTE format('ALTER TABLE %I.room_products ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW()', v_schema);

        -- ====================================================
        -- 4. room_comments：确保中控台消息字段存在
        -- ====================================================
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS nickname VARCHAR(100)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS avatar VARCHAR(500)', v_schema);
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN DEFAULT FALSE', v_schema);

        RAISE NOTICE '048: Fixed tables in schema: %', v_schema;
    END LOOP;
END $$;
