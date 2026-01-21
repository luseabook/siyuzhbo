-- DIY 模板表
-- Requirements: 7.1, 7.5 - 预设模板功能

CREATE TABLE IF NOT EXISTS diy_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(50),
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),           -- 行业分类：retail, food, beauty, etc.
    thumbnail VARCHAR(500),         -- 缩略图URL
    config JSONB NOT NULL DEFAULT '{}',
    is_system BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_diy_templates_tenant ON diy_templates(tenant_id);
CREATE INDEX IF NOT EXISTS idx_diy_templates_category ON diy_templates(category);
CREATE INDEX IF NOT EXISTS idx_diy_templates_is_system ON diy_templates(is_system);

-- 注释
COMMENT ON TABLE diy_templates IS 'DIY装修模板表';
COMMENT ON COLUMN diy_templates.id IS '模板ID';
COMMENT ON COLUMN diy_templates.tenant_id IS '租户ID，系统模板为空';
COMMENT ON COLUMN diy_templates.name IS '模板名称';
COMMENT ON COLUMN diy_templates.category IS '行业分类: retail-零售, food-餐饮, beauty-美妆, fashion-服装, digital-数码, home-家居';
COMMENT ON COLUMN diy_templates.thumbnail IS '模板缩略图URL';
COMMENT ON COLUMN diy_templates.config IS '模板配置JSON，包含page和components';
COMMENT ON COLUMN diy_templates.is_system IS '是否系统预设模板';

-- 插入一些系统预设模板
INSERT INTO diy_templates (id, tenant_id, name, category, thumbnail, config, is_system) VALUES
(
    'a0000000-0000-0000-0000-000000000001',
    NULL,
    '简约零售模板',
    'retail',
    '/static/templates/retail-simple.png',
    '{
        "page": {
            "title": "首页",
            "backgroundColor": "#f5f5f5",
            "backgroundImage": ""
        },
        "components": [
            {
                "id": "banner_1",
                "type": "banner",
                "name": "轮播图",
                "props": {
                    "images": [],
                    "height": 300,
                    "autoplay": true,
                    "interval": 3000,
                    "indicatorType": "dot"
                }
            },
            {
                "id": "search_1",
                "type": "search",
                "name": "搜索框",
                "props": {
                    "placeholder": "搜索商品",
                    "style": "round"
                }
            },
            {
                "id": "category_1",
                "type": "categoryNav",
                "name": "分类导航",
                "props": {
                    "layout": "scroll",
                    "showAll": true
                }
            },
            {
                "id": "product_1",
                "type": "productList",
                "name": "商品列表",
                "props": {
                    "title": "热门推荐",
                    "layout": "grid",
                    "columns": 2,
                    "limit": 10
                }
            }
        ]
    }',
    true
),
(
    'a0000000-0000-0000-0000-000000000002',
    NULL,
    '直播带货模板',
    'retail',
    '/static/templates/live-commerce.png',
    '{
        "page": {
            "title": "首页",
            "backgroundColor": "#ffffff",
            "backgroundImage": ""
        },
        "components": [
            {
                "id": "banner_1",
                "type": "banner",
                "name": "轮播图",
                "props": {
                    "images": [],
                    "height": 280,
                    "autoplay": true,
                    "interval": 3000
                }
            },
            {
                "id": "live_1",
                "type": "liveEntry",
                "name": "直播入口",
                "props": {
                    "title": "正在直播",
                    "showTitle": true,
                    "layout": "card",
                    "source": "live",
                    "limit": 4
                }
            },
            {
                "id": "coupon_1",
                "type": "coupon",
                "name": "优惠券",
                "props": {
                    "title": "领券中心",
                    "showTitle": true,
                    "layout": "scroll",
                    "source": "auto",
                    "limit": 5
                }
            },
            {
                "id": "seckill_1",
                "type": "seckill",
                "name": "秒杀",
                "props": {
                    "title": "限时秒杀",
                    "showTitle": true,
                    "showCountdown": true,
                    "layout": "scroll",
                    "source": "current"
                }
            },
            {
                "id": "product_1",
                "type": "productList",
                "name": "商品列表",
                "props": {
                    "title": "为你推荐",
                    "layout": "grid",
                    "columns": 2,
                    "limit": 20
                }
            }
        ]
    }',
    true
),
(
    'a0000000-0000-0000-0000-000000000003',
    NULL,
    '美妆护肤模板',
    'beauty',
    '/static/templates/beauty.png',
    '{
        "page": {
            "title": "首页",
            "backgroundColor": "#fff5f5",
            "backgroundImage": ""
        },
        "components": [
            {
                "id": "banner_1",
                "type": "banner",
                "name": "轮播图",
                "props": {
                    "images": [],
                    "height": 320,
                    "autoplay": true,
                    "interval": 4000,
                    "borderRadius": 12
                }
            },
            {
                "id": "nav_1",
                "type": "navMenu",
                "name": "导航菜单",
                "props": {
                    "items": [
                        {"icon": "skincare", "text": "护肤", "link": {"type": "category", "value": "1"}},
                        {"icon": "makeup", "text": "彩妆", "link": {"type": "category", "value": "2"}},
                        {"icon": "perfume", "text": "香水", "link": {"type": "category", "value": "3"}},
                        {"icon": "tools", "text": "美妆工具", "link": {"type": "category", "value": "4"}}
                    ],
                    "columns": 4
                }
            },
            {
                "id": "video_1",
                "type": "video",
                "name": "品牌视频",
                "props": {
                    "videoUrl": "",
                    "coverImage": "",
                    "autoplay": false,
                    "loop": true,
                    "muted": true,
                    "aspectRatio": "16:9"
                }
            },
            {
                "id": "product_1",
                "type": "productList",
                "name": "新品上市",
                "props": {
                    "title": "新品上市",
                    "layout": "grid",
                    "columns": 2,
                    "limit": 8
                }
            }
        ]
    }',
    true
)
ON CONFLICT (id) DO NOTHING;
