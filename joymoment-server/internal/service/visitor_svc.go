package service

import (
	"context"
	"fmt"

	"joymoment-server/internal/repository"
)

// VisitorService 访客服务
type VisitorService struct {
	repos       *repository.MySQLRepos
	redisClient interface{}
}

// NewVisitorService 创建访客服务
func NewVisitorService(repos *repository.MySQLRepos, redisClient interface{}) *VisitorService {
	return &VisitorService{
		repos:       repos,
		redisClient: redisClient,
	}
}

// TrackVisit 记录访问
func (s *VisitorService) TrackVisit(ctx context.Context, activityID int64, visitorID string) error {
	key := fmt.Sprintf("activity:%d:visits", activityID)
	s.incrRedis(key)
	return nil
}

// TrackLike 记录点赞
func (s *VisitorService) TrackLike(ctx context.Context, activityID int64, visitorID string) error {
	key := fmt.Sprintf("activity:%d:likes", activityID)
	s.incrRedis(key)
	return nil
}

// TrackCollect 记录收藏
func (s *VisitorService) TrackCollect(ctx context.Context, activityID int64, visitorID string) error {
	key := fmt.Sprintf("activity:%d:collects", activityID)
	s.incrRedis(key)
	return nil
}

// GetPhotos 获取访客照片列表
func (s *VisitorService) GetPhotos(ctx context.Context, activityID int64, page, pageSize int) ([]*PhotoItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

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

// GetWishes 获取访客祝福列表
func (s *VisitorService) GetWishes(ctx context.Context, activityID int64, page, pageSize int) ([]*WishItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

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

// LikePhoto 访客点赞照片
func (s *VisitorService) LikePhoto(ctx context.Context, activityID int64, photoID int64, visitorID string) error {
	// 检查照片是否存在
	_, err := s.repos.Photo.GetByID(ctx, photoID)
	if err != nil {
		return ErrPhotoNotFound
	}

	visitorUserID := s.visitorIDToUserID(visitorID)

	// 切换点赞状态
	isLiked, err := s.repos.Like.Toggle(ctx, photoID, "photo", visitorUserID)
	if err != nil {
		return fmt.Errorf("点赞操作失败: %w", err)
	}

	// 更新点赞数
	delta := 1
	if !isLiked {
		delta = -1
	}
	_ = s.repos.Photo.UpdateLikeCount(ctx, photoID, delta)

	// 记录到Redis
	if isLiked {
		_ = s.TrackLike(ctx, activityID, visitorID)
	}

	return nil
}

// CollectPhoto 访客收藏照片
func (s *VisitorService) CollectPhoto(ctx context.Context, activityID int64, photoID int64, visitorID string) error {
	// 检查照片是否存在
	_, err := s.repos.Photo.GetByID(ctx, photoID)
	if err != nil {
		return ErrPhotoNotFound
	}

	visitorUserID := s.visitorIDToUserID(visitorID)

	// 创建收藏
	err = s.repos.Collection.Create(ctx, visitorUserID, photoID, "photo")
	if err != nil {
		return fmt.Errorf("收藏失败: %w", err)
	}

	// 记录到Redis
	_ = s.TrackCollect(ctx, activityID, visitorID)

	return nil
}

// LikeWish 访客点赞祝福
func (s *VisitorService) LikeWish(ctx context.Context, activityID int64, wishID int64, visitorID string) error {
	// 检查祝福是否存在
	_, err := s.repos.Wish.GetByID(ctx, wishID)
	if err != nil {
		return ErrWishNotFound
	}

	visitorUserID := s.visitorIDToUserID(visitorID)

	// 切换点赞状态
	isLiked, err := s.repos.Like.Toggle(ctx, wishID, "wish", visitorUserID)
	if err != nil {
		return fmt.Errorf("点赞操作失败: %w", err)
	}

	// 更新点赞数
	delta := 1
	if !isLiked {
		delta = -1
	}
	_ = s.repos.Wish.UpdateLikeCount(ctx, wishID, delta)

	// 记录到Redis
	if isLiked {
		_ = s.TrackLike(ctx, activityID, visitorID)
	}

	return nil
}

// VisitorStats 访客统计
type VisitorStats struct {
	Visits   int64 `json:"visits"`
	Likes    int64 `json:"likes"`
	Collects int64 `json:"collects"`
}

// GetStats 获取访客统计
func (s *VisitorService) GetStats(ctx context.Context, activityID int64) (*VisitorStats, error) {
	visitsKey := fmt.Sprintf("activity:%d:visits", activityID)
	likesKey := fmt.Sprintf("activity:%d:likes", activityID)
	collectsKey := fmt.Sprintf("activity:%d:collects", activityID)

	return &VisitorStats{
		Visits:   s.getRedisCount(visitsKey),
		Likes:    s.getRedisCount(likesKey),
		Collects: s.getRedisCount(collectsKey),
	}, nil
}

// GetPublicActivities 获取公开活动列表
func (s *VisitorService) GetPublicActivities(ctx context.Context, activityType string, page, pageSize int) ([]*PublicActivity, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	activities, total, err := s.repos.Activity.GetPublicActivities(ctx, activityType, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取公开活动列表失败: %w", err)
	}

	result := make([]*PublicActivity, 0, len(activities))
	for _, a := range activities {
		result = append(result, &PublicActivity{
			ID:           a.ID,
			ActivityType: a.ActivityType,
			Title:        a.Title,
			Organizers:   a.Organizers,
			ActivityDate: a.ActivityDate,
			Venue:        a.Venue,
			CoverURL:     a.CoverURL,
		})
	}

	return result, total, nil
}

// GetActivityInfo 获取活动信息（访客视角）
func (s *VisitorService) GetActivityInfo(ctx context.Context, activityID int64) (*ActivityInfo, error) {
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return nil, ErrActivityNotFound
	}

	return &ActivityInfo{
		ID:           activity.ID,
		ActivityType: activity.ActivityType,
		Title:        activity.Title,
		Organizers:   activity.Organizers,
		ActivityDate: activity.ActivityDate,
		Venue:        activity.Venue,
		CoverURL:     activity.CoverURL,
		Description:  activity.Description,
		Status:       activity.Status,
		InviteCode:   activity.InviteCode,
		CreatorID:    activity.CreatorID,
		IsPublic:     activity.IsPublic,
		ShakeConfig:  activity.ShakeConfig,
		ExtraConfig:  activity.ExtraConfig,
	}, nil
}

// visitorIDToUserID 将访客ID转换为用户ID
func (s *VisitorService) visitorIDToUserID(visitorID string) int64 {
	var sum int64
	for _, c := range visitorID {
		sum = sum*31 + int64(c)
	}
	return sum
}

// incrRedis 增加Redis计数
func (s *VisitorService) incrRedis(key string) {
	if s.redisClient == nil {
		return
	}
	// TODO: 实现Redis增加计数
}

// getRedisCount 获取Redis计数
func (s *VisitorService) getRedisCount(key string) int64 {
	if s.redisClient == nil {
		return 0
	}
	// TODO: 实现Redis获取计数
	return 0
}
