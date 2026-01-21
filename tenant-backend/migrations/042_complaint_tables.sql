-- Migration: 042_complaint_tables.sql
-- Description: 微信客诉管理系统数据库表
-- Requirements: 13.1, 13.2, 13.3 (操作日志审计)

-- ============================================
-- 1. complaints 投诉主表
-- ============================================
CREATE TABLE IF NOT EXISTS complaints (
    id VARCHAR(36) PRIMARY KEY,
    complaint_id VARCHAR(64) NOT NULL UNIQUE,           -- 微信投诉单号
    complaint_time TIMESTAMP NOT NULL,                   -- 投诉时间
    complaint_detail TEXT,                               -- 投诉内容
    complaint_state VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- 状态: PENDING/PROCESSING/PROCESSED
    payer_phone VARCHAR(20),                             -- 用户电话(掩码)
    payer_openid VARCHAR(64),                            -- 用户OpenID
    problem_description VARCHAR(255),                    -- 投诉类型描述
    complainted_mchid VARCHAR(32),                       -- 被诉商户号
    
    -- 分配信息
    assigned_operator_id VARCHAR(36),                    -- 分配的操作员ID
    assigned_operator_name VARCHAR(100),                 -- 分配的操作员名称
    assigned_at TIMESTAMP,                               -- 分配时间
    
    -- SLA信息
    first_response_at TIMESTAMP,                         -- 首次响应时间
    sla_deadline TIMESTAMP,                              -- SLA截止时间 (投诉时间+24小时)
    sla_breached BOOLEAN DEFAULT FALSE,                  -- 是否超时
    sla_warning_sent BOOLEAN DEFAULT FALSE,              -- 是否已发送预警通知
    
    -- 处理信息
    completed_at TIMESTAMP,                              -- 完成时间
    completed_by VARCHAR(36),                            -- 完成操作员ID
    completed_by_name VARCHAR(100),                      -- 完成操作员名称
    
    -- 同步信息
    last_synced_at TIMESTAMP,                            -- 最后同步时间
    
    -- 通知状态
    is_read BOOLEAN DEFAULT FALSE,                       -- 是否已读
    read_at TIMESTAMP,                                   -- 已读时间
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- complaints 索引
CREATE INDEX IF NOT EXISTS idx_complaints_complaint_id ON complaints(complaint_id);
CREATE INDEX IF NOT EXISTS idx_complaints_state ON complaints(complaint_state);
CREATE INDEX IF NOT EXISTS idx_complaints_time ON complaints(complaint_time DESC);
CREATE INDEX IF NOT EXISTS idx_complaints_assigned ON complaints(assigned_operator_id);
CREATE INDEX IF NOT EXISTS idx_complaints_sla_deadline ON complaints(sla_deadline) WHERE complaint_state != 'PROCESSED';
CREATE INDEX IF NOT EXISTS idx_complaints_sla_breached ON complaints(sla_breached) WHERE sla_breached = TRUE;
CREATE INDEX IF NOT EXISTS idx_complaints_created_at ON complaints(created_at DESC);


-- ============================================
-- 2. complaint_orders 投诉关联订单表
-- ============================================
CREATE TABLE IF NOT EXISTS complaint_orders (
    id VARCHAR(36) PRIMARY KEY,
    complaint_id VARCHAR(64) NOT NULL,                   -- 投诉单号 (关联 complaints.complaint_id)
    transaction_id VARCHAR(64),                          -- 微信支付单号
    out_trade_no VARCHAR(64),                            -- 商户订单号
    order_id VARCHAR(36),                                -- 本地订单ID (关联 orders.id)
    order_amount DECIMAL(10,2),                          -- 订单金额
    order_status VARCHAR(20),                            -- 订单状态
    refund_status VARCHAR(20),                           -- 退款状态: none/pending/processing/completed/failed
    refund_id VARCHAR(36),                               -- 退款单ID (关联 refunds.id)
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_complaint_orders_complaint 
        FOREIGN KEY (complaint_id) REFERENCES complaints(complaint_id) ON DELETE CASCADE
);

-- complaint_orders 索引
CREATE INDEX IF NOT EXISTS idx_complaint_orders_complaint_id ON complaint_orders(complaint_id);
CREATE INDEX IF NOT EXISTS idx_complaint_orders_transaction_id ON complaint_orders(transaction_id);
CREATE INDEX IF NOT EXISTS idx_complaint_orders_out_trade_no ON complaint_orders(out_trade_no);
CREATE INDEX IF NOT EXISTS idx_complaint_orders_order_id ON complaint_orders(order_id);

-- ============================================
-- 3. complaint_media 投诉图片表
-- ============================================
CREATE TABLE IF NOT EXISTS complaint_media (
    id VARCHAR(36) PRIMARY KEY,
    complaint_id VARCHAR(64) NOT NULL,                   -- 投诉单号 (关联 complaints.complaint_id)
    media_url TEXT NOT NULL,                             -- 原始媒体URL (汇付返回的URL)
    media_type VARCHAR(20) DEFAULT 'image',              -- 媒体类型: image/video
    local_path TEXT,                                     -- 本地存储路径 (下载后)
    downloaded_at TIMESTAMP,                             -- 下载时间
    download_error TEXT,                                 -- 下载错误信息
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_complaint_media_complaint 
        FOREIGN KEY (complaint_id) REFERENCES complaints(complaint_id) ON DELETE CASCADE
);

-- complaint_media 索引
CREATE INDEX IF NOT EXISTS idx_complaint_media_complaint_id ON complaint_media(complaint_id);

-- ============================================
-- 4. complaint_operation_logs 操作日志表
-- ============================================
CREATE TABLE IF NOT EXISTS complaint_operation_logs (
    id VARCHAR(36) PRIMARY KEY,
    complaint_id VARCHAR(64) NOT NULL,                   -- 投诉单号 (关联 complaints.complaint_id)
    operator_id VARCHAR(36),                             -- 操作员ID
    operator_name VARCHAR(100),                          -- 操作员名称
    operation_type VARCHAR(32) NOT NULL,                 -- 操作类型: response/complete/assign/refund/sync/read
    operation_content TEXT,                              -- 操作内容 (如回复内容)
    operation_result VARCHAR(20) DEFAULT 'success',      -- 操作结果: success/failed
    error_message TEXT,                                  -- 错误信息
    request_data JSONB,                                  -- 请求数据 (用于审计)
    response_data JSONB,                                 -- 响应数据 (用于审计)
    ip_address VARCHAR(50),                              -- 操作IP地址
    user_agent TEXT,                                     -- 用户代理
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_complaint_logs_complaint 
        FOREIGN KEY (complaint_id) REFERENCES complaints(complaint_id) ON DELETE CASCADE
);

-- complaint_operation_logs 索引
CREATE INDEX IF NOT EXISTS idx_complaint_logs_complaint_id ON complaint_operation_logs(complaint_id);
CREATE INDEX IF NOT EXISTS idx_complaint_logs_operator_id ON complaint_operation_logs(operator_id);
CREATE INDEX IF NOT EXISTS idx_complaint_logs_operation_type ON complaint_operation_logs(operation_type);
CREATE INDEX IF NOT EXISTS idx_complaint_logs_created_at ON complaint_operation_logs(created_at DESC);


-- ============================================
-- 5. complaint_quick_replies 快捷回复模板表
-- ============================================
CREATE TABLE IF NOT EXISTS complaint_quick_replies (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(64) NOT NULL,                          -- 模板标题
    content VARCHAR(200) NOT NULL,                       -- 模板内容 (最多200字符，与汇付API限制一致)
    category VARCHAR(32),                                -- 分类: refund/quality/service/other
    sort_order INT DEFAULT 0,                            -- 排序
    is_active BOOLEAN DEFAULT TRUE,                      -- 是否启用
    use_count INT DEFAULT 0,                             -- 使用次数
    created_by VARCHAR(36),                              -- 创建人ID
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- complaint_quick_replies 索引
CREATE INDEX IF NOT EXISTS idx_complaint_quick_replies_category ON complaint_quick_replies(category);
CREATE INDEX IF NOT EXISTS idx_complaint_quick_replies_is_active ON complaint_quick_replies(is_active);
CREATE INDEX IF NOT EXISTS idx_complaint_quick_replies_sort_order ON complaint_quick_replies(sort_order);

-- ============================================
-- 6. complaint_notifications 投诉通知表 (可选，用于持久化通知)
-- ============================================
CREATE TABLE IF NOT EXISTS complaint_notifications (
    id VARCHAR(36) PRIMARY KEY,
    complaint_id VARCHAR(64) NOT NULL,                   -- 投诉单号
    notification_type VARCHAR(32) NOT NULL,              -- 通知类型: new/sla_warning/sla_breach/assigned
    target_operator_id VARCHAR(36),                      -- 目标操作员ID (NULL表示所有人)
    title VARCHAR(100) NOT NULL,                         -- 通知标题
    content TEXT,                                        -- 通知内容
    is_read BOOLEAN DEFAULT FALSE,                       -- 是否已读
    read_at TIMESTAMP,                                   -- 已读时间
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_complaint_notifications_complaint 
        FOREIGN KEY (complaint_id) REFERENCES complaints(complaint_id) ON DELETE CASCADE
);

-- complaint_notifications 索引
CREATE INDEX IF NOT EXISTS idx_complaint_notifications_complaint_id ON complaint_notifications(complaint_id);
CREATE INDEX IF NOT EXISTS idx_complaint_notifications_target_operator ON complaint_notifications(target_operator_id);
CREATE INDEX IF NOT EXISTS idx_complaint_notifications_is_read ON complaint_notifications(is_read) WHERE is_read = FALSE;
CREATE INDEX IF NOT EXISTS idx_complaint_notifications_type ON complaint_notifications(notification_type);
CREATE INDEX IF NOT EXISTS idx_complaint_notifications_created_at ON complaint_notifications(created_at DESC);

-- ============================================
-- 7. 插入默认快捷回复模板
-- ============================================
INSERT INTO complaint_quick_replies (id, title, content, category, sort_order, is_active) VALUES
    ('qr_001', '退款处理中', '您好，您的退款申请我们已收到，正在为您处理中，请耐心等待。如有疑问请随时联系我们。', 'refund', 1, TRUE),
    ('qr_002', '退款已完成', '您好，您的退款已处理完成，款项将在1-3个工作日内退回您的支付账户，请注意查收。', 'refund', 2, TRUE),
    ('qr_003', '商品质量问题', '非常抱歉给您带来不好的购物体验，我们已记录您反馈的问题，会尽快为您处理。', 'quality', 3, TRUE),
    ('qr_004', '服务态度问题', '非常抱歉给您带来不愉快的体验，我们会加强员工培训，感谢您的反馈。', 'service', 4, TRUE),
    ('qr_005', '通用回复', '您好，感谢您的反馈，我们已收到您的投诉，会尽快为您处理，请耐心等待。', 'other', 5, TRUE)
ON CONFLICT (id) DO NOTHING;

-- ============================================
-- 8. 添加触发器：自动更新 updated_at
-- ============================================
CREATE OR REPLACE FUNCTION update_complaint_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- complaints 表触发器
DROP TRIGGER IF EXISTS trigger_complaints_updated_at ON complaints;
CREATE TRIGGER trigger_complaints_updated_at
    BEFORE UPDATE ON complaints
    FOR EACH ROW
    EXECUTE FUNCTION update_complaint_updated_at();

-- complaint_orders 表触发器
DROP TRIGGER IF EXISTS trigger_complaint_orders_updated_at ON complaint_orders;
CREATE TRIGGER trigger_complaint_orders_updated_at
    BEFORE UPDATE ON complaint_orders
    FOR EACH ROW
    EXECUTE FUNCTION update_complaint_updated_at();

-- complaint_quick_replies 表触发器
DROP TRIGGER IF EXISTS trigger_complaint_quick_replies_updated_at ON complaint_quick_replies;
CREATE TRIGGER trigger_complaint_quick_replies_updated_at
    BEFORE UPDATE ON complaint_quick_replies
    FOR EACH ROW
    EXECUTE FUNCTION update_complaint_updated_at();

-- ============================================
-- 9. 添加注释
-- ============================================
COMMENT ON TABLE complaints IS '微信客诉投诉主表';
COMMENT ON TABLE complaint_orders IS '投诉关联订单表';
COMMENT ON TABLE complaint_media IS '投诉图片/媒体表';
COMMENT ON TABLE complaint_operation_logs IS '投诉操作日志表（用于审计）';
COMMENT ON TABLE complaint_quick_replies IS '快捷回复模板表';
COMMENT ON TABLE complaint_notifications IS '投诉通知表';

COMMENT ON COLUMN complaints.complaint_state IS '投诉状态: PENDING-待处理, PROCESSING-处理中, PROCESSED-已处理';
COMMENT ON COLUMN complaints.sla_deadline IS 'SLA截止时间，默认为投诉时间+24小时';
COMMENT ON COLUMN complaints.sla_breached IS '是否已超过SLA时限（24小时内未首次响应）';
COMMENT ON COLUMN complaint_operation_logs.operation_type IS '操作类型: response-回复, complete-完成, assign-分配, refund-退款, sync-同步, read-已读';

SELECT 'Complaint tables migration completed!' as result;
