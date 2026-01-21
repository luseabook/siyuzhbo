-- Admin schema initialization
CREATE SCHEMA IF NOT EXISTS admin;

-- Admin users table
CREATE TABLE IF NOT EXISTS admin.users (
    id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100),
    phone VARCHAR(20),
    real_name VARCHAR(100),
    avatar VARCHAR(500),
    status VARCHAR(20) DEFAULT 'active',
    last_login_at TIMESTAMP,
    last_login_ip VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Roles table
CREATE TABLE IF NOT EXISTS admin.roles (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    permissions JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- User roles table
CREATE TABLE IF NOT EXISTS admin.user_roles (
    user_id VARCHAR(36) NOT NULL,
    role_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

-- Traffic pool table
CREATE TABLE IF NOT EXISTS admin.traffic_pool (
    id VARCHAR(36) PRIMARY KEY,
    total_traffic DECIMAL(12,2) DEFAULT 0,
    allocated_traffic DECIMAL(12,2) DEFAULT 0,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Traffic allocations table
CREATE TABLE IF NOT EXISTS admin.traffic_allocations (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    used DECIMAL(12,2) DEFAULT 0,
    allocated_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP
);

-- Traffic consumptions table
CREATE TABLE IF NOT EXISTS admin.traffic_consumptions (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    room_id VARCHAR(36) NOT NULL,
    amount DECIMAL(12,4) NOT NULL,
    duration INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Push URL logs table
CREATE TABLE IF NOT EXISTS admin.push_url_logs (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    room_id VARCHAR(36) NOT NULL,
    push_url TEXT NOT NULL,
    expire_time TIMESTAMP NOT NULL,
    used_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'generated',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Operation logs table
CREATE TABLE IF NOT EXISTS admin.operation_logs (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(100),
    resource_id VARCHAR(36),
    details JSONB,
    ip_address VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Login logs table
CREATE TABLE IF NOT EXISTS admin.login_logs (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36),
    username VARCHAR(50),
    ip_address VARCHAR(50),
    user_agent TEXT,
    success BOOLEAN,
    created_at TIMESTAMP DEFAULT NOW()
);

-- System configs table
CREATE TABLE IF NOT EXISTS admin.system_configs (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT,
    description TEXT,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Initialize traffic pool
INSERT INTO admin.traffic_pool (id, total_traffic, allocated_traffic)
VALUES ('main', 0, 0)
ON CONFLICT (id) DO NOTHING;
