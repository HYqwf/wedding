-- ============================================================
-- JoyMoment 后端改造 — 回滚脚本 004（003 补充回滚）
-- 功能: 回滚 004 中补充的子表外键迁移
--   - likes:            activity_id → wedding_id
--   - checkin_records:  activity_id → wedding_id
--   - shake_game_players: activity_id → wedding_id
--   - activities 表移除 city_code / location 字段
-- 执行前务必备份数据库！
-- 依赖: 003_activity_pivot_rollback.sql 已执行（或准备执行）
-- ============================================================

SET @dbname = DATABASE();

-- ============================================================
-- Step 1: likes 表 — activity_id → wedding_id
-- ============================================================

-- 1.1 恢复 wedding_id 列
ALTER TABLE likes
  ADD COLUMN IF NOT EXISTS wedding_id BIGINT DEFAULT NULL AFTER id;

-- 1.2 从 activity_id 复制数据
UPDATE likes SET wedding_id = activity_id WHERE wedding_id IS NULL AND activity_id IS NOT NULL;

-- 1.3 添加旧索引
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE likes ADD INDEX idx_wedding (wedding_id)',
  'SELECT ''likes.idx_wedding already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 1.4 删除新外键
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE likes DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on likes.activity_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 1.5 删除新索引
SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE likes DROP INDEX idx_activity',
  'SELECT ''likes.idx_activity not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 1.6 删除 activity_id 列
ALTER TABLE likes DROP COLUMN IF EXISTS activity_id;

-- 1.7 恢复旧外键（如果 weddings 表已恢复）
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'likes'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME = 'weddings';
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE likes ADD CONSTRAINT fk_like_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id)',
  'SELECT ''FK on likes.wedding_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 1.8 恢复 target_type 枚举值
UPDATE likes SET target_type = 'wedding' WHERE target_type = 'activity';


-- ============================================================
-- Step 2: checkin_records 表 — activity_id → wedding_id
-- ============================================================

-- 2.1 恢复 wedding_id 列
ALTER TABLE checkin_records
  ADD COLUMN IF NOT EXISTS wedding_id BIGINT DEFAULT NULL AFTER id;

-- 2.2 从 activity_id 复制数据
UPDATE checkin_records SET wedding_id = activity_id WHERE wedding_id IS NULL AND activity_id IS NOT NULL;

-- 2.3 添加旧索引
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE checkin_records ADD INDEX idx_wedding (wedding_id)',
  'SELECT ''checkin_records.idx_wedding already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2.4 删除新外键
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE checkin_records DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on checkin_records.activity_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 2.5 删除新索引
SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE checkin_records DROP INDEX idx_activity',
  'SELECT ''checkin_records.idx_activity not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @idxname = 'idx_activity_checkin_time';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE checkin_records DROP INDEX idx_activity_checkin_time',
  'SELECT ''checkin_records.idx_activity_checkin_time not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2.6 删除 activity_id 列
ALTER TABLE checkin_records DROP COLUMN IF EXISTS activity_id;

-- 2.7 恢复旧外键
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'checkin_records'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME = 'weddings';
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE checkin_records ADD CONSTRAINT fk_checkin_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id)',
  'SELECT ''FK on checkin_records.wedding_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;


-- ============================================================
-- Step 3: shake_game_players 表 — activity_id → wedding_id
-- ============================================================

-- 3.1 恢复 wedding_id 列
ALTER TABLE shake_game_players
  ADD COLUMN IF NOT EXISTS wedding_id BIGINT DEFAULT NULL AFTER id;

-- 3.2 从 activity_id 复制数据
UPDATE shake_game_players SET wedding_id = activity_id WHERE wedding_id IS NULL AND activity_id IS NOT NULL;

-- 3.3 添加旧索引
SET @idxname = 'idx_wedding';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist = 0,
  'ALTER TABLE shake_game_players ADD INDEX idx_wedding (wedding_id)',
  'SELECT ''shake_game_players.idx_wedding already exists''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3.4 删除新外键
SELECT CONSTRAINT_NAME INTO @fk_name FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players'
    AND COLUMN_NAME = 'activity_id' AND REFERENCED_TABLE_NAME IS NOT NULL
  LIMIT 1;

SET @sql = IF(@fk_name IS NOT NULL,
  CONCAT('ALTER TABLE shake_game_players DROP FOREIGN KEY ', @fk_name),
  'SELECT ''No FK on shake_game_players.activity_id, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET @fk_name = NULL;

-- 3.5 删除新索引
SET @idxname = 'idx_activity';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE shake_game_players DROP INDEX idx_activity',
  'SELECT ''shake_game_players.idx_activity not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @idxname = 'idx_activity_game_rank';
SELECT COUNT(*) INTO @exist FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players' AND INDEX_NAME = @idxname;
SET @sql = IF(@exist > 0,
  'ALTER TABLE shake_game_players DROP INDEX idx_activity_game_rank',
  'SELECT ''shake_game_players.idx_activity_game_rank not found, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3.6 删除 activity_id 列
ALTER TABLE shake_game_players DROP COLUMN IF EXISTS activity_id;

-- 3.7 恢复旧外键
SELECT COUNT(*) INTO @fk_exists FROM information_schema.KEY_COLUMN_USAGE
  WHERE TABLE_SCHEMA = @dbname AND TABLE_NAME = 'shake_game_players'
    AND COLUMN_NAME = 'wedding_id' AND REFERENCED_TABLE_NAME = 'weddings';
SET @sql = IF(@fk_exists = 0,
  'ALTER TABLE shake_game_players ADD CONSTRAINT fk_player_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id)',
  'SELECT ''FK on shake_game_players.wedding_id already exists, skip''');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;


-- ============================================================
-- Step 4: activities 表移除 city_code / location 字段
-- ============================================================
-- 注意: 仅在确定不需要这些字段时执行
-- 如果 002 迁移的字段在 activities 表中有价值，可跳过此步骤

-- 4.1 删除 city_code 列和索引（可选，默认注释掉）
-- ALTER TABLE activities DROP INDEX IF EXISTS idx_activities_city;
-- ALTER TABLE activities DROP COLUMN IF EXISTS city_code;

-- 4.2 删除 location 列（可选，默认注释掉）
-- ALTER TABLE activities DROP COLUMN IF EXISTS location;

SELECT 'Rollback 004 complete. city_code/location columns kept in activities (remove manually if needed).' AS status;


-- ============================================================
-- 回滚完成
-- ============================================================
-- 验证步骤:
-- 1. SELECT TABLE_NAME, COLUMN_NAME FROM information_schema.COLUMNS
--      WHERE TABLE_SCHEMA = DATABASE() AND COLUMN_NAME = 'activity_id'
--      AND TABLE_NAME IN ('likes', 'checkin_records', 'shake_game_players');
--    预期: 0 行（已全部恢复为 wedding_id）
--
-- 2. SELECT TABLE_NAME, COLUMN_NAME FROM information_schema.COLUMNS
--      WHERE TABLE_SCHEMA = DATABASE() AND COLUMN_NAME = 'wedding_id'
--      AND TABLE_NAME IN ('likes', 'checkin_records', 'shake_game_players');
--    预期: 3 行（已全部恢复）
-- ============================================================
