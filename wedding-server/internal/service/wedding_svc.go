package service

import (
	"context"
	"errors"
	"fmt"

	"wedding-server/internal/model"
	"wedding-server/internal/repository"
)

var (
	// ErrWeddingNotFound 婚礼不存在
	ErrWeddingNotFound = errors.New("婚礼不存在")
	// ErrAccessDenied 访问被拒绝
	ErrAccessDenied = errors.New("无权访问该婚礼")
)

// WeddingService 婚礼服务
type WeddingService struct {
	repos *repository.MySQLRepos
}

// NewWeddingService 创建婚礼服务
func NewWeddingService(repos *repository.MySQLRepos) *WeddingService {
	return &WeddingService{repos: repos}
}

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

// CheckAccess 检查用户对婚礼的访问权限
// userID=0 表示未登录用户
func (s *WeddingService) CheckAccess(ctx context.Context, weddingID, userID int64) (AccessLevel, error) {
	wedding, err := s.repos.Wedding.GetByID(ctx, weddingID)
	if err != nil {
		return 0, ErrWeddingNotFound
	}

	// 创建者有完全访问权限
	if userID > 0 && wedding.CreatorID == userID {
		return AccessCreator, nil
	}

	// 公开婚礼，未登录用户可以访问基本信息
	if wedding.IsPublic == 1 && userID == 0 {
		return AccessPublic, nil
	}

	// 公开婚礼，登录用户可以访问基本信息
	if wedding.IsPublic == 1 {
		return AccessPublic, nil
	}

	// 非公开婚礼，需要验证成员身份
	if userID == 0 {
		return 0, ErrAccessDenied
	}

	// 查询成员身份
	role, err := s.repos.WeddingMember.GetRole(ctx, weddingID, userID)
	if err != nil {
		return 0, ErrAccessDenied
	}

	switch role {
	case model.RoleAdmin, model.RoleHost:
		return AccessAdmin, nil
	case model.RoleGuest:
		return AccessMember, nil
	default:
		return 0, ErrAccessDenied
	}
}

// RequireAccess 验证访问权限，不满足则返回错误
func (s *WeddingService) RequireAccess(ctx context.Context, weddingID, userID int64, requiredLevel AccessLevel) error {
	level, err := s.CheckAccess(ctx, weddingID, userID)
	if err != nil {
		return err
	}

	if level < requiredLevel {
		return ErrAccessDenied
	}

	return nil
}

// GetInfo 获取婚礼详情
func (s *WeddingService) GetInfo(ctx context.Context, weddingID int64) (*WeddingInfo, error) {
	wedding, err := s.repos.Wedding.GetByID(ctx, weddingID)
	if err != nil {
		return nil, ErrWeddingNotFound
	}

	return &WeddingInfo{
		ID:           wedding.ID,
		GroomName:    wedding.GroomName,
		BrideName:    wedding.BrideName,
		WeddingDate:  wedding.WeddingDate,
		Venue:        wedding.Venue,
		CoverURL:     wedding.CoverURL,
		Description:  wedding.Description,
		Status:       wedding.Status,
		InviteCode:   wedding.InviteCode,
		CreatorID:    wedding.CreatorID,
		IsPublic:     wedding.IsPublic,
		ShakeConfig:  wedding.ShakeConfig,
	}, nil
}

// WeddingInfo 婚礼信息
type WeddingInfo struct {
	ID           int64  `json:"id"`
	GroomName    string `json:"groom_name"`
	BrideName    string `json:"bride_name"`
	WeddingDate  string `json:"wedding_date"`
	Venue        string `json:"venue"`
	CoverURL     string `json:"cover_url"`
	Description  string `json:"description"`
	Status       string `json:"status"`
	InviteCode   string `json:"invite_code"`
	CreatorID    int64  `json:"creator_id"`
	IsPublic     int8   `json:"is_public"`
	ShakeConfig  string `json:"shake_config"`
}

// GetStats 获取婚礼统计
func (s *WeddingService) GetStats(ctx context.Context, weddingID int64) (*WeddingStatsResult, error) {
	stats, err := s.repos.Wedding.GetWeddingStats(ctx, weddingID)
	if err != nil {
		return nil, fmt.Errorf("获取婚礼统计失败: %w", err)
	}

	return &WeddingStatsResult{
		TotalGuests:    stats.TotalGuests,
		CheckedInCount: stats.CheckedInCount,
		TotalWishes:    stats.TotalWishes,
		TotalPhotos:    stats.TotalPhotos,
		TotalLikes:     stats.TotalLikes,
		TotalGames:     stats.TotalGames,
	}, nil
}

// WeddingStatsResult 婚礼统计结果
type WeddingStatsResult struct {
	TotalGuests    int64 `json:"total_guests"`
	CheckedInCount int64 `json:"checked_in_count"`
	TotalWishes    int64 `json:"total_wishes"`
	TotalPhotos    int64 `json:"total_photos"`
	TotalLikes     int64 `json:"total_likes"`
	TotalGames     int64 `json:"total_games"`
}

// GetPublicWeddings 获取公开婚礼列表
func (s *WeddingService) GetPublicWeddings(ctx context.Context, page, pageSize int) ([]*PublicWedding, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	weddings, total, err := s.repos.Wedding.GetPublicWeddings(ctx, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取公开婚礼列表失败: %w", err)
	}

	result := make([]*PublicWedding, 0, len(weddings))
	for _, w := range weddings {
		result = append(result, &PublicWedding{
			ID:          w.ID,
			GroomName:   w.GroomName,
			BrideName:   w.BrideName,
			WeddingDate: w.WeddingDate,
			Venue:       w.Venue,
			CoverURL:    w.CoverURL,
		})
	}

	return result, total, nil
}

// PublicWedding 公开婚礼信息
type PublicWedding struct {
	ID          int64  `json:"id"`
	GroomName   string `json:"groom_name"`
	BrideName   string `json:"bride_name"`
	WeddingDate string `json:"wedding_date"`
	Venue       string `json:"venue"`
	CoverURL    string `json:"cover_url"`
}
