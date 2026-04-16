CREATE TABLE IF NOT EXISTS tenant_miniprogram_release_records (
    id BIGSERIAL PRIMARY KEY,
    version VARCHAR(64) NOT NULL DEFAULT '',
    version_desc TEXT NOT NULL DEFAULT '',
    record_type VARCHAR(32) NOT NULL DEFAULT 'release',
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    audit_status VARCHAR(32) NOT NULL DEFAULT '',
    audit_id VARCHAR(64) NOT NULL DEFAULT '',
    audit_reason TEXT NOT NULL DEFAULT '',
    operator_name VARCHAR(64) NOT NULL DEFAULT '',
    source VARCHAR(32) NOT NULL DEFAULT 'manual',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_tenant_miniprogram_release_records_type_created_at
    ON tenant_miniprogram_release_records(record_type, created_at DESC);

COMMENT ON TABLE tenant_miniprogram_release_records IS '租户小程序发布记录';
COMMENT ON COLUMN tenant_miniprogram_release_records.version IS '版本号';
COMMENT ON COLUMN tenant_miniprogram_release_records.version_desc IS '版本说明';
COMMENT ON COLUMN tenant_miniprogram_release_records.record_type IS '记录类型：version/release';
COMMENT ON COLUMN tenant_miniprogram_release_records.status IS '流程状态';
COMMENT ON COLUMN tenant_miniprogram_release_records.audit_status IS '审核状态';
COMMENT ON COLUMN tenant_miniprogram_release_records.audit_id IS '审核单号';
COMMENT ON COLUMN tenant_miniprogram_release_records.audit_reason IS '审核说明';
COMMENT ON COLUMN tenant_miniprogram_release_records.operator_name IS '操作人';
COMMENT ON COLUMN tenant_miniprogram_release_records.source IS '来源';
COMMENT ON COLUMN tenant_miniprogram_release_records.completed_at IS '完成时间';
