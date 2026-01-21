-- 短信发送日志表
CREATE TABLE IF NOT EXISTS public.sms_logs (
    id SERIAL PRIMARY KEY,
    tenant_id VARCHAR(64),
    phone VARCHAR(20) NOT NULL,
    template_code VARCHAR(64),
    template_params JSONB,
    content TEXT,
    status VARCHAR(20) DEFAULT 'pending', -- pending, sent, failed
    provider VARCHAR(32) DEFAULT 'aliyun', -- aliyun, tencent
    provider_msg_id VARCHAR(128),
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    sent_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sms_logs_tenant ON public.sms_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sms_logs_status ON public.sms_logs(status);
CREATE INDEX IF NOT EXISTS idx_sms_logs_created ON public.sms_logs(created_at);

-- 文件上传记录表
CREATE TABLE IF NOT EXISTS public.file_uploads (
    id SERIAL PRIMARY KEY,
    tenant_id VARCHAR(64),
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(512) NOT NULL,
    file_size BIGINT DEFAULT 0, -- 字节
    file_type VARCHAR(64),
    mime_type VARCHAR(128),
    bucket VARCHAR(128),
    provider VARCHAR(32) DEFAULT 'aliyun', -- aliyun, tencent, local
    status VARCHAR(20) DEFAULT 'active', -- active, deleted
    uploader_id VARCHAR(64),
    uploader_type VARCHAR(32), -- admin, operator, member
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_file_uploads_tenant ON public.file_uploads(tenant_id);
CREATE INDEX IF NOT EXISTS idx_file_uploads_status ON public.file_uploads(status);
CREATE INDEX IF NOT EXISTS idx_file_uploads_created ON public.file_uploads(created_at);

-- 添加短信配额到系统配置
INSERT INTO public.system_configs (category, key, value, value_type, description, is_public, is_encrypted)
VALUES 
    ('sms', 'quota', '100000', 'number', '短信总配额（条）', false, false),
    ('sms', 'monthly_limit', '10000', 'number', '每月短信限额（条）', false, false),
    ('oss', 'quota_gb', '500', 'number', 'OSS存储配额（GB）', false, false)
ON CONFLICT (category, key) DO NOTHING;

COMMENT ON TABLE public.sms_logs IS '短信发送日志';
COMMENT ON TABLE public.file_uploads IS '文件上传记录';
