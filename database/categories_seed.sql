-- 商品分类初始化数据
-- 直接在阿里云 RDS 执行

-- 先查询租户ID（使用第一个租户）
DO $$
DECLARE
    v_tenant_id INTEGER;
    v_parent_id INTEGER;
BEGIN
    -- 获取第一个租户ID
    SELECT id INTO v_tenant_id FROM tenants LIMIT 1;
    
    IF v_tenant_id IS NULL THEN
        RAISE EXCEPTION '没有找到租户，请先创建租户';
    END IF;

    -- ========== 一级分类 ==========
    
    -- 服饰鞋包
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '服饰鞋包', '👗', 1, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '女装', 1, 1),
        (v_tenant_id, v_parent_id, '男装', 2, 1),
        (v_tenant_id, v_parent_id, '内衣', 3, 1),
        (v_tenant_id, v_parent_id, '女鞋', 4, 1),
        (v_tenant_id, v_parent_id, '男鞋', 5, 1),
        (v_tenant_id, v_parent_id, '箱包', 6, 1),
        (v_tenant_id, v_parent_id, '童装', 7, 1);

    -- 美妆护肤
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '美妆护肤', '💄', 2, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '面部护肤', 1, 1),
        (v_tenant_id, v_parent_id, '彩妆', 2, 1),
        (v_tenant_id, v_parent_id, '香水', 3, 1),
        (v_tenant_id, v_parent_id, '美容工具', 4, 1),
        (v_tenant_id, v_parent_id, '男士护肤', 5, 1),
        (v_tenant_id, v_parent_id, '身体护理', 6, 1);

    -- 食品生鲜
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '食品生鲜', '🍎', 3, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '零食糖果', 1, 1),
        (v_tenant_id, v_parent_id, '饮料冲调', 2, 1),
        (v_tenant_id, v_parent_id, '粮油调味', 3, 1),
        (v_tenant_id, v_parent_id, '水果', 4, 1),
        (v_tenant_id, v_parent_id, '蔬菜', 5, 1),
        (v_tenant_id, v_parent_id, '肉禽蛋', 6, 1),
        (v_tenant_id, v_parent_id, '海鲜水产', 7, 1),
        (v_tenant_id, v_parent_id, '乳品烘焙', 8, 1);

    -- 数码家电
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '数码家电', '📱', 4, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '手机', 1, 1),
        (v_tenant_id, v_parent_id, '电脑', 2, 1),
        (v_tenant_id, v_parent_id, '平板', 3, 1),
        (v_tenant_id, v_parent_id, '智能穿戴', 4, 1),
        (v_tenant_id, v_parent_id, '耳机音箱', 5, 1),
        (v_tenant_id, v_parent_id, '大家电', 6, 1),
        (v_tenant_id, v_parent_id, '小家电', 7, 1),
        (v_tenant_id, v_parent_id, '摄影摄像', 8, 1);

    -- 家居日用
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '家居日用', '🏠', 5, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '家纺', 1, 1),
        (v_tenant_id, v_parent_id, '家具', 2, 1),
        (v_tenant_id, v_parent_id, '厨具', 3, 1),
        (v_tenant_id, v_parent_id, '收纳整理', 4, 1),
        (v_tenant_id, v_parent_id, '清洁用品', 5, 1),
        (v_tenant_id, v_parent_id, '家装建材', 6, 1),
        (v_tenant_id, v_parent_id, '灯具', 7, 1);

    -- 母婴用品
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '母婴用品', '👶', 6, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '奶粉', 1, 1),
        (v_tenant_id, v_parent_id, '纸尿裤', 2, 1),
        (v_tenant_id, v_parent_id, '喂养用品', 3, 1),
        (v_tenant_id, v_parent_id, '洗护用品', 4, 1),
        (v_tenant_id, v_parent_id, '童车童床', 5, 1),
        (v_tenant_id, v_parent_id, '玩具', 6, 1),
        (v_tenant_id, v_parent_id, '孕妇用品', 7, 1);

    -- 运动户外
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '运动户外', '⚽', 7, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '运动服饰', 1, 1),
        (v_tenant_id, v_parent_id, '运动鞋', 2, 1),
        (v_tenant_id, v_parent_id, '健身器材', 3, 1),
        (v_tenant_id, v_parent_id, '户外装备', 4, 1),
        (v_tenant_id, v_parent_id, '骑行装备', 5, 1),
        (v_tenant_id, v_parent_id, '游泳用品', 6, 1),
        (v_tenant_id, v_parent_id, '球类运动', 7, 1);

    -- 珠宝配饰
    INSERT INTO categories (tenant_id, parent_id, name, icon, sort, status) 
    VALUES (v_tenant_id, 0, '珠宝配饰', '💎', 8, 1) RETURNING id INTO v_parent_id;
    INSERT INTO categories (tenant_id, parent_id, name, sort, status) VALUES
        (v_tenant_id, v_parent_id, '项链', 1, 1),
        (v_tenant_id, v_parent_id, '手链手镯', 2, 1),
        (v_tenant_id, v_parent_id, '戒指', 3, 1),
        (v_tenant_id, v_parent_id, '耳饰', 4, 1),
        (v_tenant_id, v_parent_id, '手表', 5, 1),
        (v_tenant_id, v_parent_id, '眼镜', 6, 1),
        (v_tenant_id, v_parent_id, '帽子围巾', 7, 1);

    RAISE NOTICE '成功插入商品分类数据！租户ID: %', v_tenant_id;
END $$;
