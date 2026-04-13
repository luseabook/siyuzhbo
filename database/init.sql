-- PostgreSQL 初始化脚本
-- 直播电商系统数据库

-- 创建扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ===================================
-- 租户相关表
-- ===================================

-- 租户表
CREATE TABLE IF NOT EXISTS tenants (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    domain VARCHAR(255) UNIQUE,
    status SMALLINT DEFAULT 1,
    config JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 租户用户表
CREATE TABLE IF NOT EXISTS tenant_users (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    username VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    phone VARCHAR(20),
    email VARCHAR(100),
    role VARCHAR(50) DEFAULT 'user',
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ===================================
-- 直播相关表
-- ===================================

-- 直播间表
CREATE TABLE IF NOT EXISTS rooms (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    title VARCHAR(255) NOT NULL,
    cover_image VARCHAR(500),
    anchor_id INTEGER,
    stream_key VARCHAR(100) UNIQUE,
    type SMALLINT DEFAULT 0,
    screen_style SMALLINT DEFAULT 1,
    status SMALLINT DEFAULT 0,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    notice TEXT,
    share_title VARCHAR(255),
    share_image VARCHAR(500),
    share_desc VARCHAR(500),
    viewer_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 直播回放表
CREATE TABLE IF NOT EXISTS playbacks (
    id SERIAL PRIMARY KEY,
    room_id INTEGER REFERENCES rooms(id),
    tenant_id INTEGER,
    title VARCHAR(255),
    video_url VARCHAR(500),
    cover_image VARCHAR(500),
    duration INTEGER DEFAULT 0,
    file_size BIGINT DEFAULT 0,
    status SMALLINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ===================================
-- 商品相关表
-- ===================================

-- 商品分类表
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    parent_id INTEGER DEFAULT 0,
    name VARCHAR(100) NOT NULL,
    icon VARCHAR(500),
    sort INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 商品表
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    category_id INTEGER REFERENCES categories(id),
    name VARCHAR(255) NOT NULL,
    subtitle VARCHAR(500),
    cover_image VARCHAR(500),
    images TEXT,
    price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2),
    stock INTEGER DEFAULT 0,
    sales INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    sort INTEGER DEFAULT 0,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 直播间商品关联表
CREATE TABLE IF NOT EXISTS room_products (
    id SERIAL PRIMARY KEY,
    room_id INTEGER REFERENCES rooms(id),
    product_id INTEGER REFERENCES products(id),
    product_type VARCHAR(20) DEFAULT 'internal',
    external_url VARCHAR(1000),
    external_title VARCHAR(255),
    external_image VARCHAR(500),
    external_price VARCHAR(64),
    sort INTEGER DEFAULT 0,
    is_featured SMALLINT DEFAULT 0,
    in_cart SMALLINT DEFAULT 0,
    is_sold_out SMALLINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ===================================
-- 订单相关表
-- ===================================

-- 订单表
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    user_id INTEGER,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    room_id INTEGER,
    total_amount DECIMAL(10,2) NOT NULL,
    pay_amount DECIMAL(10,2),
    freight_amount DECIMAL(10,2) DEFAULT 0,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    status SMALLINT DEFAULT 0,
    pay_type SMALLINT,
    pay_time TIMESTAMP,
    ship_time TIMESTAMP,
    receive_time TIMESTAMP,
    receiver_name VARCHAR(100),
    receiver_phone VARCHAR(20),
    receiver_address TEXT,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 订单商品表
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id),
    product_id INTEGER,
    product_name VARCHAR(255),
    product_image VARCHAR(500),
    price DECIMAL(10,2),
    quantity INTEGER DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ===================================
-- 流量配额表
-- ===================================

CREATE TABLE IF NOT EXISTS traffic_quotas (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) UNIQUE,
    total_quota BIGINT DEFAULT 0,
    used_quota BIGINT DEFAULT 0,
    alert_threshold DECIMAL(5,2) DEFAULT 0.8,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 流量消费记录表
CREATE TABLE IF NOT EXISTS traffic_records (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    room_id INTEGER,
    bytes_used BIGINT DEFAULT 0,
    record_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ===================================
-- 系统管理表
-- ===================================

-- 管理员表
CREATE TABLE IF NOT EXISTS admins (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    role VARCHAR(50) DEFAULT 'admin',
    status SMALLINT DEFAULT 1,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 插入默认管理员 (密码: admin123)
INSERT INTO admins (username, password, nickname, role) 
VALUES ('admin', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/X4.S3Ld3YpXqKqKqK', '超级管理员', 'super_admin')
ON CONFLICT (username) DO NOTHING;

-- 插入测试租户
INSERT INTO tenants (name, domain, status) 
VALUES ('测试租户', 'test.example.com', 1)
ON CONFLICT (domain) DO NOTHING;

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_rooms_tenant_id ON rooms(tenant_id);
CREATE INDEX IF NOT EXISTS idx_rooms_status ON rooms(status);
CREATE INDEX IF NOT EXISTS idx_products_tenant_id ON products(tenant_id);
CREATE INDEX IF NOT EXISTS idx_orders_tenant_id ON orders(tenant_id);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no);
