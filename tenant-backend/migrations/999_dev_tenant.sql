-- 开发环境租户初始化脚本
-- 创建开发租户

-- 1. 在public.tenants表中插入开发租户
INSERT INTO public.tenants (id, name, contact_name, contact_phone, email, status, secret_key, created_at, updated_at)
VALUES ('dev-tenant-001', '开发测试租户', '开发者', '13800138000', 'dev@test.com', 'active', 'dev-secret-key-001', NOW(), NOW())
ON CONFLICT (id) DO UPDATE SET status = 'active', updated_at = NOW();

-- 2. 插入租户配置
INSERT INTO public.tenant_configs (tenant_id, traffic_quota, used_traffic, max_rooms, max_products, max_members, config, updated_at)
VALUES ('dev-tenant-001', 1000.00, 0, 100, 10000, 1000000, '{"features": ["live", "distribution", "marketing"]}', NOW())
ON CONFLICT (tenant_id) DO UPDATE SET updated_at = NOW();

-- 3. 创建租户schema
CREATE SCHEMA IF NOT EXISTS tenant_dev_tenant_001;

-- 4. 在租户schema中创建必要的表
SET search_path TO tenant_dev_tenant_001;

-- 运营人员表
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

-- 商品分类表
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
    sales INT DEFAULT 0,
    main_image VARCHAR(500),
    images TEXT,
    description TEXT,
    content TEXT,
    status VARCHAR(20) DEFAULT 'draft',
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 商品SKU表
CREATE TABLE IF NOT EXISTS product_skus (
    id VARCHAR(36) PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    sku_code VARCHAR(100),
    specs JSONB,
    price DECIMAL(10,2) NOT NULL,
    stock INT DEFAULT 0,
    image VARCHAR(500),
    created_at TIMESTAMP DEFAULT NOW()
);

-- 会员表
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
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 订单表
CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(36) PRIMARY KEY,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    member_id VARCHAR(36),
    total_amount DECIMAL(10,2) NOT NULL,
    pay_amount DECIMAL(10,2) NOT NULL,
    freight_amount DECIMAL(10,2) DEFAULT 0,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',
    pay_status VARCHAR(20) DEFAULT 'unpaid',
    ship_status VARCHAR(20) DEFAULT 'unshipped',
    receiver_name VARCHAR(50),
    receiver_phone VARCHAR(20),
    receiver_address TEXT,
    remark TEXT,
    paid_at TIMESTAMP,
    shipped_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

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
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 主播表
CREATE TABLE IF NOT EXISTS anchors (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    avatar VARCHAR(500),
    description TEXT,
    status VARCHAR(20) DEFAULT 'active',
    total_live_count INT DEFAULT 0,
    total_live_duration INT DEFAULT 0,
    total_sales DECIMAL(12,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 重置search_path
RESET search_path;
