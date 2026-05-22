package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/repository"
)

var (
	// ErrWishNotFound 祝福不存在
	ErrWishNotFound = errors.New("祝福不存在")
	// ErrWishContentEmpty 祝福内容为空
	ErrWishContentEmpty = errors.New("祝福内容不能为空")
	// ErrWishContentTooLong 祝福内容过长
	ErrWishContentTooLong = errors.New("祝福内容过长")
)

// WishService 祝福服务
type WishService struct {
	repos *repository.MySQLRepos
}

// NewWishService 创建祝福服务
func NewWishService(repos *repository.MySQLRepos) *WishService {
	return &WishService{repos: repos}
}

// CreateWishParams 创建祝福参数
type CreateWishParams struct {
	ActivityID int64  `json:"activity_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
	ImageURL   string `json:"image_url"`
}

// Create 发送祝福
func (s *WishService) Create(ctx context.Context, userID int64, params *CreateWishParams) (int64, error) {
	if params.Content == "" {
		return 0, ErrWishContentEmpty
	}
	if len(params.Content) > 500 {
		return 0, ErrWishContentTooLong
	}

	createParams := &repository.WishCreateParams{
		ActivityID: params.ActivityID,
		UserID:     userID,
		Content:    params.Content,
		ImageURL:   params.ImageURL,
	}

	wishID, err := s.repos.Wish.Create(ctx, createParams)
	if err != nil {
		return 0, fmt.Errorf("发送祝福失败: %w", err)
	}

	return wishID, nil
}

// WishItem 祝福项
type WishItem struct {
	ID         int64  `json:"id"`
	ActivityID int64  `json:"activity_id"`
	UserID     int64  `json:"user_id"`
	Content    string `json:"content"`
	ImageURL   string `json:"image_url"`
	LikeCount  int    `json:"like_count"`
	Status     string `json:"status"`
	NickName   string `json:"nick_name"`
	AvatarURL  string `json:"avatar_url"`
	CreatedAt  string `json:"created_at"`
}

// List 获取祝福列表
func (s *WishService) List(ctx context.Context, activityID int64, page, pageSize int) ([]*WishItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	// 只获取已审核通过的祝福
	wishes, total, err := s.repos.Wish.List(ctx, fmt.Sprintf("%d", activityID), "approved", page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取祝福列表失败: %w", err)
	}

	result := make([]*WishItem, 0, len(wishes))
	for _, w := range wishes {
		result = append(result, &WishItem{
			ID:         w.ID,
			ActivityID: w.ActivityID,
			UserID:     w.UserID,
			Content:    w.Content,
			ImageURL:   w.ImageURL,
			LikeCount:  w.LikeCount,
			Status:     w.Status,
			NickName:   w.UserNickName.String,
			AvatarURL:  w.UserAvatar.String,
			CreatedAt:  w.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return result, total, nil
}

// ToggleLike 点赞/取消点赞
func (s *WishService) ToggleLike(ctx context.Context, userID int64, wishID int64) (bool, error) {
	// 检查祝福是否存在
	_, err := s.repos.Wish.GetByID(ctx, wishID)
	if err != nil {
		return false, ErrWishNotFound
	}

	// 切换点赞状态
	isLiked, err := s.repos.Like.Toggle(ctx, wishID, "wish", userID)
	if err != nil {
		return false, fmt.Errorf("点赞操作失败: %w", err)
	}

	// 更新点赞数
	delta := 1
	if !isLiked {
		delta = -1
	}
	_ = s.repos.Wish.UpdateLikeCount(ctx, wishID, delta)

	return isLiked, nil
}

// GetByID 获取祝福详情
func (s *WishService) GetByID(ctx context.Context, wishID int64) (*WishItem, error) {
	wish, err := s.repos.Wish.GetByID(ctx, wishID)
	if err != nil {
		return nil, ErrWishNotFound
	}

	return &WishItem{
		ID:         wish.ID,
		ActivityID: wish.ActivityID,
		UserID:     wish.UserID,
		Content:    wish.Content,
		ImageURL:   wish.ImageURL,
		LikeCount:  wish.LikeCount,
		Status:     wish.Status,
		NickName:   wish.UserNickName.String,
		AvatarURL:  wish.UserAvatar.String,
		CreatedAt:  wish.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// IsLiked 检查用户是否点赞
func (s *WishService) IsLiked(ctx context.Context, userID int64, wishID int64) (bool, error) {
	return s.repos.Like.IsLiked(ctx, wishID, "wish", userID)
}
