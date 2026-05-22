-- ============================================================
-- JoyMoment 后端改造 — 迁移脚本 003
-- 功能: 创建 activities 表并迁移数据，weddings 保留为 VIEW
-- 执行前务必备份数据库！
-- 建议在维护窗口期执行
-- ============================================================

-- ============================================================
-- Step 1: 创建 activities 表（完整 DDL）
-- ============================================================
CREATE TABLE IF NOT EXISTS activities (
  id              BIGINT       PRIMARY KEY AUTO_INCREMENT,
  activity_type   VARCHAR(20)  NOT NULL DEFAULT 'wedding' COMMENT '活动类型: birthday/anniversary/graduation/wedding',
  title           VARCHAR(128) NOT NULL DEFAULT '' COMMENT '活动标题(如"小明的18岁生日")',
  organizers      JSON         NOT NULL COMMENT '主办方信息JSON,按activity_type结构不同',
  activity_date   DATE         NOT NULL COMMENT '活动日期',
  venue           VARCHAR(128) DEFAULT '' COMMENT '场地',
  cover_url       VARCHAR(512) DEFAULT '' COMMENT '封面图',
  description     TEXT         COMMENT '活动简介',
  status          VARCHAR(20)  DEFAULT 'draft' COMMENT 'draft/upcoming/ongoing/ended',
  invite_code     VARCHAR(16)  DEFAULT NULL COMMENT '邀请码',
  creator_id      BIGINT       NOT NULL COMMENT '创建者user_id',
  is_public       TINYINT      DEFAULT 0 COMMENT '是否公开',
  shake_config    JSON         DEFAULT NULL COMMENT '摇一摇配置',
  extra_config    JSON         DEFAULT NULL COMMENT '活动类型特化配置(如升学宴谢师宴详情)',
  created_at      DATETIME     DEFAULT CURRENT_TIMESTAMP,
  updated_at      DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at      DATETIME     DEFAULT NULL COMMENT '软删除',
  INDEX idx_creator (creator_id),
  INDEX idx_type (activity_type),
  INDEX idx_date (activity_date),
  INDEX idx_status (status),
  INDEX idx_deleted (deleted_at),
  UNIQUE INDEX uk_invite_code (invite_code),
  CONSTRAINT fk_activity_creator FOREIGN KEY (creator_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动表(原weddings)';

-- ============================================================
-- Step 2: 数据迁移 — INSERT INTO activities SELECT FROM weddings
-- ============================================================
-- 注意: 此步骤需要在 weddings 表还存在的情况下执行
-- 先备份 weddings 表（可选，建议手动执行）
-- CREATE TABLE weddings_backup_20260521 AS SELECT * FROM weddings;

INSERT INTO activities (
  id,
  activity_type,
  title,
  organizers,
  activity_date,
  venue,
  cover_url,
  description,
  status,
  invite_code,
  creator_id,
  is_public,
  shake_config,
  created_at,
  updated_at,
  deleted_at
)
SELECT
  id,
  'wedding' AS activity_type,
  CONCAT(IFNULL(groom_name, ''), ' & ', IFNULL(bride_name, ''), ' 的婚礼') AS title,
  JSON_OBJECT(
    '__schema', 'v1',
    'primary', JSON_ARRAY(
      JSON_OBJECT('role', 'groom', 'label', '新郎', 'name', IFNULL(groom_name, '')),
      JSON_OBJECT('role', 'bride', 'label', '新娘', 'name', IFNULL(bride_name, ''))
    ),
    'tag', '新婚'
  ) AS organizers,
  wedding_date AS activity_date,
  venue,
  cover_url,
  description,
  CASE
    WHEN status = 'preparing' THEN 'upcoming'
    WHEN status IN ('ceremony', 'banquet') THEN 'ongoing'
    WHEN status = 'ended' THEN 'ended'
    ELSE 'draft'
  END AS status,
  invite_code,
  creator_id,
  is_public,
  shake_config,
  created_at,
  updated_at,
  deleted_at
FROM weddings;

-- ============================================================
-- Step 3: 重命名子表外键 (wedding_id → activity_id)
-- ============================================================

-- 3.1 activity_members（原 wedding_members）
RENAME TABLE wedding_members TO activity_members;

ALTER TABLE activity_members
  ADD COLUMN activity_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_activity (activity_id);

-- 更新 activity_id = wedding_id
UPDATE activity_members SET activity_id = wedding_id;

-- 删除旧的 wedding_id 列和索引、外键
ALTER TABLE activity_members
  DROP FOREIGN KEY fk_member_wedding,
  DROP INDEX uk_wedding_user,
  DROP COLUMN wedding_id,
  ADD CONSTRAINT fk_member_activity FOREIGN KEY (activity_id) REFERENCES activities(id),
  ADD UNIQUE INDEX uk_activity_user (activity_id, user_id);

-- 3.2 guests
ALTER TABLE guests
  ADD COLUMN activity_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_activity (activity_id);

UPDATE guests SET activity_id = wedding_id;

ALTER TABLE guests
  DROP FOREIGN KEY fk_guest_wedding,
  DROP COLUMN wedding_id,
  ADD CONSTRAINT fk_guest_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 3.3 wishes
ALTER TABLE wishes
  ADD COLUMN activity_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_activity_status_created (activity_id, status, created_at);

UPDATE wishes SET activity_id = wedding_id;

ALTER TABLE wishes
  DROP FOREIGN KEY fk_wish_wedding,
  DROP INDEX idx_wedding_status_time,
  DROP COLUMN wedding_id,
  ADD CONSTRAINT fk_wish_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 3.4 photos
ALTER TABLE photos
  ADD COLUMN activity_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_activity_status_created (activity_id, status, created_at),
  ADD INDEX idx_featured_new (activity_id, is_featured);

UPDATE photos SET activity_id = wedding_id;

ALTER TABLE photos
  DROP FOREIGN KEY fk_photo_wedding,
  DROP INDEX idx_wedding_status_time,
  DROP INDEX idx_featured,
  DROP COLUMN wedding_id,
  ADD CONSTRAINT fk_photo_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 3.5 shake_games
ALTER TABLE shake_games
  ADD COLUMN activity_id BIGINT NOT NULL AFTER id,
  ADD INDEX idx_activity_created (activity_id, created_at DESC);

UPDATE shake_games SET activity_id = wedding_id;

ALTER TABLE shake_games
  DROP FOREIGN KEY fk_shake_wedding,
  DROP INDEX idx_wedding_created,
  DROP COLUMN wedding_id,
  ADD CONSTRAINT fk_shake_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 3.6 browse_history
ALTER TABLE browse_history
  ADD COLUMN activity_id BIGINT DEFAULT NULL AFTER target_id;

UPDATE browse_history SET activity_id = wedding_id;

ALTER TABLE browse_history
  DROP INDEX idx_wedding,
  DROP COLUMN wedding_id,
  ADD INDEX idx_activity (activity_id);

-- 更新 target_type 中 'wedding' → 'activity'
UPDATE browse_history SET target_type = 'activity' WHERE target_type = 'wedding';

-- ============================================================
-- Step 4: 创建视图 weddings AS SELECT * FROM activities（向后兼容）
-- ============================================================

-- 先删除 weddings 表（已备份）
-- 注意: 如果担心数据丢失，可以先 RENAME 而不是 DROP
RENAME TABLE weddings TO weddings_backup_20260521;

CREATE VIEW weddings AS SELECT * FROM activities;

-- ============================================================
-- Step 5: 更新其他表的 target_type 枚举值（如果需要）
-- ============================================================
-- 注意: collections 和 likes 表使用 target_type = 'wish' 或 'photo'
-- 这些不需要更改，因为 wishes 表名未变

-- ============================================================
-- 迁移完成
-- ============================================================
-- 验证步骤:
-- 1. SELECT COUNT(*) FROM activities; — 应与 SELECT COUNT(*) FROM weddings_backup_20260521; 一致
-- 2. SELECT * FROM weddings LIMIT 1; — 应正常返回数据（通过视图）
-- 3. 检查子表: SELECT COUNT(*) FROM activity_members; 等
-- ============================================================
