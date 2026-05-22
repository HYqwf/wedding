package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/repository"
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

// GuestInfo 来宾信息
type GuestInfo struct {
	ID         int64  `json:"id"`
	ActivityID int64  `json:"activity_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	SeatName   string `json:"seat_name"`
	GroupName  string `json:"group_name"`
	CheckedIn  int8   `json:"checked_in"`
	Invited    int8   `json:"invited"`
}

// GetInfo 获取来宾详情
func (s *GuestService) GetInfo(ctx context.Context, guestID int64) (*GuestInfo, error) {
	guest, err := s.repos.Guest.GetByID(ctx, guestID)
	if err != nil {
		return nil, ErrGuestNotFound
	}

	return &GuestInfo{
		ID:         guest.ID,
		ActivityID: guest.ActivityID,
		Name:       guest.Name,
		Phone:      guest.Phone.String,
		SeatName:   guest.SeatName,
		GroupName:  guest.GroupName,
		CheckedIn:  guest.CheckedIn,
		Invited:    guest.Invited,
	}, nil
}

// Search 搜索来宾
func (s *GuestService) Search(ctx context.Context, activityID int64, keyword string) ([]*GuestInfo, error) {
	if keyword == "" {
		return nil, nil
	}

	guests, err := s.repos.Guest.Search(ctx, activityID, keyword)
	if err != nil {
		return nil, fmt.Errorf("搜索来宾失败: %w", err)
	}

	result := make([]*GuestInfo, 0, len(guests))
	for _, g := range guests {
		result = append(result, &GuestInfo{
			ID:         g.ID,
			ActivityID: g.ActivityID,
			Name:       g.Name,
			Phone:      g.Phone.String,
			SeatName:   g.SeatName,
			GroupName:  g.GroupName,
			CheckedIn:  g.CheckedIn,
			Invited:    g.Invited,
		})
	}

	return result, nil
}

// GetByActivity 获取活动来宾列表
func (s *GuestService) GetByActivity(ctx context.Context, activityID int64, page, pageSize int) ([]*GuestInfo, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	guests, total, err := s.repos.Guest.GetByActivity(ctx, activityID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取来宾列表失败: %w", err)
	}

	result := make([]*GuestInfo, 0, len(guests))
	for _, g := range guests {
		result = append(result, &GuestInfo{
			ID:         g.ID,
			ActivityID: g.ActivityID,
			Name:       g.Name,
			Phone:      g.Phone.String,
			SeatName:   g.SeatName,
			GroupName:  g.GroupName,
			CheckedIn:  g.CheckedIn,
			Invited:    g.Invited,
		})
	}

	return result, total, nil
}
