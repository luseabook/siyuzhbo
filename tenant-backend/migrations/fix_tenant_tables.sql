-- 修复租户 schema 缺失的表
-- 租户 Schema: tenant_69947e17bf10cf53de12a6082a1fe610

-- 设置 search_path
SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610, public;

-- 商品分类表
CREATE TABLE IF NOT EXISTS categories (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id VARCHAR(36),
    sort INT DEFAULT 0,
    icon VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 品牌表
CREATE TABLE IF NOT EXISTS brands (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    logo VARCHAR(500),
    description TEXT,
    sort INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 商品表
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
    image VARCHAR(500),
    images TEXT[],
    description TEXT,
    content TEXT,
    status VARCHAR(20) DEFAULT 'draft',
    sort INT DEFAULT 0,
    is_hot BOOLEAN DEFAULT false,
    is_new BOOLEAN DEFAULT false,
    is_best BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_category_id ON products(category_id);
CREATE INDEX IF NOT EXISTS idx_products_brand_id ON products(brand_id);
CREATE INDEX IF NOT EXISTS idx_products_status ON products(status);

-- 商品SKU表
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

-- 会员表
CREATE TABLE IF NOT EXISTS members (
    id VARCHAR(36) PRIMARY KEY,
    openid VARCHAR(100) UNIQUE,
    unionid VARCHAR(100),
    phone VARCHAR(20),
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
CREATE INDEX IF NOT EXISTS idx_members_openid ON members(openid);
CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON members(spread_uid);

-- 订单表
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
    is_deleted BOOLEAN DEFAULT false,
    deleted_at TIMESTAMP,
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

-- 订单商品表
CREATE TABLE IF NOT EXISTS order_items (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    product_name VARCHAR(255),
    product_image VARCHAR(500),
    sku_specs JSONB,
    price DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    total_amount DECIMAL(10,2) NOT NULL,
    refund_status VARCHAR(20) DEFAULT 'none',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);

-- 退款表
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

-- 购物车表
CREATE TABLE IF NOT EXISTS carts (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    sku_id VARCHAR(36),
    quantity INT NOT NULL DEFAULT 1,
    selected BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_carts_member_id ON carts(member_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_carts_member_product_sku ON carts(member_id, product_id, COALESCE(sku_id, ''));

-- 收货地址表
CREATE TABLE IF NOT EXISTS addresses (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    name VARCHAR(50) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    province VARCHAR(50),
    city VARCHAR(50),
    district VARCHAR(50),
    detail TEXT NOT NULL,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_addresses_member_id ON addresses(member_id);

-- 收藏表
CREATE TABLE IF NOT EXISTS collections (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_collections_member_id ON collections(member_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_collections_member_product ON collections(member_id, product_id);

-- 优惠券表
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    value DECIMAL(10,2) NOT NULL,
    min_amount DECIMAL(10,2) DEFAULT 0,
    total_count INT DEFAULT 0,
    used_count INT DEFAULT 0,
    per_limit INT DEFAULT 1,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 用户优惠券表
CREATE TABLE IF NOT EXISTS member_coupons (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL,
    status VARCHAR(20) DEFAULT 'unused',
    used_at TIMESTAMP,
    order_id VARCHAR(36),
    expire_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_member_coupons_member_id ON member_coupons(member_id);
CREATE INDEX IF NOT EXISTS idx_member_coupons_coupon_id ON member_coupons(coupon_id);

-- 直播间表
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
    stream_url VARCHAR(500),
    playback_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 直播间商品表
CREATE TABLE IF NOT EXISTS room_products (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    sort INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',
    is_explaining BOOLEAN DEFAULT false,
    explain_start_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_room_products_room_id ON room_products(room_id);

-- 推广员表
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

-- 佣金表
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

-- 商品评价表
CREATE TABLE IF NOT EXISTS reviews (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    order_item_id VARCHAR(36),
    product_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    rating INT NOT NULL DEFAULT 5,
    content TEXT,
    images TEXT[],
    is_anonymous BOOLEAN DEFAULT false,
    reply TEXT,
    replied_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reviews_product_id ON reviews(product_id);
CREATE INDEX IF NOT EXISTS idx_reviews_member_id ON reviews(member_id);

SELECT '租户表创建完成!' as result;
