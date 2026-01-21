-- Migration: Add customer service configuration columns
-- Requirements 21.3: wx.openCustomerServiceChat configuration

-- Add customer service columns to shop_configs table
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS customer_service_corp_id VARCHAR(100);
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS customer_service_url VARCHAR(500);

-- Add comment for documentation
COMMENT ON COLUMN shop_configs.customer_service_corp_id IS '企业微信corpId for wx.openCustomerServiceChat';
COMMENT ON COLUMN shop_configs.customer_service_url IS '客服链接 for wx.openCustomerServiceChat';
