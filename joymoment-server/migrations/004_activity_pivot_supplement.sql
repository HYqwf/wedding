-- ============================================================
-- JoyMoment 后端改造 — 迁移脚本 004（003 补充）
-- 功能: 补充 003 中遗漏的子表外键迁移
--   - likes:        wedding_id → activity_id
--   - checkin_records: wedding_id → activity_id
--   - shake_game_players: wedding_id → activity_id
--   - activities 表补充 city_code / location 字段迁移
-- 执行前务必备份数据库！
-- 依赖: 003_activity_pivot.sql 已执行完毕
-- ============================================================

-- ============================================================
-- Step 1: activities 表补充字段（来自 002 迁移的 city_code / location）
-- ============================================================
-- 003 创建 activities 表时未包含 002 添加的 city_code 和 location 字段
-- 这些字段在 weddings 表中存在，需要补到 activities 表并迁移数据

-- 1.1 添加字段（如果尚未添加）
SET @dbname = DATABASE();
SET @tablename = 'activities';

-- 添加 city_code 列（如果不存在）
SET @colname = 'city_code';
SELECT COUNT(*) INTO @exist FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND COLUMN_NAME = @colname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE activities ADD COLUMN city_code VARCHAR(32) DEFAULT '''' COMMENT ''城市代码 (QWeather location ID)'' AFTER extra_config',
  'SELECT ''city_code already exists in activities''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 location 列（如果不存在）
SET @colname = 'location';
SELECT COUNT(*) INTO @exist FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND COLUMN_NAME = @colname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE activities ADD COLUMN location VARCHAR(128) DEFAULT '''' COMMENT ''详细地址 (省市区)'' AFTER city_code',
  'SELECT ''location already exists in activities''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 1.2 从 weddings_backup 迁移 city_code / location 数据到 activities
-- 仅当 weddings_backup_20260521 存在时执行
SELECT COUNT(*) INTO @backup_exists FROM information_schema.TABLES
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'weddings_backup_20260521';

SET @sql = IF(@backup_exists > 0,
  'UPDATE activities a INNER JOIN weddings_backup_20260521 w ON a.id = w.id SET a.city_code = IFNULL(w.city_code, ''''), a.location = IFNULL(w.location, '''') WHERE a.city_code = '''' OR a.city_code IS NULL',
  'SELECT ''weddings_backup_20260521 not found, skip city_code/location migration''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加索引（如果不存在）
SET @idxname = 'idx_activities_city';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE activities ADD INDEX idx_activities_city (city_code)',
  'SELECT ''idx_activities_city already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;


-- ============================================================
-- Step 2: likes 表 — wedding_id → activity_id
-- ============================================================

-- 2.1 添加 activity_id 列
ALTER TABLE likes
  ADD COLUMN IF NOT EXISTS activity_id BIGINT DEFAULT NULL AFTER id;

-- 2.2 从 wedding_id 复制数据
UPDATE likes SET activity_id = wedding_id WHERE activity_id IS NULL AND wedding_id IS NOT NULL;

-- 2.3 添加索引
-- 先检查索引是否已存在，避免重复创建
SET @tablename = 'likes';

SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE likes ADD INDEX idx_activity (activity_id)',
  'SELECT ''likes.idx_activity already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2.4 删除旧外键约束和列
-- 注意: 外键名称可能因建表语句不同而变化，使用 IF EXISTS 保护
-- 先查找实际外键名
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE likes DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on likes.wedding_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 删除旧索引（如果存在）
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE likes DROP INDEX idx_wedding',
  'SELECT ''likes.idx_wedding not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 删除 wedding_id 列
ALTER TABLE likes DROP COLUMN IF EXISTS wedding_id;

-- 添加新外键（如果 activity_id 列存在且无外键）
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL;
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE likes ADD CONSTRAINT fk_like_activity FOREIGN KEY (activity_id) REFERENCES activities(id)',
  'SELECT ''FK on likes.activity_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 更新 likes 表中 target_type 的 'wedding' → 'activity'（如果有此枚举值）
UPDATE likes SET target_type = 'activity' WHERE target_type = 'wedding';


-- ============================================================
-- Step 3: checkin_records 表 — wedding_id → activity_id
-- ============================================================

-- 3.1 添加 activity_id 列
ALTER TABLE checkin_records
  ADD COLUMN IF NOT EXISTS activity_id BIGINT DEFAULT NULL AFTER id;

-- 3.2 从 wedding_id 复制数据
UPDATE checkin_records SET activity_id = wedding_id WHERE activity_id IS NULL AND wedding_id IS NOT NULL;

-- 3.3 添加索引
SET @tablename = 'checkin_records';

SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE checkin_records ADD INDEX idx_activity (activity_id)',
  'SELECT ''checkin_records.idx_activity already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3.4 添加复合索引（按活动+签到时间查询）
SET @idxname = 'idx_activity_checkin_time';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE checkin_records ADD INDEX idx_activity_checkin_time (activity_id, checkin_time)',
  'SELECT ''checkin_records.idx_activity_checkin_time already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3.5 删除旧外键约束
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE checkin_records DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on checkin_records.wedding_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 3.6 删除旧索引
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE checkin_records DROP INDEX idx_wedding',
  'SELECT ''checkin_records.idx_wedding not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3.7 删除 wedding_id 列
ALTER TABLE checkin_records DROP COLUMN IF EXISTS wedding_id;

-- 3.8 添加新外键
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL;
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE checkin_records ADD CONSTRAINT fk_checkin_activity FOREIGN KEY (activity_id) REFERENCES activities(id)',
  'SELECT ''FK on checkin_records.activity_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;


-- ============================================================
-- Step 4: shake_game_players 表 — wedding_id → activity_id
-- ============================================================

-- 4.1 添加 activity_id 列
ALTER TABLE shake_game_players
  ADD COLUMN IF NOT EXISTS activity_id BIGINT DEFAULT NULL AFTER id;

-- 4.2 从 wedding_id 复制数据
UPDATE shake_game_players SET activity_id = wedding_id WHERE activity_id IS NULL AND wedding_id IS NOT NULL;

-- 4.3 添加索引
SET @tablename = 'shake_game_players';

SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE shake_game_players ADD INDEX idx_activity (activity_id)',
  'SELECT ''shake_game_players.idx_activity already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4.4 添加复合索引（按活动+游戏排名查询）
SET @idxname = 'idx_activity_game_rank';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = @tablename AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE shake_game_players ADD INDEX idx_activity_game_rank (activity_id, game_id, rank)',
  'SELECT ''shake_game_players.idx_activity_game_rank already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4.5 删除旧外键约束
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE shake_game_players DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on shake_game_players.wedding_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 4.6 删除旧索引
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE shake_game_players DROP INDEX idx_wedding',
  'SELECT ''shake_game_players.idx_wedding not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4.7 删除 wedding_id 列
ALTER TABLE shake_game_players DROP COLUMN IF EXISTS wedding_id;

-- 4.8 添加新外键
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL;
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE shake_game_players ADD CONSTRAINT fk_player_activity FOREIGN KEY (activity_id) REFERENCES activities(id)',
  'SELECT ''FK on shake_game_players.activity_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;


-- ============================================================
-- Step 5: 数据验证
-- ============================================================
-- 执行以下查询验证迁移结果:
--
-- 5.1 检查是否还有 wedding_id 残留列
-- SELECT TABLE_NAME, COLUMN_NAME FROM information_schema.COLUMNS
--   WHERE TABLE_SCHEMA = DATABASE() AND COLUMN_NAME = 'wedding_id';
-- 预期: 0 行（所有子表已完成迁移）
--
-- 5.2 验证 likes 数据
-- SELECT COUNT(*) FROM likes WHERE activity_id IS NOT NULL;
-- 应与迁移前 SELECT COUNT(*) FROM likes WHERE wedding_id IS NOT NULL 一致
--
-- 5.3 验证 checkin_records 数据
-- SELECT COUNT(*) FROM checkin_records WHERE activity_id IS NOT NULL;
--
-- 5.4 验证 shake_game_players 数据
-- SELECT COUNT(*) FROM shake_game_players WHERE activity_id IS NOT NULL;
--
-- 5.5 验证 activities 城市字段
-- SELECT id, city_code, location FROM activities WHERE city_code != '' LIMIT 10;
-- ============================================================
