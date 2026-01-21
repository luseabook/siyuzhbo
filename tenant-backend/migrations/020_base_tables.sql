-- 020: 基础表迁移
-- 为所有租户 schema 创建基础表（products, orders, members 等）

-- 创建一个函数来为指定 schema 创建基础表
CREATE OR REPLACE FUNCTION create_base_tables(schema_name TEXT) RETURNS VOID AS $
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 运营人员表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.operators (
            id VARCHAR(36) PRIMARY KEY,
            username VARCHAR(50) UNIQUE NOT NULL,
            password VARCHAR(255) NOT NULL,
            name VARCHAR(100),
            phone VARCHAR(20),
            email VARCHAR(100),
            avatar VARCHAR(500),
            role VARCHAR(20) DEFAULT ''operator'',
            status VARCHAR(20) DEFAULT ''active'',
            last_login_at TIMESTAMP,
            last_login_ip VARCHAR(50),
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);

    -- 商品分类表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.categories (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            parent_id VARCHAR(36),
            sort_order INT DEFAULT 0,
            icon VARCHAR(255),
            status VARCHAR(20) DEFAULT ''active'',
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);

    -- 品牌表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.brands (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            logo VARCHAR(500),
            description TEXT,
            sort_order INT DEFAULT 0,
            status VARCHAR(20) DEFAULT ''active'',
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);

    -- 商品表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.products (
            id VARCHAR(36) PRIMARY KEY,
            name VARCHAR(255) NOT NULL,
            category_id VARCHAR(36),
            brand_id VARCHAR(36),
            price DECIMAL(10,2) NOT NULL DEFAULT 0,
            original_price DECIMAL(10,2),
            cost_price DECIMAL(10,2),
            stock INT DEFAULT 0,
            locked_stock INT DEFAULT 0,
            sales INT DEFAULT 0,
            main_image VARCHAR(500),
            images TEXT[],
            description TEXT,
            content TEXT,
            status VARCHAR(20) DEFAULT ''draft'',
            sort_order INT DEFAULT 0,
            is_hot BOOLEAN DEFAULT false,
            is_new BOOLEAN DEFAULT false,
            is_recommend BOOLEAN DEFAULT false,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_products_category_id ON %I.products(category_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_products_brand_id ON %I.products(brand_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_products_status ON %I.products(status)', schema_name);

    -- 商品SKU表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.product_skus (
            id VARCHAR(36) PRIMARY KEY,
            product_id VARCHAR(36) NOT NULL,
            sku_code VARCHAR(100),
            specs JSONB,
            price DECIMAL(10,2) NOT NULL,
            stock INT DEFAULT 0,
            locked_stock INT DEFAULT 0,
            image VARCHAR(500),
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_product_skus_product_id ON %I.product_skus(product_id)', schema_name);

    -- 会员表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.members (
            id VARCHAR(36) PRIMARY KEY,
            phone VARCHAR(20) UNIQUE,
            nickname VARCHAR(100),
            avatar VARCHAR(500),
            gender VARCHAR(10),
            birthday DATE,
            level INT DEFAULT 1,
            points INT DEFAULT 0,
            balance DECIMAL(10,2) DEFAULT 0,
            status VARCHAR(20) DEFAULT ''active'',
            spread_uid VARCHAR(36),
            policy_id VARCHAR(36),
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_members_phone ON %I.members(phone)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON %I.members(spread_uid)', schema_name);

    -- 订单表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.orders (
            id VARCHAR(36) PRIMARY KEY,
            order_no VARCHAR(50) UNIQUE NOT NULL,
            user_id VARCHAR(36),
            member_id VARCHAR(36),
            total_amount DECIMAL(10,2) NOT NULL,
            pay_amount DECIMAL(10,2) NOT NULL,
            freight_amount DECIMAL(10,2) DEFAULT 0,
            discount_amount DECIMAL(10,2) DEFAULT 0,
            coupon_amount DECIMAL(10,2) DEFAULT 0,
            status VARCHAR(20) DEFAULT ''pending'',
            pay_status VARCHAR(20) DEFAULT ''unpaid'',
            ship_status VARCHAR(20) DEFAULT ''unshipped'',
            channel VARCHAR(20) DEFAULT ''wechat'',
            order_type VARCHAR(20) DEFAULT ''normal'',
            receiver_name VARCHAR(50),
            receiver_phone VARCHAR(20),
            receiver_address TEXT,
            remark TEXT,
            seller_remark TEXT,
            refund_amount DECIMAL(10,2) DEFAULT 0,
            paid_at TIMESTAMP,
            shipped_at TIMESTAMP,
            completed_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_orders_order_no ON %I.orders(order_no)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_orders_user_id ON %I.orders(user_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_orders_member_id ON %I.orders(member_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_orders_status ON %I.orders(status)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_orders_created_at ON %I.orders(created_at)', schema_name);

    -- 退款表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.refunds (
            id VARCHAR(36) PRIMARY KEY,
            refund_no VARCHAR(50) UNIQUE NOT NULL,
            order_id VARCHAR(36) NOT NULL,
            order_item_id VARCHAR(36),
            member_id VARCHAR(36),
            refund_type VARCHAR(20) NOT NULL DEFAULT ''refund_only'',
            refund_amount DECIMAL(10,2) NOT NULL,
            reason TEXT,
            status VARCHAR(20) DEFAULT ''pending'',
            images TEXT[],
            reject_reason TEXT,
            reviewed_by VARCHAR(36),
            reviewed_at TIMESTAMP,
            completed_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_refunds_order_id ON %I.refunds(order_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_refunds_status ON %I.refunds(status)', schema_name);

    -- 直播间表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.live_rooms (
            id VARCHAR(36) PRIMARY KEY,
            title VARCHAR(255) NOT NULL,
            cover_image VARCHAR(500),
            description TEXT,
            status VARCHAR(20) DEFAULT ''idle'',
            start_time TIMESTAMP,
            end_time TIMESTAMP,
            view_count INT DEFAULT 0,
            like_count INT DEFAULT 0,
            current_product_id VARCHAR(36),
            current_product_start_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);

    -- 推广员表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.promoters (
            id VARCHAR(36) PRIMARY KEY,
            member_id VARCHAR(36) NOT NULL,
            level INT DEFAULT 1,
            total_commission DECIMAL(10,2) DEFAULT 0,
            available_commission DECIMAL(10,2) DEFAULT 0,
            frozen_commission DECIMAL(10,2) DEFAULT 0,
            status VARCHAR(20) DEFAULT ''active'',
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_promoters_member_id ON %I.promoters(member_id)', schema_name);

    -- 佣金表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.commissions (
            id VARCHAR(36) PRIMARY KEY,
            promoter_id VARCHAR(36) NOT NULL,
            order_id VARCHAR(36) NOT NULL,
            order_item_id VARCHAR(36),
            amount DECIMAL(10,2) NOT NULL,
            level INT DEFAULT 1,
            status VARCHAR(20) DEFAULT ''pending'',
            freeze_until TIMESTAMP,
            frozen_at TIMESTAMP,
            settled_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON %I.commissions(promoter_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_commissions_order_id ON %I.commissions(order_id)', schema_name);

    RAISE NOTICE 'Base tables created for schema: %', schema_name;
END;
$ LANGUAGE plpgsql;

-- 为所有租户 schema 创建基础表
DO $
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM create_base_tables(schema_rec.schema_name);
    END LOOP;
END $;

-- 确保开发租户 schema 存在并创建表
DO $
BEGIN
    -- 创建开发租户 schema（如果不存在）
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'tenant_dev_tenant_001') THEN
        CREATE SCHEMA tenant_dev_tenant_001;
        RAISE NOTICE 'Created schema: tenant_dev_tenant_001';
    END IF;
    
    -- 为开发租户创建基础表
    PERFORM create_base_tables('tenant_dev_tenant_001');
END $;

-- 清理函数
DROP FUNCTION IF EXISTS create_base_tables(TEXT);

SELECT 'Base tables migration completed!' as result;
