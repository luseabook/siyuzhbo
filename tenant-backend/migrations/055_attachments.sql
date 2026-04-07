-- ============================================================
-- Migration 055: 附件管理系统
-- ============================================================

-- 附件分类
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachment_categories (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id VARCHAR(36),
    sort INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 附件
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachments (
    id VARCHAR(36) NOT NULL PRIMARY KEY,
    category_id VARCHAR(36),
    name VARCHAR(200) NOT NULL,
    url TEXT NOT NULL,
    file_type VARCHAR(20) NOT NULL,
    file_size BIGINT DEFAULT 0,
    mime_type VARCHAR(100) DEFAULT '',
    width INT DEFAULT 0,
    height INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_attachments_category ON TENANT_SCHEMA_PLACEHOLDER.attachments(category_id);
CREATE INDEX IF NOT EXISTS idx_attachments_type ON TENANT_SCHEMA_PLACEHOLDER.attachments(file_type);
CREATE INDEX IF NOT EXISTS idx_attachments_created ON TENANT_SCHEMA_PLACEHOLDER.attachments(created_at DESC);
