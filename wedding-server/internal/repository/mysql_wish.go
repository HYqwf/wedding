package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// mysqlWishRepo WishRepo MySQL实现
type mysqlWishRepo struct {
	db DBExecutor
}

var _ WishRepo = (*mysqlWishRepo)(nil)

func (r *mysqlWishRepo) Create(ctx context.Context, params *WishCreateParams) (int64, error) {
	query := `INSERT INTO wishes (activity_id, user_id, content, image_url) VALUES (?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		params.ActivityID, params.UserID, params.Content, params.ImageURL)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlWishRepo) GetByID(ctx context.Context, id int64) (*WishRow, error) {
	query := `SELECT w.id, w.activity_id, w.user_id, w.content, w.image_url, w.like_count, w.status,
		w.reviewed_at, w.reviewed_by, w.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM wishes w
		LEFT JOIN users u ON w.user_id = u.id
		WHERE w.id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanWishRow(row)
}

func (r *mysqlWishRepo) List(ctx context.Context, activityID string, status string, page, pageSize int) ([]*WishRow, int64, error) {
	var args []interface{}
	whereClause := "WHERE w.activity_id = ?"
	args = append(args, activityID)

	if status != "" && status != "all" {
		whereClause += " AND w.status = ?"
		args = append(args, status)
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM wishes w %s`, whereClause)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`SELECT w.id, w.activity_id, w.user_id, w.content, w.image_url, w.like_count, w.status,
		w.reviewed_at, w.reviewed_by, w.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM wishes w
		LEFT JOIN users u ON w.user_id = u.id
		%s
		ORDER BY w.created_at DESC
		LIMIT ? OFFSET ?`, whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*WishRow
	for rows.Next() {
		item, err := scanWishRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlWishRepo) UpdateLikeCount(ctx context.Context, id int64, delta int) error {
	query := `UPDATE wishes SET like_count = like_count + ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, delta, id)
	return err
}

func (r *mysqlWishRepo) UpdateStatus(ctx context.Context, id int64, status string, reviewedBy int64) error {
	query := `UPDATE wishes SET status = ?, reviewed_at = NOW(), reviewed_by = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, reviewedBy, id)
	return err
}

func (r *mysqlWishRepo) BatchUpdateStatus(ctx context.Context, ids []int64, status string, reviewedBy int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, 0, len(ids)+3)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	args = append(args, status, reviewedBy)

	query := fmt.Sprintf(`UPDATE wishes SET status = ?, reviewed_at = NOW(), reviewed_by = ? WHERE id IN (%s)`,
		strings.Join(placeholders, ","))
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *mysqlWishRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM wishes WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mysqlWishRepo) CountByActivity(ctx context.Context, activityID int64) (int64, error) {
	query := `SELECT COUNT(*) FROM wishes WHERE activity_id = ? AND status = 'approved'`
	var count int64
	err := r.db.QueryRowContext(ctx, query, activityID).Scan(&count)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return count, err
}

func scanWishRow(row *sql.Row) (*WishRow, error) {
	var w WishRow
	err := row.Scan(&w.ID, &w.ActivityID, &w.UserID, &w.Content, &w.ImageURL, &w.LikeCount, &w.Status,
		&w.ReviewedAt, &w.ReviewedBy, &w.CreatedAt, &w.UserNickName, &w.UserAvatar)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func scanWishRowFromRows(rows *sql.Rows) (*WishRow, error) {
	var w WishRow
	err := rows.Scan(&w.ID, &w.ActivityID, &w.UserID, &w.Content, &w.ImageURL, &w.LikeCount, &w.Status,
		&w.ReviewedAt, &w.ReviewedBy, &w.CreatedAt, &w.UserNickName, &w.UserAvatar)
	if err != nil {
		return nil, err
	}
	return &w, nil
}
