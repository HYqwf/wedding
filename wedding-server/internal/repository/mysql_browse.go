package repository

import (
	"context"
	"database/sql"
)

// mysqlBrowseRepo BrowseRepo MySQL实现
type mysqlBrowseRepo struct {
	db DBExecutor
}

var _ BrowseRepo = (*mysqlBrowseRepo)(nil)

func (r *mysqlBrowseRepo) Create(ctx context.Context, params *BrowseCreateParams) error {
	query := `INSERT INTO browse_history (user_id, target_type, target_id, wedding_id, title) VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE title = VALUES(title), created_at = NOW()`
	_, err := r.db.ExecContext(ctx, query,
		params.UserID, params.TargetType, params.TargetID, params.WeddingID, params.Title)
	return err
}

func (r *mysqlBrowseRepo) List(ctx context.Context, userID int64, page, pageSize int) ([]*BrowseRow, int64, error) {
	countQuery := `SELECT COUNT(*) FROM browse_history WHERE user_id = ?`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize

	// 获取浏览记录并尝试 JOIN 获取预览封面/内容
	query := `SELECT b.id, b.user_id, b.target_type, b.target_id, b.wedding_id, b.title, b.created_at,
		CASE
			WHEN b.target_type = 'photo' THEN (SELECT thumb_url FROM photos WHERE id = b.target_id LIMIT 1)
			WHEN b.target_type = 'wish' THEN (SELECT image_url FROM wishes WHERE id = b.target_id LIMIT 1)
			ELSE ''
		END AS cover,
		CASE
			WHEN b.target_type = 'photo' THEN COALESCE((SELECT description FROM photos WHERE id = b.target_id LIMIT 1), '')
			WHEN b.target_type = 'wish' THEN COALESCE((SELECT content FROM wishes WHERE id = b.target_id LIMIT 1), '')
			ELSE ''
		END AS content
		FROM browse_history b
		WHERE b.user_id = ?
		ORDER BY b.created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*BrowseRow
	for rows.Next() {
		var item BrowseRow
		if err := rows.Scan(&item.ID, &item.UserID, &item.TargetType, &item.TargetID,
			&item.WeddingID, &item.Title, &item.CreatedAt, &item.Cover, &item.Content); err != nil {
			return nil, 0, err
		}
		results = append(results, &item)
	}
	return results, total, rows.Err()
}

func (r *mysqlBrowseRepo) DeleteByUser(ctx context.Context, userID int64) error {
	query := `DELETE FROM browse_history WHERE user_id = ?`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

// mysqlUserStatsRepo UserStatsRepo MySQL实现
type mysqlUserStatsRepo struct {
	db DBExecutor
}

var _ UserStatsRepo = (*mysqlUserStatsRepo)(nil)

func (r *mysqlUserStatsRepo) GetUserStats(ctx context.Context, userID int64) (*UserStats, error) {
	stats := &UserStats{}

	queries := []struct {
		sql  string
		dest *int
	}{
		{`SELECT COUNT(*) FROM wedding_members WHERE user_id = ?`, &stats.WeddingCount},
		{`SELECT COUNT(*) FROM wishes WHERE user_id = ?`, &stats.WishCount},
		{`SELECT COUNT(*) FROM photos WHERE user_id = ?`, &stats.PhotoCount},
		{`SELECT COUNT(*) FROM likes WHERE user_id = ?`, &stats.LikeCount},
		{`SELECT COUNT(*) FROM collections WHERE user_id = ?`, &stats.CollectionCount},
		{`SELECT COUNT(*) FROM shake_scores WHERE user_id = ?`, &stats.GameCount},
	}

	for _, q := range queries {
		if err := r.db.QueryRowContext(ctx, q.sql, userID).Scan(q.dest); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	return stats, nil
}
