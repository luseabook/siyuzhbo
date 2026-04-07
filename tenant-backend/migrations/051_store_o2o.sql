-- ============================================================
-- Migration 051: 门店O2O体系
-- 门店管理、店员管理、核销记录
-- ============================================================

-- 门店表
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.stores (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    phone VARCHAR(20),
    province VARCHAR(50),
    city VARCHAR(50),
    district VARCHAR(50),
    address TEXT,
    latitude DECIMAL(10,6),
    longitude DECIMAL(10,6),
    business_hours VARCHAR(100),
    image VARCHAR(500),
    is_enabled BOOLEAN DEFAULT true,
    sort INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 店员表
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.store_clerks (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    store_id VARCHAR(36) NOT NULL REFERENCES TENANT_SCHEMA_PLACEHOLDER.stores(id),
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    role VARCHAR(20) DEFAULT 'clerk',    -- manager/clerk
    is_enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_clerks_store ON TENANT_SCHEMA_PLACEHOLDER.store_clerks(store_id);

-- 核销记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.verification_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    store_id VARCHAR(36) NOT NULL,
    clerk_id VARCHAR(36),
    order_id VARCHAR(36) NOT NULL,
    order_no VARCHAR(50),
    verify_code VARCHAR(20),
    user_id VARCHAR(36),
    amount DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'verified',  -- verified/cancelled
    remark TEXT,
    verified_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_verification_store ON TENANT_SCHEMA_PLACEHOLDER.verification_records(store_id, verified_at DESC);
CREATE INDEX IF NOT EXISTS idx_verification_order ON TENANT_SCHEMA_PLACEHOLDER.verification_records(order_id);
