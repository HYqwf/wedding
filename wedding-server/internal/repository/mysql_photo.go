package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// mysqlPhotoRepo PhotoRepo MySQL实现
type mysqlPhotoRepo struct {
	db DBExecutor
}

var _ PhotoRepo = (*mysqlPhotoRepo)(nil)

func (r *mysqlPhotoRepo) Create(ctx context.Context, params *PhotoCreateParams) (int64, error) {
	query := `INSERT INTO photos (activity_id, user_id, url, thumb_url, description) VALUES (?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		params.ActivityID, params.UserID, params.URL, params.ThumbURL, params.Description)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlPhotoRepo) GetByID(ctx context.Context, id int64) (*PhotoRow, error) {
	query := `SELECT p.id, p.activity_id, p.user_id, p.url, p.thumb_url, p.description, p.like_count,
		p.is_featured, p.status, p.reviewed_at, p.reviewed_by, p.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM photos p
		LEFT JOIN users u ON p.user_id = u.id
		WHERE p.id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanPhotoRow(row)
}

func (r *mysqlPhotoRepo) List(ctx context.Context, activityID string, status string, featuredOnly bool, page, pageSize int) ([]*PhotoRow, int64, error) {
	var args []interface{}
	whereClause := "WHERE p.activity_id = ?"
	args = append(args, activityID)

	if status != "" && status != "all" {
		whereClause += " AND p.status = ?"
		args = append(args, status)
	}
	if featuredOnly {
		whereClause += " AND p.is_featured = 1"
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM photos p %s`, whereClause)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`SELECT p.id, p.activity_id, p.user_id, p.url, p.thumb_url, p.description, p.like_count,
		p.is_featured, p.status, p.reviewed_at, p.reviewed_by, p.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM photos p
		LEFT JOIN users u ON p.user_id = u.id
		%s
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?`, whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*PhotoRow
	for rows.Next() {
		item, err := scanPhotoRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlPhotoRepo) UpdateLikeCount(ctx context.Context, id int64, delta int) error {
	query := `UPDATE photos SET like_count = like_count + ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, delta, id)
	return err
}

func (r *mysqlPhotoRepo) UpdateStatus(ctx context.Context, id int64, status string, reviewedBy int64) error {
	query := `UPDATE photos SET status = ?, reviewed_at = NOW(), reviewed_by = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, reviewedBy, id)
	return err
}

func (r *mysqlPhotoRepo) SetFeatured(ctx context.Context, id int64, featured int8) error {
	query := `UPDATE photos SET is_featured = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, featured, id)
	return err
}

func (r *mysqlPhotoRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM photos WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mysqlPhotoRepo) CountByActivity(ctx context.Context, activityID int64) (int64, error) {
	query := `SELECT COUNT(*) FROM photos WHERE activity_id = ? AND status = 'approved'`
	var count int64
	err := r.db.QueryRowContext(ctx, query, activityID).Scan(&count)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return count, err
}

func (r *mysqlPhotoRepo) GetStats(ctx context.Context, activityID int64) (*PhotoStats, error) {
	stats := &PhotoStats{}

	queries := []struct {
		sql  string
		dest *int64
	}{
		{`SELECT COUNT(*) FROM photos WHERE activity_id = ? AND status = 'approved'`, &stats.Total},
		{`SELECT COUNT(*) FROM photos WHERE activity_id = ? AND is_featured = 1 AND status = 'approved'`, &stats.Featured},
		{`SELECT COALESCE(SUM(like_count), 0) FROM photos WHERE activity_id = ?`, &stats.TotalLikes},
	}

	for _, q := range queries {
		if err := r.db.QueryRowContext(ctx, q.sql, activityID).Scan(q.dest); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	return stats, nil
}

func scanPhotoRow(row *sql.Row) (*PhotoRow, error) {
	var p PhotoRow
	err := row.Scan(&p.ID, &p.ActivityID, &p.UserID, &p.URL, &p.ThumbURL, &p.Description, &p.LikeCount,
		&p.IsFeatured, &p.Status, &p.ReviewedAt, &p.ReviewedBy, &p.CreatedAt, &p.UserNickName, &p.UserAvatar)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func scanPhotoRowFromRows(rows *sql.Rows) (*PhotoRow, error) {
	var p PhotoRow
	err := rows.Scan(&p.ID, &p.ActivityID, &p.UserID, &p.URL, &p.ThumbURL, &p.Description, &p.LikeCount,
		&p.IsFeatured, &p.Status, &p.ReviewedAt, &p.ReviewedBy, &p.CreatedAt, &p.UserNickName, &p.UserAvatar)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
