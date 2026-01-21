-- 添加店铺标语和公告字段
-- 在每个租户 schema 下执行

-- 添加 shop_slogan 字段（店铺标语/副标题）
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS shop_slogan VARCHAR(200) DEFAULT '精选好物 品质购物';

-- 添加 shop_notices 字段（店铺公告列表，JSON数组）
ALTER TABLE shop_configs ADD COLUMN IF NOT EXISTS shop_notices JSONB DEFAULT '["欢迎光临本店"]';

-- 更新现有记录的默认值
UPDATE shop_configs SET 
  shop_slogan = COALESCE(shop_slogan, '精选好物 品质购物'),
  shop_notices = COALESCE(shop_notices, '["欢迎光临本店"]')
WHERE id = 'default';
