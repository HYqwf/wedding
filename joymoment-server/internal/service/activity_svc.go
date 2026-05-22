package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/model"
	"joymoment-server/internal/repository"
)

var (
	// ErrActivityNotFound 活动不存在
	ErrActivityNotFound = errors.New("活动不存在")
	// ErrActivityAccessDenied 访问被拒绝
	ErrActivityAccessDenied = errors.New("无权访问该活动")
	// ErrInvalidActivityType 无效的活动类型
	ErrInvalidActivityType = errors.New("无效的活动类型")
)

// AccessLevel 访问级别
type AccessLevel int

const (
	// AccessPublic 公开访问
	AccessPublic AccessLevel = 1
	// AccessMember 成员访问
	AccessMember AccessLevel = 2
	// AccessAdmin 管理员访问
	AccessAdmin AccessLevel = 3
	// AccessCreator 创建者访问
	AccessCreator AccessLevel = 4
)

// ActivityService 活动服务（替代原 WeddingService）
type ActivityService struct {
	repos *repository.MySQLRepos
}

// NewActivityService 创建活动服务
func NewActivityService(repos *repository.MySQLRepos) *ActivityService {
	return &ActivityService{repos: repos}
}

// --- 权限检查 ---

// CheckAccess 检查用户对活动的访问权限
func (s *ActivityService) CheckAccess(ctx context.Context, activityID, userID int64) (AccessLevel, error) {
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return 0, ErrActivityNotFound
	}

	// 创建者有完全访问权限
	if userID > 0 && activity.CreatorID == userID {
		return AccessCreator, nil
	}

	// 公开活动，未登录用户可以访问基本信息
	if activity.IsPublic == 1 && userID == 0 {
		return AccessPublic, nil
	}

	// 公开活动，登录用户可以访问基本信息
	if activity.IsPublic == 1 {
		return AccessPublic, nil
	}

	// 非公开活动，需要验证成员身份
	if userID == 0 {
		return 0, ErrActivityAccessDenied
	}

	// 查询成员身份
	role, err := s.repos.ActivityMember.GetRole(ctx, activityID, userID)
	if err != nil {
		return 0, ErrActivityAccessDenied
	}

	switch role {
	case model.RoleAdmin, model.RoleHost, model.RoleOrganizer:
		return AccessAdmin, nil
	case model.RoleGuest:
		return AccessMember, nil
	default:
		return 0, ErrActivityAccessDenied
	}
}

// RequireAccess 验证访问权限，不满足则返回错误
func (s *ActivityService) RequireAccess(ctx context.Context, activityID, userID int64, requiredLevel AccessLevel) error {
	level, err := s.CheckAccess(ctx, activityID, userID)
	if err != nil {
		return err
	}

	if level < requiredLevel {
		return ErrActivityAccessDenied
	}

	return nil
}

// --- 活动信息 ---

// ActivityInfo 活动信息
type ActivityInfo struct {
	ID           int64  `json:"id"`
	ActivityType string `json:"activity_type"`
	Title        string `json:"title"`
	Organizers   string `json:"organizers"`
	ActivityDate string `json:"activity_date"`
	Venue        string `json:"venue"`
	CoverURL     string `json:"cover_url"`
	Description  string `json:"description"`
	Status       string `json:"status"`
	InviteCode   string `json:"invite_code"`
	CreatorID    int64  `json:"creator_id"`
	IsPublic     int8   `json:"is_public"`
	ShakeConfig  string `json:"shake_config"`
	ExtraConfig  string `json:"extra_config"`
}

// GetInfo 获取活动详情
func (s *ActivityService) GetInfo(ctx context.Context, activityID int64) (*ActivityInfo, error) {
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

// --- 活动统计 ---

// ActivityStatsResult 活动统计结果
type ActivityStatsResult struct {
	TotalGuests    int64 `json:"total_guests"`
	CheckedInCount int64 `json:"checked_in_count"`
	TotalWishes    int64 `json:"total_wishes"`
	TotalPhotos    int64 `json:"total_photos"`
	TotalLikes     int64 `json:"total_likes"`
	TotalGames     int64 `json:"total_games"`
}

// GetStats 获取活动统计
func (s *ActivityService) GetStats(ctx context.Context, activityID int64) (*ActivityStatsResult, error) {
	stats, err := s.repos.Activity.GetActivityStats(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("获取活动统计失败: %w", err)
	}

	return &ActivityStatsResult{
		TotalGuests:    stats.TotalGuests,
		CheckedInCount: stats.CheckedInCount,
		TotalWishes:    stats.TotalWishes,
		TotalPhotos:    stats.TotalPhotos,
		TotalLikes:     stats.TotalLikes,
		TotalGames:     stats.TotalGames,
	}, nil
}

// --- 公开活动列表 ---

// PublicActivity 公开活动信息
type PublicActivity struct {
	ID           int64  `json:"id"`
	ActivityType string `json:"activity_type"`
	Title        string `json:"title"`
	Organizers   string `json:"organizers"`
	ActivityDate string `json:"activity_date"`
	Venue        string `json:"venue"`
	CoverURL     string `json:"cover_url"`
}

// GetPublicActivities 获取公开活动列表
func (s *ActivityService) GetPublicActivities(ctx context.Context, activityType string, page, pageSize int) ([]*PublicActivity, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	// 验证活动类型（空字符串表示查全部）
	if activityType != "" {
		valid := false
		for _, t := range model.ActivityTypeList {
			if t == activityType {
				valid = true
				break
			}
		}
		if !valid {
			return nil, 0, ErrInvalidActivityType
		}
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

// --- 活动创建/更新 ---

// CreateActivityParams 创建活动参数
type CreateActivityParams struct {
	ActivityType string `json:"activity_type" binding:"required"`
	Title        string `json:"title" binding:"required"`
	Organizers   string `json:"organizers" binding:"required"`
	ActivityDate string `json:"activity_date" binding:"required"`
	Venue        string `json:"venue"`
	CoverURL     string `json:"cover_url"`
	Description  string `json:"description"`
	IsPublic     int8   `json:"is_public"`
}

// Create 创建活动
func (s *ActivityService) Create(ctx context.Context, creatorID int64, params *CreateActivityParams) (int64, error) {
	// 验证活动类型
	validType := false
	for _, t := range model.ActivityTypeList {
		if t == params.ActivityType {
			validType = true
			break
		}
	}
	if !validType {
		return 0, ErrInvalidActivityType
	}

	// 创建活动
	createParams := &repository.ActivityCreateParams{
		ActivityType: params.ActivityType,
		Title:        params.Title,
		Organizers:   params.Organizers,
		ActivityDate: params.ActivityDate,
		Venue:        params.Venue,
		CoverURL:     params.CoverURL,
		Description:  params.Description,
		CreatorID:    creatorID,
		IsPublic:     params.IsPublic,
	}

	activityID, err := s.repos.Activity.Create(ctx, createParams)
	if err != nil {
		return 0, fmt.Errorf("创建活动失败: %w", err)
	}

	// 创建者自动成为 admin 成员
	err = s.repos.ActivityMember.AddMember(ctx, activityID, creatorID, model.RoleAdmin, nil)
	if err != nil {
		// 成员创建失败不影响活动创建，只记录日志
		fmt.Printf("[WARN] 创建活动成员失败: activityID=%d, err=%v\n", activityID, err)
	}

	return activityID, nil
}

// Update 更新活动信息
func (s *ActivityService) Update(ctx context.Context, activityID int64, params *repository.ActivityUpdateParams) error {
	return s.repos.Activity.Update(ctx, activityID, params)
}

// --- 成员管理 ---

// JoinActivity 加入活动（通过邀请码）
func (s *ActivityService) JoinActivity(ctx context.Context, inviteCode string, userID int64) (int64, error) {
	// 通过邀请码查找活动
	activity, err := s.repos.Activity.GetByInviteCode(ctx, inviteCode)
	if err != nil {
		return 0, ErrActivityNotFound
	}

	// 检查是否已是成员
	_, err = s.repos.ActivityMember.GetRole(ctx, activity.ID, userID)
	if err == nil {
		return 0, fmt.Errorf("已是活动成员")
	}

	// 创建成员关系
	err = s.repos.ActivityMember.AddMember(ctx, activity.ID, userID, model.RoleGuest, nil)
	if err != nil {
		return 0, fmt.Errorf("加入活动失败: %w", err)
	}

	// 返回活动ID而非成员ID（因为AddMember不返回ID）
	return activity.ID, nil
}

// GetMyActivities 获取用户参与的活动列表
func (s *ActivityService) GetMyActivities(ctx context.Context, userID int64) ([]*ActivityInfo, error) {
	// 通过成员关系查找用户参与的活动
	members, err := s.repos.ActivityMember.GetUserActivities(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取活动列表失败: %w", err)
	}

	result := make([]*ActivityInfo, 0, len(members))
	for _, m := range members {
		a := m.ActivityRow
		result = append(result, &ActivityInfo{
			ID:           a.ID,
			ActivityType: a.ActivityType,
			Title:        a.Title,
			Organizers:   a.Organizers,
			ActivityDate: a.ActivityDate,
			Venue:        a.Venue,
			CoverURL:     a.CoverURL,
			Description:  a.Description,
			Status:       a.Status,
			InviteCode:   a.InviteCode,
			CreatorID:    a.CreatorID,
			IsPublic:     a.IsPublic,
			ShakeConfig:  a.ShakeConfig,
			ExtraConfig:  a.ExtraConfig,
		})
	}

	return result, nil
}
