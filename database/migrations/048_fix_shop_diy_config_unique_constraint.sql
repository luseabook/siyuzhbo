-- Ensure DIY config saves can use ON CONFLICT (tenant_id, config_type)
-- This migration is intended to run inside each tenant schema.

DELETE FROM shop_diy_configs
WHERE id IN (
    SELECT id
    FROM (
        SELECT
            id,
            ROW_NUMBER() OVER (
                PARTITION BY tenant_id, config_type
                ORDER BY updated_at DESC NULLS LAST, id DESC
            ) AS row_num
        FROM shop_diy_configs
    ) duplicated
    WHERE duplicated.row_num > 1
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_shop_diy_configs_tenant_type_unique
    ON shop_diy_configs (tenant_id, config_type);
