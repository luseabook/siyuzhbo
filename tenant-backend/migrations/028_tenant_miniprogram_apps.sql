CREATE TABLE IF NOT EXISTS tenant_miniprogram_apps (
    id TEXT PRIMARY KEY,
    app_id VARCHAR(64) NOT NULL DEFAULT '',
    app_secret VARCHAR(128) NOT NULL DEFAULT '',
    app_name VARCHAR(128) NOT NULL DEFAULT '',
    original_id VARCHAR(128) NOT NULL DEFAULT '',
    principal_name VARCHAR(128) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'unconfigured',
    current_version VARCHAR(64) NOT NULL DEFAULT '',
    current_version_desc TEXT NOT NULL DEFAULT '',
    last_audit_status VARCHAR(32) NOT NULL DEFAULT '',
    last_audit_reason TEXT NOT NULL DEFAULT '',
    last_audit_id VARCHAR(64) NOT NULL DEFAULT '',
    last_uploaded_at TIMESTAMPTZ NULL,
    last_released_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE tenant_miniprogram_apps IS '租户独立小程序应用配置';
COMMENT ON COLUMN tenant_miniprogram_apps.id IS '主键，第一阶段固定为 default';
COMMENT ON COLUMN tenant_miniprogram_apps.app_id IS '小程序 AppID';
COMMENT ON COLUMN tenant_miniprogram_apps.app_secret IS '小程序 AppSecret';
COMMENT ON COLUMN tenant_miniprogram_apps.app_name IS '小程序名称';
COMMENT ON COLUMN tenant_miniprogram_apps.original_id IS '小程序原始 ID';
COMMENT ON COLUMN tenant_miniprogram_apps.principal_name IS '主体名称';
COMMENT ON COLUMN tenant_miniprogram_apps.status IS '状态';
COMMENT ON COLUMN tenant_miniprogram_apps.current_version IS '当前版本号';
COMMENT ON COLUMN tenant_miniprogram_apps.current_version_desc IS '当前版本说明';
COMMENT ON COLUMN tenant_miniprogram_apps.last_audit_status IS '最近审核状态';
COMMENT ON COLUMN tenant_miniprogram_apps.last_audit_reason IS '最近审核原因';
COMMENT ON COLUMN tenant_miniprogram_apps.last_audit_id IS '最近审核单号';
COMMENT ON COLUMN tenant_miniprogram_apps.last_uploaded_at IS '最近上传时间';
COMMENT ON COLUMN tenant_miniprogram_apps.last_released_at IS '最近发布时间';
