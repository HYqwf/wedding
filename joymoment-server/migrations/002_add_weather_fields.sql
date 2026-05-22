-- 天气预报功能迁移: 添加 city_code 和 location 字段
-- 执行: mysql -u root -p wedding_joy < migrations/002_add_weather_fields.sql

-- 添加城市代码字段 (QWeather location ID)
ALTER TABLE weddings ADD COLUMN city_code VARCHAR(32) DEFAULT '' COMMENT '城市代码 (QWeather location ID)' AFTER shake_config;

-- 添加详细地址字段
ALTER TABLE weddings ADD COLUMN location VARCHAR(128) DEFAULT '' COMMENT '详细地址 (省市区)' AFTER city_code;

-- 添加索引 (可选，用于按城市查询)
ALTER TABLE weddings ADD INDEX idx_weddings_city (city_code);
