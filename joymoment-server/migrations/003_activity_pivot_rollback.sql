-- ============================================================
-- JoyMoment 后端改造 — 回滚脚本 003
-- 功能: 回滚 activities 表到 weddings 表
-- 执行前务必备份数据库！
-- 建议在维护窗口期执行
-- ============================================================

-- ============================================================
-- Step 1: 删除视图 weddings（如果存在）
-- ============================================================
DROP VIEW IF EXISTS weddings;

-- ============================================================
-- Step 2: 恢复 weddings 表（从备份表恢复）
-- ============================================================
-- 方案 A: 如果有备份表 weddings_backup_20260521
-- REANAME TABLE weddings_backup_20260521 TO weddings;

-- 方案 B: 如果没有备份表，需要从 activities 表恢复（会丢失 groom_name/bride_name 字段）
-- 注意: 此方案不适用于生产环境，因为会丢失数据
-- 建议: 始终在迁移前手动备份 weddings 表

-- ============================================================
-- Step 3: 恢复子表的外键（activity_id → wedding_id）
-- ============================================================

-- 3.1 activity_members → wedding_members
RENAME TABLE activity_members TO wedding_members;

ALTER TABLE wedding_members
  ADD COLUMN wedding_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_wedding (wedding_id);

UPDATE wedding_members SET wedding_id = activity_id;

ALTER TABLE wedding_members
  DROP FOREIGN KEY fk_member_activity,
  DROP INDEX uk_activity_user,
  DROP COLUMN activity_id,
  ADD CONSTRAINT fk_member_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id),
  ADD UNIQUE INDEX uk_wedding_user (wedding_id, user_id);

-- 3.2 guests
ALTER TABLE guests
  ADD COLUMN wedding_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_wedding (wedding_id);

UPDATE guests SET wedding_id = activity_id;

ALTER TABLE guests
  DROP FOREIGN KEY fk_guest_activity,
  DROP COLUMN activity_id,
  ADD CONSTRAINT fk_guest_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id);

-- 3.3 wishes
ALTER TABLE wishes
  ADD COLUMN wedding_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_wedding_status_created (wedding_id, status, created_at);

UPDATE wishes SET wedding_id = activity_id;

ALTER TABLE wishes
  DROP FOREIGN KEY fk_wish_activity,
  DROP INDEX idx_activity_status_time,
  DROP COLUMN activity_id,
  ADD CONSTRAINT fk_wish_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id);

-- 3.4 photos
ALTER TABLE photos
  ADD COLUMN wedding_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_wedding_status_created (wedding_id, status, created_at),
  ADD INDEX idx_featured_old (wedding_id, is_featured);

UPDATE photos SET wedding_id = activity_id;

ALTER TABLE photos
  DROP FOREIGN KEY fk_photo_activity,
  DROP INDEX idx_activity_status_time,
  DROP INDEX idx_featured,
  DROP COLUMN activity_id,
  ADD CONSTRAINT fk_photo_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id);

-- 3.5 shake_games
ALTER TABLE shake_games
  ADD COLUMN wedding_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_wedding_created (wedding_id, created_at DESC);

UPDATE shake_games SET wedding_id = activity_id;

ALTER TABLE shake_games
  DROP FOREIGN KEY fk_shake_activity,
  DROP INDEX idx_activity_created,
  DROP COLUMN activity_id,
  ADD CONSTRAINT fk_shake_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id);

-- 3.6 browse_history
ALTER TABLE browse_history
  ADD COLUMN wedding_id BIGINT DEFAULT NULL AFTER target_id;

UPDATE browse_history SET wedding_id = activity_id;

ALTER TABLE browse_history
  DROP INDEX idx_activity,
  DROP COLUMN activity_id,
  ADD INDEX idx_wedding (wedding_id);

-- 恢复 target_type 中 'activity' → 'wedding'
UPDATE browse_history SET target_type = 'wedding' WHERE target_type = 'activity';

-- ============================================================
-- Step 4: 删除 activities 表（在确认 weddings 表恢复后执行）
-- ============================================================
-- DROP TABLE activities;

-- ============================================================
-- 回滚完成
-- ============================================================
-- 验证步骤:
-- 1. SELECT COUNT(*) FROM weddings; — 应与备份一致
-- 2. SELECT * FROM wedding_members LIMIT 1; — 应正常返回数据
-- 3. 检查子表外键: SELECT * FROM guests LIMIT 1; 等
-- ============================================================
