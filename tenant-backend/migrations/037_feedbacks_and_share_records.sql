-- Migration: Add feedbacks and share_records tables
-- Requirements: 29.2, 29.3, 29.4, 29.5, 29.6 (Feedback), 23.3, 23.4 (Share tracking)

-- Feedbacks table (意见反馈)
CREATE TABLE IF NOT EXISTS feedbacks (
    id VARCHAR(36) PRIMARY KEY,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    phone VARCHAR(20),
    type VARCHAR(20) NOT NULL DEFAULT 'suggestion',
    content TEXT NOT NULL,
    images JSONB DEFAULT '[]',
    contact VARCHAR(50),
    status VARCHAR(20) DEFAULT 'pending',
    reply_content TEXT,
    replied_by VARCHAR(100),
    replied_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Feedbacks indexes
CREATE INDEX IF NOT EXISTS idx_feedbacks_member_id ON feedbacks(member_id);
CREATE INDEX IF NOT EXISTS idx_feedbacks_type ON feedbacks(type);
CREATE INDEX IF NOT EXISTS idx_feedbacks_status ON feedbacks(status);
CREATE INDEX IF NOT EXISTS idx_feedbacks_created_at ON feedbacks(created_at DESC);

-- Share records table (分享记录)
CREATE TABLE IF NOT EXISTS share_records (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    share_type VARCHAR(20) NOT NULL DEFAULT 'product',
    target_id VARCHAR(36) NOT NULL,
    share_channel VARCHAR(20) NOT NULL DEFAULT 'friend',
    click_count INT DEFAULT 0,
    order_count INT DEFAULT 0,
    order_amount DECIMAL(12,2) DEFAULT 0,
    commission_amount DECIMAL(10,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Share records indexes
CREATE INDEX IF NOT EXISTS idx_share_records_promoter_id ON share_records(promoter_id);
CREATE INDEX IF NOT EXISTS idx_share_records_share_type ON share_records(share_type);
CREATE INDEX IF NOT EXISTS idx_share_records_target_id ON share_records(target_id);
CREATE INDEX IF NOT EXISTS idx_share_records_created_at ON share_records(created_at DESC);
