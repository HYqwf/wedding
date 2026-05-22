package repository

import "context"

// BrowseRepo 浏览记录数据访问接口
type BrowseRepo interface {
	Create(ctx context.Context, params *BrowseCreateParams) error
	List(ctx context.Context, userID int64, page, pageSize int) ([]*BrowseRow, int64, error)
	DeleteByUser(ctx context.Context, userID int64) error
}

type BrowseCreateParams struct {
	UserID     int64
	TargetType string
	TargetID   int64
	ActivityID *int64
	Title      string
}

type BrowseRow struct {
	ID         int64
	UserID     int64
	TargetType string
	TargetID   int64
	ActivityID *int64
	Title      string
	CreatedAt  string
	// JOIN 预览字段
	Cover   string `json:"cover"`
	Content string `json:"content"`
}

// UserStatsRepo 用户统计数据访问接口
type UserStatsRepo interface {
	GetUserStats(ctx context.Context, userID int64) (*UserStats, error)
}

type UserStats struct {
	ActivityCount   int `json:"activity_count"`
	WishCount       int `json:"wish_count"`
	PhotoCount      int `json:"photo_count"`
	LikeCount       int `json:"like_count"`
	CollectionCount int `json:"collection_count"`
	GameCount       int `json:"game_count"`
}
