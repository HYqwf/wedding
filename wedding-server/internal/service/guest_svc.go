package service

import (
	"context"
	"errors"
	"fmt"

	"wedding-server/internal/repository"
)

var (
	// ErrGuestNotFound 来宾不存在
	ErrGuestNotFound = errors.New("来宾不存在")
)

// GuestService 来宾服务
type GuestService struct {
	repos *repository.MySQLRepos
}

// NewGuestService 创建来宾服务
func NewGuestService(repos *repository.MySQLRepos) *GuestService {
	return &GuestService{repos: repos}
}

// GetInfo 获取来宾详情
func (s *GuestService) GetInfo(ctx context.Context, guestID int64) (*GuestInfo, error) {
	guest, err := s.repos.Guest.GetByID(ctx, guestID)
	if err != nil {
		return nil, ErrGuestNotFound
	}

	return &GuestInfo{
		ID:        guest.ID,
		WeddingID: guest.WeddingID,
		Name:      guest.Name,
		Phone:     guest.Phone.String,
		TableName: guest.TableName,
		GroupName: guest.GroupName,
		CheckedIn: guest.CheckedIn,
		Invited:   guest.Invited,
	}, nil
}

// GuestInfo 来宾信息
type GuestInfo struct {
	ID        int64  `json:"id"`
	WeddingID int64  `json:"wedding_id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	TableName string `json:"table_name"`
	GroupName string `json:"group_name"`
	CheckedIn int8   `json:"checked_in"`
	Invited   int8   `json:"invited"`
}

// Search 搜索来宾
func (s *GuestService) Search(ctx context.Context, weddingID int64, keyword string) ([]*GuestInfo, error) {
	if keyword == "" {
		return nil, nil
	}

	guests, err := s.repos.Guest.Search(ctx, weddingID, keyword)
	if err != nil {
		return nil, fmt.Errorf("搜索来宾失败: %w", err)
	}

	result := make([]*GuestInfo, 0, len(guests))
	for _, g := range guests {
		result = append(result, &GuestInfo{
			ID:        g.ID,
			WeddingID: g.WeddingID,
			Name:      g.Name,
			Phone:     g.Phone.String,
			TableName: g.TableName,
			GroupName: g.GroupName,
			CheckedIn: g.CheckedIn,
			Invited:   g.Invited,
		})
	}

	return result, nil
}

// GetByWedding 获取婚礼来宾列表
func (s *GuestService) GetByWedding(ctx context.Context, weddingID int64, page, pageSize int) ([]*GuestInfo, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	guests, total, err := s.repos.Guest.GetByWedding(ctx, weddingID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取来宾列表失败: %w", err)
	}

	result := make([]*GuestInfo, 0, len(guests))
	for _, g := range guests {
		result = append(result, &GuestInfo{
			ID:        g.ID,
			WeddingID: g.WeddingID,
			Name:      g.Name,
			Phone:     g.Phone.String,
			TableName: g.TableName,
			GroupName: g.GroupName,
			CheckedIn: g.CheckedIn,
			Invited:   g.Invited,
		})
	}

	return result, total, nil
}
