package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/repository"
)

var (
	// ErrPhotoNotFound 照片不存在
	ErrPhotoNotFound = errors.New("照片不存在")
	// ErrPhotoURLInvalid 照片URL无效
	ErrPhotoURLInvalid = errors.New("无效的照片URL")
)

// PhotoService 照片服务
type PhotoService struct {
	repos *repository.MySQLRepos
}

// NewPhotoService 创建照片服务
func NewPhotoService(repos *repository.MySQLRepos) *PhotoService {
	return &PhotoService{repos: repos}
}

// UploadPhotoParams 上传照片参数
type UploadPhotoParams struct {
	ActivityID  int64  `json:"activity_id" binding:"required"`
	URL         string `json:"url" binding:"required"`
	ThumbURL    string `json:"thumb_url"`
	Description string `json:"description"`
}

// Upload 上传照片
func (s *PhotoService) Upload(ctx context.Context, userID int64, params *UploadPhotoParams) (int64, string, error) {
	if params.URL == "" {
		return 0, "", ErrPhotoURLInvalid
	}

	createParams := &repository.PhotoCreateParams{
		ActivityID:  params.ActivityID,
		UserID:      userID,
		URL:         params.URL,
		ThumbURL:    params.ThumbURL,
		Description: params.Description,
	}

	photoID, err := s.repos.Photo.Create(ctx, createParams)
	if err != nil {
		return 0, "", fmt.Errorf("上传照片失败: %w", err)
	}

	return photoID, params.URL, nil
}

// PhotoItem 照片项
type PhotoItem struct {
	ID          int64  `json:"id"`
	ActivityID  int64  `json:"activity_id"`
	UserID      int64  `json:"user_id"`
	URL         string `json:"url"`
	ThumbURL    string `json:"thumb_url"`
	Description string `json:"description"`
	LikeCount   int    `json:"like_count"`
	IsFeatured  int8   `json:"is_featured"`
	Status      string `json:"status"`
	NickName    string `json:"nick_name"`
	AvatarURL   string `json:"avatar_url"`
	CreatedAt   string `json:"created_at"`
}

// List 获取照片列表
func (s *PhotoService) List(ctx context.Context, activityID int64, page, pageSize int) ([]*PhotoItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	// 只获取已审核通过的照片
	photos, total, err := s.repos.Photo.List(ctx, fmt.Sprintf("%d", activityID), "approved", false, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取照片列表失败: %w", err)
	}

	result := make([]*PhotoItem, 0, len(photos))
	for _, p := range photos {
		result = append(result, &PhotoItem{
			ID:          p.ID,
			ActivityID:  p.ActivityID,
			UserID:      p.UserID,
			URL:         p.URL,
			ThumbURL:    p.ThumbURL,
			Description: p.Description,
			LikeCount:   p.LikeCount,
			IsFeatured:  p.IsFeatured,
			Status:      p.Status,
			NickName:    p.UserNickName.String,
			AvatarURL:   p.UserAvatar.String,
			CreatedAt:   p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return result, total, nil
}

// ToggleLike 点赞/取消点赞
func (s *PhotoService) ToggleLike(ctx context.Context, userID int64, photoID int64) (bool, error) {
	// 检查照片是否存在
	_, err := s.repos.Photo.GetByID(ctx, photoID)
	if err != nil {
		return false, ErrPhotoNotFound
	}

	// 切换点赞状态
	isLiked, err := s.repos.Like.Toggle(ctx, photoID, "photo", userID)
	if err != nil {
		return false, fmt.Errorf("点赞操作失败: %w", err)
	}

	// 更新点赞数
	delta := 1
	if !isLiked {
		delta = -1
	}
	_ = s.repos.Photo.UpdateLikeCount(ctx, photoID, delta)

	return isLiked, nil
}

// GetStats 获取照片统计
func (s *PhotoService) GetStats(ctx context.Context, activityID int64) (*PhotoStatsResult, error) {
	stats, err := s.repos.Photo.GetStats(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("获取照片统计失败: %w", err)
	}

	return &PhotoStatsResult{
		Total:      stats.Total,
		Featured:   stats.Featured,
		TotalLikes: stats.TotalLikes,
	}, nil
}

// PhotoStatsResult 照片统计结果
type PhotoStatsResult struct {
	Total      int64 `json:"total"`
	Featured   int64 `json:"featured"`
	TotalLikes int64 `json:"total_likes"`
}

// GetByID 获取照片详情
func (s *PhotoService) GetByID(ctx context.Context, photoID int64) (*PhotoItem, error) {
	photo, err := s.repos.Photo.GetByID(ctx, photoID)
	if err != nil {
		return nil, ErrPhotoNotFound
	}

	return &PhotoItem{
		ID:          photo.ID,
		ActivityID:  photo.ActivityID,
		UserID:      photo.UserID,
		URL:         photo.URL,
		ThumbURL:    photo.ThumbURL,
		Description: photo.Description,
		LikeCount:   photo.LikeCount,
		IsFeatured:  photo.IsFeatured,
		Status:      photo.Status,
		NickName:    photo.UserNickName.String,
		AvatarURL:   photo.UserAvatar.String,
		CreatedAt:   photo.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// IsLiked 检查用户是否点赞
func (s *PhotoService) IsLiked(ctx context.Context, userID int64, photoID int64) (bool, error) {
	return s.repos.Like.IsLiked(ctx, photoID, "photo", userID)
}
