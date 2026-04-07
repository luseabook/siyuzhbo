-- ============================================================
-- Migration 053: 操作日志系统
-- ============================================================

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.admin_operation_logs (
    id BIGSERIAL PRIMARY KEY,
    operator_id VARCHAR(100) NOT NULL,
    operator_name VARCHAR(100) NOT NULL DEFAULT '',
    action VARCHAR(50) NOT NULL,
    module VARCHAR(50) NOT NULL,
    target_id VARCHAR(100) DEFAULT '',
    target_type VARCHAR(50) DEFAULT '',
    summary VARCHAR(500) DEFAULT '',
    detail JSONB DEFAULT '{}',
    ip VARCHAR(50) DEFAULT '',
    user_agent TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_op_logs_operator ON TENANT_SCHEMA_PLACEHOLDER.admin_operation_logs(operator_id);
CREATE INDEX IF NOT EXISTS idx_op_logs_module ON TENANT_SCHEMA_PLACEHOLDER.admin_operation_logs(module);
CREATE INDEX IF NOT EXISTS idx_op_logs_action ON TENANT_SCHEMA_PLACEHOLDER.admin_operation_logs(action);
CREATE INDEX IF NOT EXISTS idx_op_logs_created ON TENANT_SCHEMA_PLACEHOLDER.admin_operation_logs(created_at DESC);
