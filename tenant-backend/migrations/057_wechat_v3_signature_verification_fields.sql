-- Migration: 057_wechat_v3_signature_verification_fields.sql
-- Description: Add WeChat Pay v3 callback signature verification materials

ALTER TABLE wechat_merchant_accounts
    ADD COLUMN IF NOT EXISTS platform_public_key TEXT;

ALTER TABLE wechat_merchant_accounts
    ADD COLUMN IF NOT EXISTS platform_serial_no VARCHAR(100);

COMMENT ON COLUMN wechat_merchant_accounts.platform_public_key IS 'WeChat Pay platform certificate/public key (encrypted at application layer)';
COMMENT ON COLUMN wechat_merchant_accounts.platform_serial_no IS 'WeChat Pay platform certificate serial number';
