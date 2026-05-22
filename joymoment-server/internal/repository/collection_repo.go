package repository

import "context"

// LikeRepo 点赞数据访问接口
type LikeRepo interface {
	Create(ctx context.Context, targetID int64, targetType string, userID int64) error
	Delete(ctx context.Context, targetID int64, targetType string, userID int64) error
	IsLiked(ctx context.Context, targetID int64, targetType string, userID int64) (bool, error)
	Toggle(ctx context.Context, targetID int64, targetType string, userID int64) (bool, error) // 返回是否点赞
}

// CollectionRepo 收藏数据访问接口
type CollectionRepo interface {
	Create(ctx context.Context, userID, targetID int64, targetType string) error
	Delete(ctx context.Context, userID, targetID int64, targetType string) error
	List(ctx context.Context, userID int64, targetType string, page, pageSize int) ([]*CollectionRow, int64, error)
	IsCollected(ctx context.Context, userID, targetID int64, targetType string) (bool, error)
}

type CollectionRow struct {
	ID         int64
	UserID     int64
	TargetID   int64
	TargetType string
	CreatedAt  string
	// JOIN 字段 - 目标内容预览
	Title   string `json:"title"`
	Cover   string `json:"cover"`
	Content string `json:"content"`
}
