-- ============================================================
-- Migration 052: 增值功能（砍价/预售/抽奖/电子面单/万能表单）
-- ============================================================

-- 砍价活动
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.bargain_activities (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    product_name VARCHAR(200),
    product_image VARCHAR(500),
    original_price DECIMAL(10,2) NOT NULL,
    min_price DECIMAL(10,2) NOT NULL,        -- 底价
    bargain_count INT DEFAULT 5,              -- 需砍次数
    per_bargain_min DECIMAL(10,2) DEFAULT 0.01,
    per_bargain_max DECIMAL(10,2) DEFAULT 5.00,
    stock INT DEFAULT 100,
    sold_count INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    status VARCHAR(20) DEFAULT 'draft',       -- draft/active/ended
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_bargain_status ON TENANT_SCHEMA_PLACEHOLDER.bargain_activities(status, start_time);

-- 砍价记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.bargain_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    current_price DECIMAL(10,2) NOT NULL,
    helpers_count INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'ongoing',     -- ongoing/success/expired
    order_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_bargain_records_user ON TENANT_SCHEMA_PLACEHOLDER.bargain_records(user_id, activity_id);

-- 预售活动
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.presale_activities (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    product_name VARCHAR(200),
    product_image VARCHAR(500),
    presale_price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2),
    deposit DECIMAL(10,2) DEFAULT 0,         -- 定金（0=全款预售）
    stock INT DEFAULT 100,
    sold_count INT DEFAULT 0,
    limit_per_user INT DEFAULT 1,
    status VARCHAR(20) DEFAULT 'draft',
    presale_start TIMESTAMP,
    presale_end TIMESTAMP,
    delivery_start TIMESTAMP,                 -- 预计发货时间
    delivery_end TIMESTAMP,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_presale_status ON TENANT_SCHEMA_PLACEHOLDER.presale_activities(status);

-- 抽奖活动
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.lottery_activities (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(20) DEFAULT 'wheel',        -- wheel/scratch/grid
    cost_type VARCHAR(20) DEFAULT 'points',  -- points/free
    cost_amount INT DEFAULT 0,
    daily_limit INT DEFAULT 3,
    prizes JSONB NOT NULL DEFAULT '[]',       -- [{name,image,probability,stock,type}]
    status VARCHAR(20) DEFAULT 'draft',
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 抽奖记录
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.lottery_records (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    activity_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    prize_name VARCHAR(200),
    prize_type VARCHAR(20),
    is_win BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lottery_records_user ON TENANT_SCHEMA_PLACEHOLDER.lottery_records(user_id, activity_id, created_at DESC);

-- 电子面单配置
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.waybill_configs (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    provider VARCHAR(30) NOT NULL,            -- kuaidi100/kdniao/cainiao
    app_key VARCHAR(200),
    app_secret VARCHAR(200),
    customer VARCHAR(200),
    is_enabled BOOLEAN DEFAULT false,
    is_primary BOOLEAN DEFAULT false,
    sender_name VARCHAR(50),
    sender_phone VARCHAR(20),
    sender_province VARCHAR(50),
    sender_city VARCHAR(50),
    sender_district VARCHAR(50),
    sender_address TEXT,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 万能表单模板
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.form_templates (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    schema_json JSONB NOT NULL DEFAULT '[]',  -- [{field,type,label,required,options}]
    status VARCHAR(20) DEFAULT 'active',
    submit_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);

-- 表单提交数据
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.form_submissions (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    template_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36),
    data JSONB NOT NULL DEFAULT '{}',
    status VARCHAR(20) DEFAULT 'pending',     -- pending/processed/archived
    created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_form_submissions_tpl ON TENANT_SCHEMA_PLACEHOLDER.form_submissions(template_id, created_at DESC);
