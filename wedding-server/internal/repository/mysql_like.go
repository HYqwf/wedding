package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// mysqlLikeRepo LikeRepo MySQL实现
type mysqlLikeRepo struct {
	db DBExecutor
}

var _ LikeRepo = (*mysqlLikeRepo)(nil)

func (r *mysqlLikeRepo) Create(ctx context.Context, targetID int64, targetType string, userID int64) error {
	query := `INSERT INTO likes (target_id, target_type, user_id) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE target_id = target_id`
	_, err := r.db.ExecContext(ctx, query, targetID, targetType, userID)
	return err
}

func (r *mysqlLikeRepo) Delete(ctx context.Context, targetID int64, targetType string, userID int64) error {
	query := `DELETE FROM likes WHERE target_id = ? AND target_type = ? AND user_id = ?`
	_, err := r.db.ExecContext(ctx, query, targetID, targetType, userID)
	return err
}

func (r *mysqlLikeRepo) IsLiked(ctx context.Context, targetID int64, targetType string, userID int64) (bool, error) {
	query := `SELECT COUNT(*) FROM likes WHERE target_id = ? AND target_type = ? AND user_id = ?`
	var count int
	err := r.db.QueryRowContext(ctx, query, targetID, targetType, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *mysqlLikeRepo) Toggle(ctx context.Context, targetID int64, targetType string, userID int64) (bool, error) {
	liked, err := r.IsLiked(ctx, targetID, targetType, userID)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	if liked {
		if err := r.Delete(ctx, targetID, targetType, userID); err != nil {
			return false, err
		}
		return false, nil
	}
	if err := r.Create(ctx, targetID, targetType, userID); err != nil {
		return false, err
	}
	return true, nil
}

// mysqlCollectionRepo CollectionRepo MySQL实现
type mysqlCollectionRepo struct {
	db DBExecutor
}

var _ CollectionRepo = (*mysqlCollectionRepo)(nil)

func (r *mysqlCollectionRepo) Create(ctx context.Context, userID, targetID int64, targetType string) error {
	query := `INSERT INTO collections (user_id, target_id, target_type) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE user_id = user_id`
	_, err := r.db.ExecContext(ctx, query, userID, targetID, targetType)
	return err
}

func (r *mysqlCollectionRepo) Delete(ctx context.Context, userID, targetID int64, targetType string) error {
	query := `DELETE FROM collections WHERE user_id = ? AND target_id = ? AND target_type = ?`
	_, err := r.db.ExecContext(ctx, query, userID, targetID, targetType)
	return err
}

func (r *mysqlCollectionRepo) List(ctx context.Context, userID int64, targetType string, page, pageSize int) ([]*CollectionRow, int64, error) {
	var args []interface{}
	whereClause := "WHERE c.user_id = ?"
	args = append(args, userID)

	if targetType != "" && targetType != "all" {
		whereClause += " AND c.target_type = ?"
		args = append(args, targetType)
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM collections c %s`, whereClause)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize

	var contentSQL string
	if targetType == "photo" || targetType == "" {
		contentSQL = `SELECT p.url, p.thumb_url, COALESCE(p.description, '')
			FROM photos p WHERE p.id = c.target_id`
	} else if targetType == "wish" {
		contentSQL = `SELECT '', '', w.content
			FROM wishes w WHERE w.id = c.target_id`
	}

	query := fmt.Sprintf(`SELECT c.id, c.user_id, c.target_id, c.target_type, c.created_at,
		%s AS title, %s AS cover, %s AS content
		FROM collections c
		%s
		ORDER BY c.created_at DESC
		LIMIT ? OFFSET ?`,
		// title: use cover URL as title placeholder
		`(SELECT p.thumb_url FROM photos p WHERE p.id = c.target_id LIMIT 1)`,
		`(SELECT p.thumb_url FROM photos p WHERE p.id = c.target_id LIMIT 1)`,
		contentSQL,
		whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*CollectionRow
	for rows.Next() {
		var item CollectionRow
		if err := rows.Scan(&item.ID, &item.UserID, &item.TargetID, &item.TargetType, &item.CreatedAt,
			&item.Title, &item.Cover, &item.Content); err != nil {
			return nil, 0, err
		}
		results = append(results, &item)
	}
	return results, total, rows.Err()
}

func (r *mysqlCollectionRepo) IsCollected(ctx context.Context, userID, targetID int64, targetType string) (bool, error) {
	query := `SELECT COUNT(*) FROM collections WHERE user_id = ? AND target_id = ? AND target_type = ?`
	var count int
	err := r.db.QueryRowContext(ctx, query, userID, targetID, targetType).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
