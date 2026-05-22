package repository

import (
	"context"
	"database/sql"
	"time"
)

// PhotoRepo 照片数据访问接口
type PhotoRepo interface {
	Create(ctx context.Context, params *PhotoCreateParams) (int64, error)
	GetByID(ctx context.Context, id int64) (*PhotoRow, error)
	List(ctx context.Context, activityID string, status string, featuredOnly bool, page, pageSize int) ([]*PhotoRow, int64, error)
	UpdateLikeCount(ctx context.Context, id int64, delta int) error
	UpdateStatus(ctx context.Context, id int64, status string, reviewedBy int64) error
	SetFeatured(ctx context.Context, id int64, featured int8) error
	Delete(ctx context.Context, id int64) error
	CountByActivity(ctx context.Context, activityID int64) (int64, error)
	GetStats(ctx context.Context, activityID int64) (*PhotoStats, error)
}

type PhotoCreateParams struct {
	ActivityID  int64
	UserID      int64
	URL         string
	ThumbURL    string
	Description string
}

type PhotoRow struct {
	ID          int64
	ActivityID  int64
	UserID      int64
	URL         string
	ThumbURL    string
	Description string
	LikeCount   int
	IsFeatured  int8
	Status      string
	ReviewedAt  *time.Time
	ReviewedBy  sql.NullInt64
	CreatedAt   time.Time
	// JOIN 字段
	UserNickName sql.NullString
	UserAvatar   sql.NullString
}

type PhotoStats struct {
	Total     int64 `json:"total"`
	Featured  int64 `json:"featured"`
	TotalLikes int64 `json:"total_likes"`
}
