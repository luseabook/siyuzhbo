-- 综合迁移脚本
-- 为所有租户 schema 执行新增表的迁移

-- 创建一个函数来为指定 schema 执行迁移
CREATE OR REPLACE FUNCTION migrate_tenant_schema(schema_name TEXT) RETURNS VOID AS $$
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 011: 订单明细表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.order_items (
            id VARCHAR(36) PRIMARY KEY,
            order_id VARCHAR(36) NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            sku_id VARCHAR(36),
            product_name VARCHAR(255) NOT NULL,
            product_image VARCHAR(500),
            sku_specs JSONB,
            price DECIMAL(10,2) NOT NULL,
            quantity INT NOT NULL DEFAULT 1,
            total_amount DECIMAL(10,2) NOT NULL,
            refund_status VARCHAR(20) DEFAULT ''none'',
            refund_amount DECIMAL(10,2) DEFAULT 0,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON %I.order_items(order_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON %I.order_items(product_id)', schema_name);
    
    -- 011: 支付流水表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.payment_logs (
            id VARCHAR(36) PRIMARY KEY,
            order_id VARCHAR(36) NOT NULL,
            order_no VARCHAR(50) NOT NULL,
            transaction_no VARCHAR(100),
            pay_channel VARCHAR(20) NOT NULL,
            pay_type VARCHAR(20) NOT NULL,
            amount DECIMAL(10,2) NOT NULL,
            original_amount DECIMAL(10,2),
            actual_amount DECIMAL(10,2),
            random_cents INTEGER DEFAULT 0,
            status VARCHAR(20) NOT NULL DEFAULT ''pending'',
            raw_data JSONB,
            remark TEXT,
            paid_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_payment_logs_order_id ON %I.payment_logs(order_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_payment_logs_order_no ON %I.payment_logs(order_no)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_payment_logs_transaction_no ON %I.payment_logs(transaction_no)', schema_name);
    
    -- 011: 库存变动日志表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.stock_logs (
            id VARCHAR(36) PRIMARY KEY,
            product_id VARCHAR(36) NOT NULL,
            sku_id VARCHAR(36),
            type VARCHAR(20) NOT NULL,
            quantity INT NOT NULL,
            before_stock INT NOT NULL,
            after_stock INT NOT NULL,
            related_order_id VARCHAR(36),
            remark TEXT,
            operator_id VARCHAR(36),
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_stock_logs_product_id ON %I.stock_logs(product_id)', schema_name);

    -- 007: 购物车表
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
        )', schema_name);

    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON %I.cart_items(user_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON %I.cart_items(product_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_cart_items_user_product_sku ON %I.cart_items(user_id, product_id, sku_id)', schema_name);
    EXECUTE format('GRANT USAGE ON SCHEMA %I TO live_user', schema_name);
    EXECUTE format('ALTER TABLE %I.cart_items OWNER TO live_user', schema_name);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %I.cart_items TO live_user', schema_name);
    
    -- 012: 库存锁定表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.stock_locks (
            id VARCHAR(36) PRIMARY KEY,
            product_id VARCHAR(36) NOT NULL,
            sku_id VARCHAR(36),
            order_id VARCHAR(36),
            member_id VARCHAR(36) NOT NULL,
            quantity INT NOT NULL,
            status VARCHAR(20) NOT NULL DEFAULT ''locked'',
            lock_reason VARCHAR(20) NOT NULL DEFAULT ''order'',
            expire_at TIMESTAMP NOT NULL,
            confirmed_at TIMESTAMP,
            released_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_stock_locks_product_id ON %I.stock_locks(product_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_stock_locks_order_id ON %I.stock_locks(order_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_stock_locks_expire_at ON %I.stock_locks(expire_at)', schema_name);
    
    -- 012: 给商品表添加锁定库存字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.products ADD COLUMN IF NOT EXISTS locked_stock INT DEFAULT 0', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    BEGIN
        EXECUTE format('ALTER TABLE %I.product_skus ADD COLUMN IF NOT EXISTS locked_stock INT DEFAULT 0', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    -- 013: 佣金配置表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.commission_configs (
            id VARCHAR(36) PRIMARY KEY,
            freeze_days INT NOT NULL DEFAULT 7,
            min_withdraw_amount DECIMAL(10,2) NOT NULL DEFAULT 10.00,
            withdraw_fee_rate DECIMAL(5,4) DEFAULT 0,
            auto_settle_enabled BOOLEAN DEFAULT true,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 013: 佣金回滚记录表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.commission_rollbacks (
            id VARCHAR(36) PRIMARY KEY,
            commission_id VARCHAR(36) NOT NULL,
            order_id VARCHAR(36) NOT NULL,
            refund_id VARCHAR(36),
            rollback_amount DECIMAL(10,2) NOT NULL,
            reason TEXT,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 013: 给佣金表添加冻结字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.commissions ADD COLUMN IF NOT EXISTS freeze_until TIMESTAMP', schema_name);
        EXECUTE format('ALTER TABLE %I.commissions ADD COLUMN IF NOT EXISTS frozen_at TIMESTAMP', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    -- 014: 直播间商品关联表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.room_products (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            sort_order INT DEFAULT 0,
            is_featured BOOLEAN DEFAULT false,
            explain_count INT DEFAULT 0,
            click_count INT DEFAULT 0,
            order_count INT DEFAULT 0,
            created_at TIMESTAMP DEFAULT NOW(),
            UNIQUE(room_id, product_id)
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_room_products_room_id ON %I.room_products(room_id)', schema_name);
    
    -- 014: 给直播间表添加正在讲解商品字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.live_rooms ADD COLUMN IF NOT EXISTS current_product_id VARCHAR(36)', schema_name);
        EXECUTE format('ALTER TABLE %I.live_rooms ADD COLUMN IF NOT EXISTS current_product_start_at TIMESTAMP', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    -- 014: 商品讲解记录表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.product_explain_logs (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            start_time INT NOT NULL,
            end_time INT,
            duration INT,
            click_count INT DEFAULT 0,
            order_count INT DEFAULT 0,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_product_explain_logs_room_id ON %I.product_explain_logs(room_id)', schema_name);
    
    -- 014: 直播间实时统计表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.room_realtime_stats (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL UNIQUE,
            online_count INT DEFAULT 0,
            total_viewers INT DEFAULT 0,
            like_count INT DEFAULT 0,
            comment_count INT DEFAULT 0,
            share_count INT DEFAULT 0,
            order_count INT DEFAULT 0,
            order_amount DECIMAL(12,2) DEFAULT 0,
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 015: 直播间消息表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.room_messages (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL,
            member_id VARCHAR(36),
            nickname VARCHAR(100),
            avatar VARCHAR(500),
            msg_type VARCHAR(20) NOT NULL DEFAULT ''text'',
            content TEXT,
            extra JSONB,
            is_top BOOLEAN DEFAULT false,
            is_hidden BOOLEAN DEFAULT false,
            time_offset INT,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_room_messages_room_id ON %I.room_messages(room_id)', schema_name);
    
    -- 015: 礼物表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.gifts (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(50) NOT NULL,
            icon VARCHAR(500) NOT NULL,
            price DECIMAL(10,2) NOT NULL,
            animation VARCHAR(500),
            sort_order INT DEFAULT 0,
            status VARCHAR(20) DEFAULT ''active'',
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 015: 礼物记录表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.gift_logs (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL,
            member_id VARCHAR(36) NOT NULL,
            gift_id VARCHAR(36) NOT NULL,
            quantity INT NOT NULL DEFAULT 1,
            total_price DECIMAL(10,2) NOT NULL,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 015: 敏感词表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.room_filter_words (
            id VARCHAR(36) PRIMARY KEY,
            word VARCHAR(100) NOT NULL UNIQUE,
            replace_with VARCHAR(100) DEFAULT ''***'',
            is_block BOOLEAN DEFAULT false,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 015: 直播间观众表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.room_viewers (
            id VARCHAR(36) PRIMARY KEY,
            room_id VARCHAR(36) NOT NULL,
            member_id VARCHAR(36) NOT NULL,
            nickname VARCHAR(100),
            avatar VARCHAR(500),
            enter_at TIMESTAMP NOT NULL DEFAULT NOW(),
            leave_at TIMESTAMP,
            watch_duration INT DEFAULT 0,
            is_online BOOLEAN DEFAULT true,
            UNIQUE(room_id, member_id)
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_room_viewers_room_id ON %I.room_viewers(room_id)', schema_name);
    
    -- 016: 秒杀活动表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.seckill_activities (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            start_time TIMESTAMP NOT NULL,
            end_time TIMESTAMP NOT NULL,
            status VARCHAR(20) DEFAULT ''pending'',
            sort_order INT DEFAULT 0,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 016: 秒杀商品表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.seckill_products (
            id VARCHAR(36) PRIMARY KEY,
            activity_id VARCHAR(36) NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            sku_id VARCHAR(36),
            seckill_price DECIMAL(10,2) NOT NULL,
            original_price DECIMAL(10,2) NOT NULL,
            stock INT NOT NULL,
            sold INT DEFAULT 0,
            limit_per_user INT DEFAULT 1,
            sort_order INT DEFAULT 0,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON %I.seckill_products(activity_id)', schema_name);
    
    -- 016: 秒杀订单记录表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.seckill_orders (
            id VARCHAR(36) PRIMARY KEY,
            activity_id VARCHAR(36) NOT NULL,
            seckill_product_id VARCHAR(36) NOT NULL,
            member_id VARCHAR(36) NOT NULL,
            order_id VARCHAR(36) NOT NULL,
            quantity INT NOT NULL,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 016: 拼团活动表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.groupon_activities (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            sku_id VARCHAR(36),
            groupon_price DECIMAL(10,2) NOT NULL,
            original_price DECIMAL(10,2) NOT NULL,
            group_size INT NOT NULL DEFAULT 2,
            time_limit INT NOT NULL DEFAULT 24,
            stock INT NOT NULL,
            sold INT DEFAULT 0,
            limit_per_user INT DEFAULT 1,
            start_time TIMESTAMP NOT NULL,
            end_time TIMESTAMP NOT NULL,
            status VARCHAR(20) DEFAULT ''pending'',
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 016: 拼团表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.groupon_groups (
            id VARCHAR(36) PRIMARY KEY,
            activity_id VARCHAR(36) NOT NULL,
            leader_id VARCHAR(36) NOT NULL,
            current_count INT DEFAULT 1,
            target_count INT NOT NULL,
            status VARCHAR(20) DEFAULT ''pending'',
            expire_at TIMESTAMP NOT NULL,
            success_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON %I.groupon_groups(activity_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_groupon_groups_status ON %I.groupon_groups(status)', schema_name);
    
    -- 016: 拼团成员表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.groupon_members (
            id VARCHAR(36) PRIMARY KEY,
            group_id VARCHAR(36) NOT NULL,
            member_id VARCHAR(36) NOT NULL,
            order_id VARCHAR(36) NOT NULL,
            is_leader BOOLEAN DEFAULT false,
            joined_at TIMESTAMP DEFAULT NOW(),
            UNIQUE(group_id, member_id)
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_groupon_members_group_id ON %I.groupon_members(group_id)', schema_name);
    
    -- 插入默认佣金配置
    EXECUTE format('
        INSERT INTO %I.commission_configs (id, freeze_days, min_withdraw_amount, withdraw_fee_rate, auto_settle_enabled)
        VALUES (''default'', 7, 10.00, 0, true)
        ON CONFLICT (id) DO NOTHING
    ', schema_name);
    
    -- 017: 分佣政策表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.commission_policies (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(64) NOT NULL,
            description TEXT,
            level1_rate DECIMAL(5,2) DEFAULT 0,
            level2_rate DECIMAL(5,2) DEFAULT 0,
            team_rate DECIMAL(5,2) DEFAULT 0,
            director_rate DECIMAL(5,2) DEFAULT 0,
            is_default BOOLEAN DEFAULT FALSE,
            status INT DEFAULT 1,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_commission_policies_is_default ON %I.commission_policies(is_default)', schema_name);
    
    -- 017: 换绑日志表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.spread_rebind_logs (
            id VARCHAR(36) PRIMARY KEY,
            operation_type VARCHAR(32) NOT NULL,
            operator_id VARCHAR(36) NOT NULL,
            operator_name VARCHAR(64),
            target_ids TEXT[],
            old_value VARCHAR(64),
            new_value VARCHAR(64),
            affected_count INT DEFAULT 0,
            remark TEXT,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rebind_logs_created_at ON %I.spread_rebind_logs(created_at DESC)', schema_name);
    
    -- 017: Members表添加policy_id字段
    BEGIN
        EXECUTE format('ALTER TABLE %I.members ADD COLUMN IF NOT EXISTS policy_id VARCHAR(36)', schema_name);
    EXCEPTION WHEN undefined_table THEN
        NULL;
    END;
    
    -- 018: 财务提现表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.finance_withdraws (
            id VARCHAR(36) PRIMARY KEY,
            promoter_id VARCHAR(36) NOT NULL,
            amount DECIMAL(10,2) NOT NULL,
            status VARCHAR(20) NOT NULL DEFAULT ''pending'',
            remark TEXT,
            reject_reason TEXT,
            payment_proof TEXT,
            reviewed_by VARCHAR(36),
            reviewed_at TIMESTAMP,
            paid_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_finance_withdraws_promoter_id ON %I.finance_withdraws(promoter_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_finance_withdraws_status ON %I.finance_withdraws(status)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_finance_withdraws_created_at ON %I.finance_withdraws(created_at DESC)', schema_name);

    -- 041: 商品独立分佣策略表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.product_commission_policy (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            tenant_id UUID NOT NULL,
            product_id VARCHAR(36) NOT NULL,
            enabled BOOLEAN DEFAULT false,
            first_rate DECIMAL(5,2) DEFAULT 0 CHECK (first_rate >= 0 AND first_rate <= 100),
            second_rate DECIMAL(5,2) DEFAULT 0 CHECK (second_rate >= 0 AND second_rate <= 100),
            created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
            updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
            CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id)
        )', schema_name);

    EXECUTE format('ALTER TABLE %I.product_commission_policy ALTER COLUMN product_id TYPE VARCHAR(36) USING product_id::text', schema_name);
    EXECUTE format('CREATE UNIQUE INDEX IF NOT EXISTS uk_product_commission_product ON %I.product_commission_policy(tenant_id, product_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_pcp_tenant_id ON %I.product_commission_policy(tenant_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_pcp_product_id ON %I.product_commission_policy(product_id)', schema_name);
    EXECUTE format('GRANT USAGE ON SCHEMA %I TO live_user', schema_name);
    EXECUTE format('ALTER TABLE %I.product_commission_policy OWNER TO live_user', schema_name);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %I.product_commission_policy TO live_user', schema_name);
    
    RAISE NOTICE 'Migration completed for schema: %', schema_name;
END;
$$ LANGUAGE plpgsql;

-- 为所有租户 schema 执行迁移
DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM migrate_tenant_schema(schema_rec.schema_name);
    END LOOP;
END $$;

-- 清理函数
DROP FUNCTION IF EXISTS migrate_tenant_schema(TEXT);

SELECT 'Migration completed successfully!' as result;
