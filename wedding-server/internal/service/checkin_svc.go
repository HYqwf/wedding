package service

import (
	"context"
	"errors"
	"fmt"

	"wedding-server/internal/repository"
)

var (
	// ErrAlreadyCheckedIn 已签到
	ErrAlreadyCheckedIn = errors.New("该来宾已签到")
	// ErrNotCheckedIn 未签到
	ErrNotCheckedIn = errors.New("该来宾未签到")
)

// CheckinService 签到服务
type CheckinService struct {
	repos *repository.MySQLRepos
}

// NewCheckinService 创建签到服务
func NewCheckinService(repos *repository.MySQLRepos) *CheckinService {
	return &CheckinService{repos: repos}
}

// CheckIn 签到
func (s *CheckinService) CheckIn(ctx context.Context, guestID int64) error {
	// 检查来宾是否存在
	guest, err := s.repos.Guest.GetByID(ctx, guestID)
	if err != nil {
		return ErrGuestNotFound
	}

	if guest.CheckedIn == 1 {
		return ErrAlreadyCheckedIn
	}

	err = s.repos.Guest.CheckIn(ctx, guestID)
	if err != nil {
		return fmt.Errorf("签到失败: %w", err)
	}
	return nil
}

// GetStats 获取签到统计
func (s *CheckinService) GetStats(ctx context.Context, weddingID int64) (*CheckinStatsResult, error) {
	stats, err := s.repos.Guest.GetCheckinStats(ctx, weddingID)
	if err != nil {
		return nil, fmt.Errorf("获取签到统计失败: %w", err)
	}

	result := &CheckinStatsResult{
		Total:     stats.Total,
		CheckedIn: stats.CheckedIn,
		Unchecked: stats.Unchecked,
		ByGroup:   make([]GroupStatsResult, 0, len(stats.ByGroup)),
	}

	for _, g := range stats.ByGroup {
		result.ByGroup = append(result.ByGroup, GroupStatsResult{
			GroupName: g.GroupName,
			Total:     g.Total,
			CheckedIn: g.CheckedIn,
		})
	}

	return result, nil
}

// CheckinStatsResult 签到统计结果
type CheckinStatsResult struct {
	Total     int64               `json:"total"`
	CheckedIn int64               `json:"checked_in"`
	Unchecked int64              `json:"unchecked"`
	ByGroup   []GroupStatsResult `json:"by_group"`
}

// GroupStatsResult 分组统计结果
type GroupStatsResult struct {
	GroupName string `json:"group_name"`
	Total     int64  `json:"total"`
	CheckedIn int64  `json:"checked_in"`
}

// GetList 获取签到列表
func (s *CheckinService) GetList(ctx context.Context, weddingID int64, page, pageSize int) ([]*CheckinItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	guests, total, err := s.repos.Guest.GetByWedding(ctx, weddingID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取签到列表失败: %w", err)
	}

	result := make([]*CheckinItem, 0)
	for _, g := range guests {
		if g.CheckedIn == 1 {
			result = append(result, &CheckinItem{
				GuestID:    g.ID,
				Name:       g.Name,
				TableName:  g.TableName,
				GroupName:  g.GroupName,
				CheckedIn:  true,
			})
		}
	}

	return result, total, nil
}

// CheckinItem 签到项
type CheckinItem struct {
	GuestID    int64  `json:"guest_id"`
	Name       string `json:"name"`
	TableName  string `json:"table_name"`
	GroupName  string `json:"group_name"`
	CheckedIn  bool   `json:"checked_in"`
}

// CancelCheckin 取消签到
func (s *CheckinService) CancelCheckin(ctx context.Context, guestID int64) error {
	// 检查来宾是否存在
	guest, err := s.repos.Guest.GetByID(ctx, guestID)
	if err != nil {
		return ErrGuestNotFound
	}

	if guest.CheckedIn == 0 {
		return ErrNotCheckedIn
	}

	err = s.repos.Guest.CancelCheckIn(ctx, guestID)
	if err != nil {
		return fmt.Errorf("取消签到失败: %w", err)
	}
	return nil
}
