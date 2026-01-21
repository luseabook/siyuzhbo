-- 开发租户初始化脚本
-- 创建 tenant_dev_tenant_001 schema 和所有必要的表

-- 1. 创建 schema
CREATE SCHEMA IF NOT EXISTS tenant_dev_tenant_001;

-- 2. 设置 search_path
SET search_path TO tenant_dev_tenant_001, public;

-- 3. 创建运营人员表
CREATE TABLE IF NOT EXISTS operators (
    id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    avatar VARCHAR(500),
    role VARCHAR(20) DEFAULT 'operator',
    status VARCHAR(20) DEFAULT 'active',
    last_login_at TIMESTAMP,
    last_login_ip VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认管理员 (密码: admin123)
INSERT INTO operators (id, username, password, name, role, status)
VALUES ('1', 'admin', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MqrqQlLBgXGlmPzPdZGpQz6VeqKhJ2W', '管理员', 'admin', 'active')
ON CONFLICT (id) DO NOTHING;

-- 4. 创建商品分类表
CREATE TABLE IF NOT EXISTS categories (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id VARCHAR(36),
    sort_order INT DEFAULT 0,
    icon VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认分类
INSERT INTO categories (id, name, parent_id, sort_order, status) 
VALUES ('1', '默认分类', NULL, 0, 'active')
ON CONFLICT (id) DO NOTHING;

-- 5. 创建品牌表
CREATE TABLE IF NOT EXISTS brands (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    logo VARCHAR(500),
    description TEXT,
    sort_order INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 6. 创建商品表
CREATE TABLE IF NOT EXISTS products (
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
    status VARCHAR(20) DEFAULT 'draft',
    sort_order INT DEFAULT 0,
    is_hot BOOLEAN DEFAULT false,
    is_new BOOLEAN DEFAULT false,
    is_recommend BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_category_id ON products(category_id);
CREATE INDEX IF NOT EXISTS idx_products_brand_id ON products(brand_id);
CREATE INDEX IF NOT EXISTS idx_products_status ON products(status);

-- 7. 创建商品SKU表
CREATE TABLE IF NOT EXISTS product_skus (
    id VARCHAR(36) PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    sku_code VARCHAR(100),
    specs JSONB,
    price DECIMAL(10,2) NOT NULL,
    stock INT DEFAULT 0,
    locked_stock INT DEFAULT 0,
    image VARCHAR(500),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_skus_product_id ON product_skus(product_id);

-- 8. 创建会员表
CREATE TABLE IF NOT EXISTS members (
    id VARCHAR(36) PRIMARY KEY,
    phone VARCHAR(20) UNIQUE,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    gender VARCHAR(10),
    birthday DATE,
    level INT DEFAULT 1,
    points INT DEFAULT 0,
    balance DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    spread_uid VARCHAR(36),
    policy_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_members_phone ON members(phone);
CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON members(spread_uid);

-- 9. 创建订单表
CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(36) PRIMARY KEY,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    user_id VARCHAR(36),
    member_id VARCHAR(36),
    total_amount DECIMAL(10,2) NOT NULL,
    pay_amount DECIMAL(10,2) NOT NULL,
    freight_amount DECIMAL(10,2) DEFAULT 0,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    coupon_amount DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',
    pay_status VARCHAR(20) DEFAULT 'unpaid',
    ship_status VARCHAR(20) DEFAULT 'unshipped',
    channel VARCHAR(20) DEFAULT 'wechat',
    order_type VARCHAR(20) DEFAULT 'normal',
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
);

CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_member_id ON orders(member_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);

-- 10. 创建订单明细表
CREATE TABLE IF NOT EXISTS order_items (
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
    refund_status VARCHAR(20) DEFAULT 'none',
    refund_amount DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);

-- 11. 创建退款表
CREATE TABLE IF NOT EXISTS refunds (
    id VARCHAR(36) PRIMARY KEY,
    refund_no VARCHAR(50) UNIQUE NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    order_item_id VARCHAR(36),
    member_id VARCHAR(36),
    refund_type VARCHAR(20) NOT NULL DEFAULT 'refund_only',
    refund_amount DECIMAL(10,2) NOT NULL,
    reason TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    images TEXT[],
    reject_reason TEXT,
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refunds_order_id ON refunds(order_id);
CREATE INDEX IF NOT EXISTS idx_refunds_status ON refunds(status);

-- 12. 创建直播间表
CREATE TABLE IF NOT EXISTS live_rooms (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    cover_image VARCHAR(500),
    description TEXT,
    status VARCHAR(20) DEFAULT 'idle',
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    view_count INT DEFAULT 0,
    like_count INT DEFAULT 0,
    current_product_id VARCHAR(36),
    current_product_start_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 13. 创建推广员表
CREATE TABLE IF NOT EXISTS promoters (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    level INT DEFAULT 1,
    total_commission DECIMAL(10,2) DEFAULT 0,
    available_commission DECIMAL(10,2) DEFAULT 0,
    frozen_commission DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_promoters_member_id ON promoters(member_id);

-- 14. 创建佣金表
CREATE TABLE IF NOT EXISTS commissions (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    order_id VARCHAR(36) NOT NULL,
    order_item_id VARCHAR(36),
    amount DECIMAL(10,2) NOT NULL,
    level INT DEFAULT 1,
    status VARCHAR(20) DEFAULT 'pending',
    freeze_until TIMESTAMP,
    frozen_at TIMESTAMP,
    settled_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON commissions(promoter_id);
CREATE INDEX IF NOT EXISTS idx_commissions_order_id ON commissions(order_id);

-- 重置 search_path
RESET search_path;

-- 完成
SELECT 'Development tenant initialized successfully!' as result;
