package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/repository"
)

var (
	// ErrNicknameEmpty 昵称为空
	ErrNicknameEmpty = errors.New("昵称不能为空")
	// ErrPhoneInvalid 手机号无效
	ErrPhoneInvalid = errors.New("无效的手机号")
	// ErrAvatarURLInvalid 头像URL无效
	ErrAvatarURLInvalid = errors.New("无效的头像URL")
)

// UserService 用户服务
type UserService struct {
	repos *repository.MySQLRepos
}

// NewUserService 创建用户服务
func NewUserService(repos *repository.MySQLRepos) *UserService {
	return &UserService{repos: repos}
}

// GetProfile 获取用户资料
func (s *UserService) GetProfile(ctx context.Context, userID int64) (*UserProfile, error) {
	user, err := s.repos.User.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	return &UserProfile{
		ID:        user.ID,
		NickName:  user.NickName,
		AvatarURL: user.AvatarURL,
		Phone:     user.Phone.String,
		Status:    user.Status,
	}, nil
}

// UserProfile 用户资料
type UserProfile struct {
	ID        int64  `json:"id"`
	NickName  string `json:"nick_name"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone"`
	Status    int8   `json:"status"`
}

// UpdateNickname 修改昵称
func (s *UserService) UpdateNickname(ctx context.Context, userID int64, nickname string) error {
	if nickname == "" {
		return ErrNicknameEmpty
	}
	if len(nickname) > 50 {
		return errors.New("昵称过长")
	}

	err := s.repos.User.UpdateNickname(ctx, userID, nickname)
	if err != nil {
		return fmt.Errorf("更新昵称失败: %w", err)
	}
	return nil
}

// SyncAvatar 同步头像
func (s *UserService) SyncAvatar(ctx context.Context, userID int64, avatarURL string) error {
	if avatarURL == "" {
		return ErrAvatarURLInvalid
	}

	err := s.repos.User.UpdateAvatar(ctx, userID, avatarURL)
	if err != nil {
		return fmt.Errorf("同步头像失败: %w", err)
	}
	return nil
}

// BindPhone 绑定手机号
func (s *UserService) BindPhone(ctx context.Context, userID int64, phone string) error {
	if phone == "" {
		return ErrPhoneInvalid
	}
	// 简单的手机号格式校验
	if len(phone) != 11 {
		return ErrPhoneInvalid
	}

	err := s.repos.User.UpdatePhone(ctx, userID, phone)
	if err != nil {
		return fmt.Errorf("绑定手机号失败: %w", err)
	}
	return nil
}

// GetMyStats 获取互动统计
func (s *UserService) GetMyStats(ctx context.Context, userID int64) (*MyStats, error) {
	stats, err := s.repos.UserStats.GetUserStats(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取统计数据失败: %w", err)
	}

	return &MyStats{
		ActivityCount:   stats.ActivityCount,
		WishCount:       stats.WishCount,
		PhotoCount:      stats.PhotoCount,
		LikeCount:       stats.LikeCount,
		CollectionCount: stats.CollectionCount,
		GameCount:       stats.GameCount,
	}, nil
}

// MyStats 我的统计
type MyStats struct {
	ActivityCount   int `json:"activity_count"`
	WishCount       int `json:"wish_count"`
	PhotoCount      int `json:"photo_count"`
	LikeCount       int `json:"like_count"`
	CollectionCount int `json:"collection_count"`
	GameCount       int `json:"game_count"`
}

// GetMyActivities 获取我的活动列表
func (s *UserService) GetMyActivities(ctx context.Context, userID int64) ([]*MyActivity, error) {
	members, err := s.repos.ActivityMember.GetUserActivities(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取活动列表失败: %w", err)
	}

	result := make([]*MyActivity, 0, len(members))
	for _, m := range members {
		a := m.ActivityRow
		result = append(result, &MyActivity{
			ActivityID:   a.ID,
			ActivityType: a.ActivityType,
			Role:         m.Role,
			Title:        a.Title,
			Organizers:   a.Organizers,
			ActivityDate: a.ActivityDate,
			Venue:        a.Venue,
			CoverURL:     a.CoverURL,
			Status:       a.Status,
		})
	}

	return result, nil
}

// MyActivity 我的活动
type MyActivity struct {
	ActivityID   int64  `json:"activity_id"`
	ActivityType string `json:"activity_type"`
	Role         string `json:"role"`
	Title        string `json:"title"`
	Organizers   string `json:"organizers"`
	ActivityDate string `json:"activity_date"`
	Venue        string `json:"venue"`
	CoverURL     string `json:"cover_url"`
	Status       string `json:"status"`
}

// GetCollections 获取收藏列表
func (s *UserService) GetCollections(ctx context.Context, userID int64, targetType string, page, pageSize int) ([]*CollectionItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	collections, total, err := s.repos.Collection.List(ctx, userID, targetType, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取收藏列表失败: %w", err)
	}

	items := make([]*CollectionItem, 0, len(collections))
	for _, c := range collections {
		items = append(items, &CollectionItem{
			ID:         c.ID,
			TargetID:   c.TargetID,
			TargetType: c.TargetType,
			Title:      c.Title,
			Cover:      c.Cover,
			Content:    c.Content,
			CreatedAt:  c.CreatedAt,
		})
	}

	return items, total, nil
}

// CollectionItem 收藏项
type CollectionItem struct {
	ID         int64  `json:"id"`
	TargetID   int64  `json:"target_id"`
	TargetType string `json:"target_type"`
	Title      string `json:"title"`
	Cover      string `json:"cover"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

// RemoveCollection 取消收藏
func (s *UserService) RemoveCollection(ctx context.Context, userID int64, targetID int64, targetType string) error {
	err := s.repos.Collection.Delete(ctx, userID, targetID, targetType)
	if err != nil {
		return fmt.Errorf("取消收藏失败: %w", err)
	}
	return nil
}

// GetBrowseHistory 获取浏览记录
func (s *UserService) GetBrowseHistory(ctx context.Context, userID int64, page, pageSize int) ([]*BrowseItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	records, total, err := s.repos.Browse.List(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取浏览记录失败: %w", err)
	}

	items := make([]*BrowseItem, 0, len(records))
	for _, r := range records {
		items = append(items, &BrowseItem{
			ID:         r.ID,
			TargetType: r.TargetType,
			TargetID:   r.TargetID,
			ActivityID: r.ActivityID,
			Title:      r.Title,
			Cover:      r.Cover,
			Content:    r.Content,
			CreatedAt:  r.CreatedAt,
		})
	}

	return items, total, nil
}

// BrowseItem 浏览记录项
type BrowseItem struct {
	ID         int64  `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
	ActivityID *int64 `json:"activity_id"`
	Title      string `json:"title"`
	Cover      string `json:"cover"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

// ClearBrowseHistory 清空浏览记录
func (s *UserService) ClearBrowseHistory(ctx context.Context, userID int64) error {
	err := s.repos.Browse.DeleteByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("清空浏览记录失败: %w", err)
	}
	return nil
}
