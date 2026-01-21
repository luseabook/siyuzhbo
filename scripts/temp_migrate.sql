SET search_path TO tenant_ffa8d2aa78b65459ed1f47c8ab9ebaf6;
UPDATE shop_configs SET shop_notices = '["欢迎光临本店"]'::jsonb WHERE shop_notices = '[]'::jsonb OR shop_notices IS NULL;
