package models

import "gorm.io/gorm"

/**
CREATE TABLE categories (
    id              SERIAL          PRIMARY KEY,
    name            VARCHAR(50)     NOT NULL UNIQUE,
    icon            VARCHAR(100),               -- 图标标识/URL
    sort_order      INT             NOT NULL DEFAULT 0,
    parent_id       INT             DEFAULT NULL REFERENCES categories(id),
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE categories IS '物品分类表';
COMMENT ON COLUMN categories.parent_id IS '父分类ID，支持二级分类';

**预设分类数据：**

| 一级分类 | 二级分类 |
|----------|----------|
| 证件卡片 | 身份证、银行卡、学生证、社保卡、其他证件 |
| 电子数码 | 手机、笔记本电脑、平板、耳机、充电宝、其他数码 |
| 生活用品 | 钥匙、雨伞、水杯、衣物、箱包、其他用品 |
| 贵重物品 | 钱包、首饰、手表、现金、其他贵重物品 |
| 宠物动物 | 猫、狗、其他动物 |
| 其他 | 其他 |
*/

type Categories struct {
	gorm.Model
	Name      string `gorm:"not null" json:"name"`
	Icon      string `gorm:"not null" json:"icon"`
	SortOrder int    `gorm:"not null" json:"sort_order"`
	ParentID  uint   `gorm:"not null" json:"parent_id"`
}
