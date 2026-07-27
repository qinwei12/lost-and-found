-- ============================================
-- 失物招领系统 — 数据库初始化脚本
-- 适用于 PostgreSQL
-- icon 使用 Iconify 的 Material Design Icons (mdi:) 格式
-- 前端: <Icon icon={category.icon} /> 即可渲染
-- ============================================

-- 1. 建表
CREATE TABLE IF NOT EXISTS categories (
    id              SERIAL          PRIMARY KEY,
    name            VARCHAR(50)     NOT NULL UNIQUE,
    icon            VARCHAR(100),               -- Iconify 图标标识符 (mdi:xxx)
    sort_order      INT             NOT NULL DEFAULT 0,
    parent_id       INT             DEFAULT NULL REFERENCES categories(id),
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE  categories     IS '物品分类表';
COMMENT ON COLUMN categories.parent_id IS '父分类ID，支持二级分类';

-- 2. 插入预设分类数据

-- 2.1 一级分类
INSERT INTO categories (id, name, icon, sort_order) VALUES
    (1,  '证件卡片', 'mdi:card-account-details-outline',  1),
    (2,  '电子数码', 'mdi:devices',                        2),
    (3,  '生活用品', 'mdi:archive-outline',                3),
    (4,  '贵重物品', 'mdi:diamond-stone',                  4),
    (5,  '宠物动物', 'mdi:paw',                            5),
    (6,  '其他',     'mdi:dots-horizontal-circle-outline', 99)
ON CONFLICT (id) DO NOTHING;

-- 重置序列，避免后续手动 INSERT 时 ID 冲突
SELECT setval('categories_id_seq', (SELECT COALESCE(MAX(id), 1) FROM categories));

-- 2.2 二级分类
INSERT INTO categories (name, icon, parent_id, sort_order) VALUES
    -- 证件卡片 (parent_id = 1)
    ('身份证',   'mdi:card-account-details', 1, 1),
    ('银行卡',   'mdi:credit-card',          1, 2),
    ('学生证',   'mdi:school',               1, 3),
    ('社保卡',   'mdi:shield-account',       1, 4),
    ('其他证件', 'mdi:card-multiple',        1, 99),

    -- 电子数码 (parent_id = 2)
    ('手机',       'mdi:cellphone',             2, 1),
    ('笔记本电脑', 'mdi:laptop',                2, 2),
    ('平板',       'mdi:tablet',                2, 3),
    ('耳机',       'mdi:headphones',            2, 4),
    ('充电宝',     'mdi:battery-charging-high', 2, 5),
    ('其他数码',   'mdi:devices',               2, 99),

    -- 生活用品 (parent_id = 3)
    ('钥匙',     'mdi:key',            3, 1),
    ('雨伞',     'mdi:umbrella',       3, 2),
    ('水杯',     'mdi:cup',            3, 3),
    ('衣物',     'mdi:hanger',         3, 4),
    ('箱包',     'mdi:bag-personal',   3, 5),
    ('其他用品', 'mdi:archive-outline', 3, 99),

    -- 贵重物品 (parent_id = 4)
    ('钱包',       'mdi:wallet',         4, 1),
    ('首饰',       'mdi:diamond',        4, 2),
    ('手表',       'mdi:watch',          4, 3),
    ('现金',       'mdi:cash',           4, 4),
    ('其他贵重物品', 'mdi:treasure-chest', 4, 99),

    -- 宠物动物 (parent_id = 5)
    ('猫',       'mdi:cat',  5, 1),
    ('狗',       'mdi:dog',  5, 2),
    ('其他动物', 'mdi:paw',  5, 99),

    -- 其他 (parent_id = 6)
    ('其他', 'mdi:dots-horizontal-circle-outline', 6, 1)
ON CONFLICT (name) DO NOTHING;