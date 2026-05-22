-- 软删除迁移: 添加 deleted_at 字段
-- 执行时间: 2026-05-18

-- 1. weddings 表添加软删除
ALTER TABLE weddings 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_weddings_deleted (deleted_at);

-- 2. wedding_members 表添加软删除
ALTER TABLE wedding_members 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_wedding_members_deleted (deleted_at);

-- 3. guests 表添加软删除
ALTER TABLE guests 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_guests_deleted (deleted_at);

-- 4. wishes 表添加软删除
ALTER TABLE wishes 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_wishes_deleted (deleted_at);

-- 5. photos 表添加软删除
ALTER TABLE photos 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_photos_deleted (deleted_at);

-- 6. shake_games 表添加软删除 (可选)
ALTER TABLE shake_games 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_shake_games_deleted (deleted_at);

-- 7. shake_scores 表添加软删除 (可选)
ALTER TABLE shake_scores 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_shake_scores_deleted (deleted_at);

-- 8. likes 表添加软删除 (可选)
ALTER TABLE likes 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_likes_deleted (deleted_at);

-- 9. collections 表添加软删除 (可选)
ALTER TABLE collections 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_collections_deleted (deleted_at);

-- 10. browse_history 表添加软删除 (可选)
ALTER TABLE browse_history 
ADD COLUMN deleted_at DATETIME NULL DEFAULT NULL,
ADD INDEX idx_browse_history_deleted (deleted_at);
