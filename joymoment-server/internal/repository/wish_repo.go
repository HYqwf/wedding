package repository

import (
	"context"
	"database/sql"
	"time"
)

// WishRepo 祝福数据访问接口
type WishRepo interface {
	Create(ctx context.Context, params *WishCreateParams) (int64, error)
	GetByID(ctx context.Context, id int64) (*WishRow, error)
	List(ctx context.Context, activityID string, status string, page, pageSize int) ([]*WishRow, int64, error)
	UpdateLikeCount(ctx context.Context, id int64, delta int) error
	UpdateStatus(ctx context.Context, id int64, status string, reviewedBy int64) error
	BatchUpdateStatus(ctx context.Context, ids []int64, status string, reviewedBy int64) error
	Delete(ctx context.Context, id int64) error
	CountByActivity(ctx context.Context, activityID int64) (int64, error)
}

type WishCreateParams struct {
	ActivityID int64
	UserID     int64
	Content    string
	ImageURL   string
}

type WishRow struct {
	ID         int64
	ActivityID int64
	UserID     int64
	Content    string
	ImageURL   string
	LikeCount  int
	Status     string
	ReviewedAt *time.Time
	ReviewedBy sql.NullInt64
	CreatedAt  time.Time
	// JOIN 字段
	UserNickName sql.NullString
	UserAvatar   sql.NullString
}
