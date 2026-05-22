package service

import (
	"context"
	"fmt"

	"joymoment-server/internal/repository"
	"joymoment-server/internal/ws"
)

// WishWallService 祝福墙服务
type WishWallService struct {
	hub   *ws.Hub
	repos *repository.MySQLRepos
}

// NewWishWallService 创建祝福墙服务
func NewWishWallService(hub *ws.Hub, repos *repository.MySQLRepos) *WishWallService {
	return &WishWallService{
		hub:   hub,
		repos: repos,
	}
}

// WishWallData 祝福墙推送数据
type WishWallData struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	ImageURL  string `json:"image_url,omitempty"`
	NickName  string `json:"nick_name"`
	AvatarURL string `json:"avatar_url"`
	LikeCount int    `json:"like_count"`
	CreatedAt string `json:"created_at"`
}

// PushApprovedWish 推送已审核通过的祝福到 WebSocket
func (s *WishWallService) PushApprovedWish(ctx context.Context, wishID int64) error {
	// 获取祝福详情
	wish, err := s.repos.Wish.GetByID(ctx, wishID)
	if err != nil {
		return fmt.Errorf("获取祝福详情失败: %w", err)
	}

	// 构造推送数据
	data := &WishWallData{
		ID:        wish.ID,
		Content:   wish.Content,
		ImageURL:  wish.ImageURL,
		NickName:  wish.UserNickName.String,
		AvatarURL: wish.UserAvatar.String,
		LikeCount: wish.LikeCount,
		CreatedAt: wish.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	// 通过 WebSocket 推送（使用 ActivityID 替代 WeddingID）
	ws.PublishWish(s.hub, wish.ActivityID, data)

	return nil
}

// GetRecentWishes 获取最近的祝福（用于大屏初始化）
func (s *WishWallService) GetRecentWishes(ctx context.Context, activityID int64, limit int) ([]*WishWallData, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	wishes, _, err := s.repos.Wish.List(ctx, fmt.Sprintf("%d", activityID), "approved", 1, limit)
	if err != nil {
		return nil, fmt.Errorf("获取祝福列表失败: %w", err)
	}

	result := make([]*WishWallData, 0, len(wishes))
	for _, w := range wishes {
		result = append(result, &WishWallData{
			ID:        w.ID,
			Content:   w.Content,
			ImageURL:  w.ImageURL,
			NickName:  w.UserNickName.String,
			AvatarURL: w.UserAvatar.String,
			LikeCount: w.LikeCount,
			CreatedAt: w.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return result, nil
}
