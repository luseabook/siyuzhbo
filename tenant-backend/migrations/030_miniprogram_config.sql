-- 小程序配置迁移脚本
-- 为 shop_configs 表添加小程序相关配置字段

-- 微信公众号配置
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS wechat_app_id VARCHAR(100);
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS wechat_app_secret VARCHAR(200);

-- 微信小程序配置
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS mini_app_id VARCHAR(100);
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS mini_app_secret VARCHAR(200);

-- 分享配置
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS share_title VARCHAR(200);
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS share_desc VARCHAR(500);
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS share_image VARCHAR(500);

-- 客服配置
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS service_qr_code VARCHAR(500);

-- 添加注释
COMMENT ON COLUMN shop_configs.wechat_app_id IS '微信公众号AppID';
COMMENT ON COLUMN shop_configs.wechat_app_secret IS '微信公众号AppSecret';
COMMENT ON COLUMN shop_configs.mini_app_id IS '微信小程序AppID';
COMMENT ON COLUMN shop_configs.mini_app_secret IS '微信小程序AppSecret';
COMMENT ON COLUMN shop_configs.share_title IS '默认分享标题';
COMMENT ON COLUMN shop_configs.share_desc IS '默认分享描述';
COMMENT ON COLUMN shop_configs.share_image IS '默认分享图片';
COMMENT ON COLUMN shop_configs.service_qr_code IS '客服二维码';
