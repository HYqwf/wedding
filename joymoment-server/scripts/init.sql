-- ============================================================
-- WeddingJoy 数据库初始化脚本
-- 字符集: utf8mb4 (支持 emoji)
-- 引擎: InnoDB (支持事务)
-- ============================================================

CREATE DATABASE IF NOT EXISTS wedding_joy
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE wedding_joy;

-- ============================================================
-- 1. users 用户表
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
  id         BIGINT       PRIMARY KEY AUTO_INCREMENT,
  openid     VARCHAR(64)  NOT NULL COMMENT '微信openid',
  union_id   VARCHAR(64)  DEFAULT NULL COMMENT '微信unionid(多端互通)',
  nick_name  VARCHAR(64)  DEFAULT '' COMMENT '昵称',
  avatar_url VARCHAR(512) DEFAULT '' COMMENT '头像URL',
  phone      VARCHAR(20)  DEFAULT NULL COMMENT '手机号(明文,生产环境建议加密)',
  status     TINYINT      DEFAULT 1 COMMENT '1正常 0禁用',
  created_at DATETIME     DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE INDEX uk_openid (openid),
  INDEX idx_phone (phone),
  INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ============================================================
-- 2. weddings 婚礼表
-- ============================================================
CREATE TABLE IF NOT EXISTS weddings (
  id           BIGINT       PRIMARY KEY AUTO_INCREMENT,
  groom_name   VARCHAR(32)  NOT NULL COMMENT '新郎名',
  bride_name   VARCHAR(32)  NOT NULL COMMENT '新娘名',
  wedding_date DATE         NOT NULL COMMENT '婚礼日期',
  venue        VARCHAR(128) DEFAULT '' COMMENT '场地',
  cover_url    VARCHAR(512) DEFAULT '' COMMENT '封面图',
  description  TEXT         COMMENT '婚礼简介',
  status       VARCHAR(20)  DEFAULT 'preparing' COMMENT 'preparing/ceremony/banquet/ended',
  invite_code  VARCHAR(16)  DEFAULT NULL COMMENT '邀请码',
  creator_id   BIGINT       NOT NULL COMMENT '创建者user_id',
  is_public    TINYINT      DEFAULT 0 COMMENT '是否公开(访客可见)',
  shake_config JSON         DEFAULT NULL COMMENT '摇一摇配置',
  created_at   DATETIME     DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_creator (creator_id),
  UNIQUE INDEX uk_invite_code (invite_code),
  INDEX idx_date (wedding_date),
  INDEX idx_status (status),
  CONSTRAINT fk_wedding_creator FOREIGN KEY (creator_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='婚礼表';

-- ============================================================
-- 3. wedding_members 婚礼成员关系表 (多对多)
-- ============================================================
CREATE TABLE IF NOT EXISTS wedding_members (
  id         BIGINT      PRIMARY KEY AUTO_INCREMENT,
  wedding_id BIGINT      NOT NULL,
  user_id    BIGINT      NOT NULL,
  role       VARCHAR(20) NOT NULL COMMENT 'admin/host/guest',
  guest_id   BIGINT      DEFAULT NULL COMMENT '关联guest表ID',
  created_at DATETIME    DEFAULT CURRENT_TIMESTAMP,
  UNIQUE INDEX uk_wedding_user (wedding_id, user_id),
  INDEX idx_user (user_id),
  INDEX idx_wedding (wedding_id),
  CONSTRAINT fk_member_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id),
  CONSTRAINT fk_member_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='婚礼成员关系表';

-- ============================================================
-- 4. guests 来宾表
-- ============================================================
CREATE TABLE IF NOT EXISTS guests (
  id           BIGINT       PRIMARY KEY AUTO_INCREMENT,
  wedding_id   BIGINT       NOT NULL,
  name         VARCHAR(32)  NOT NULL,
  phone        VARCHAR(20)  DEFAULT NULL,
  table_name   VARCHAR(32)  DEFAULT '' COMMENT '桌号',
  group_name   VARCHAR(32)  DEFAULT '' COMMENT '分组',
  checked_in   TINYINT      DEFAULT 0 COMMENT '是否签到',
  checked_in_at DATETIME    DEFAULT NULL,
  invited      TINYINT      DEFAULT 1 COMMENT '是否已邀约',
  created_at   DATETIME     DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_wedding (wedding_id),
  INDEX idx_phone (phone),
  INDEX idx_wedding_checked (wedding_id, checked_in),
  CONSTRAINT fk_guest_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='来宾表';

-- ============================================================
-- 5. wishes 祝福表
-- ============================================================
CREATE TABLE IF NOT EXISTS wishes (
  id          BIGINT       PRIMARY KEY AUTO_INCREMENT,
  wedding_id  BIGINT       NOT NULL,
  user_id     BIGINT       NOT NULL,
  content     TEXT         NOT NULL COMMENT '祝福内容',
  image_url   VARCHAR(512) DEFAULT '' COMMENT '配图',
  like_count  INT          DEFAULT 0 COMMENT '点赞数',
  status      VARCHAR(20)  DEFAULT 'approved' COMMENT 'pending/approved/rejected',
  reviewed_at DATETIME     DEFAULT NULL,
  reviewed_by BIGINT       DEFAULT NULL,
  created_at  DATETIME     DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_wedding_status_time (wedding_id, status, created_at),
  INDEX idx_user (user_id),
  CONSTRAINT fk_wish_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id),
  CONSTRAINT fk_wish_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='祝福表';

-- ============================================================
-- 6. photos 照片表
-- ============================================================
CREATE TABLE IF NOT EXISTS photos (
  id          BIGINT       PRIMARY KEY AUTO_INCREMENT,
  wedding_id  BIGINT       NOT NULL,
  user_id     BIGINT       NOT NULL,
  url         VARCHAR(512) NOT NULL COMMENT '图片CDN地址',
  thumb_url   VARCHAR(512) DEFAULT '' COMMENT '缩略图',
  description VARCHAR(256) DEFAULT '' COMMENT '描述',
  like_count  INT          DEFAULT 0,
  is_featured TINYINT      DEFAULT 0 COMMENT '是否精选',
  status      VARCHAR(20)  DEFAULT 'approved' COMMENT 'pending/approved/rejected',
  reviewed_at DATETIME     DEFAULT NULL,
  reviewed_by BIGINT       DEFAULT NULL,
  created_at  DATETIME     DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_wedding_status_time (wedding_id, status, created_at),
  INDEX idx_user (user_id),
  INDEX idx_featured (wedding_id, is_featured),
  CONSTRAINT fk_photo_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id),
  CONSTRAINT fk_photo_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='照片表';

-- ============================================================
-- 7. likes 点赞表 (统一)
-- ============================================================
CREATE TABLE IF NOT EXISTS likes (
  id          BIGINT      PRIMARY KEY AUTO_INCREMENT,
  target_id   BIGINT      NOT NULL COMMENT '目标ID',
  target_type VARCHAR(20) NOT NULL COMMENT 'wish/photo',
  user_id     BIGINT      NOT NULL,
  created_at  DATETIME    DEFAULT CURRENT_TIMESTAMP,
  UNIQUE INDEX uk_target_user (target_id, target_type, user_id),
  INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='点赞表';

-- ============================================================
-- 8. shake_games 摇一摇游戏表
-- ============================================================
CREATE TABLE IF NOT EXISTS shake_games (
  id          BIGINT       PRIMARY KEY AUTO_INCREMENT,
  wedding_id  BIGINT       NOT NULL,
  status      VARCHAR(20)  DEFAULT 'waiting' COMMENT 'waiting/countdown/playing/ended',
  duration    INT          DEFAULT 10 COMMENT '游戏时长(秒)',
  max_players INT          DEFAULT 100,
  started_at  DATETIME     DEFAULT NULL,
  ended_at    DATETIME     DEFAULT NULL,
  created_at  DATETIME     DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_wedding_created (wedding_id, created_at DESC),
  CONSTRAINT fk_shake_wedding FOREIGN KEY (wedding_id) REFERENCES weddings(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='摇一摇游戏表';

-- ============================================================
-- 9. shake_scores 摇一摇成绩表
-- ============================================================
CREATE TABLE IF NOT EXISTS shake_scores (
  id          BIGINT      PRIMARY KEY AUTO_INCREMENT,
  game_id     BIGINT      NOT NULL,
  user_id     BIGINT      NOT NULL,
  shake_count INT         DEFAULT 0 COMMENT '摇动次数',
  duration    INT         DEFAULT 0 COMMENT '用时(ms)',
  rank        INT         DEFAULT 0 COMMENT '最终排名',
  created_at  DATETIME    DEFAULT CURRENT_TIMESTAMP,
  UNIQUE INDEX uk_game_user (game_id, user_id),
  INDEX idx_game_score (game_id, shake_count DESC),
  CONSTRAINT fk_score_game FOREIGN KEY (game_id) REFERENCES shake_games(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='摇一摇成绩表';

-- ============================================================
-- 10. collections 收藏表
-- ============================================================
CREATE TABLE IF NOT EXISTS collections (
  id          BIGINT      PRIMARY KEY AUTO_INCREMENT,
  user_id     BIGINT      NOT NULL,
  target_id   BIGINT      NOT NULL,
  target_type VARCHAR(20) NOT NULL COMMENT 'photo/wish',
  created_at  DATETIME    DEFAULT CURRENT_TIMESTAMP,
  UNIQUE INDEX uk_user_target (user_id, target_id, target_type),
  INDEX idx_user_time (user_id, created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='收藏表';

-- ============================================================
-- 11. browse_history 浏览记录表
-- ============================================================
CREATE TABLE IF NOT EXISTS browse_history (
  id          BIGINT      PRIMARY KEY AUTO_INCREMENT,
  user_id     BIGINT      NOT NULL,
  target_type VARCHAR(20) NOT NULL COMMENT 'photo/wish/shake/checkin/wedding',
  target_id   BIGINT      NOT NULL,
  wedding_id  BIGINT      DEFAULT NULL,
  title       VARCHAR(128) DEFAULT '',
  created_at  DATETIME    DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_time (user_id, created_at DESC),
  INDEX idx_wedding (wedding_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='浏览记录表';

-- ============================================================
-- 12. admin_logs 管理员操作日志表
-- ============================================================
CREATE TABLE IF NOT EXISTS admin_logs (
  id         BIGINT       PRIMARY KEY AUTO_INCREMENT,
  user_id    BIGINT       NOT NULL COMMENT '操作人user_id',
  action     VARCHAR(64)  NOT NULL COMMENT '操作类型',
  target     VARCHAR(64)  DEFAULT '' COMMENT '操作对象',
  detail     TEXT         COMMENT '操作详情',
  ip         VARCHAR(45)  DEFAULT '' COMMENT '操作IP',
  created_at DATETIME     DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user (user_id),
  INDEX idx_action (action),
  INDEX idx_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员操作日志';
