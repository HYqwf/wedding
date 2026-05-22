package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"joymoment-server/internal/model"
	"joymoment-server/internal/repository"
)

var (
	// ErrNotAdmin 无权访问管理功能
	ErrNotAdmin = errors.New("需要管理员权限才能执行此操作")
	// ErrNotHost 无权访问主持人功能
	ErrNotHost = errors.New("需要主持人或管理员权限才能执行此操作")
)

// AdminService 管理后台服务
type AdminService struct {
	repos       *repository.MySQLRepos
	redis       interface{}
	wishWallSvc *WishWallService // 祝福墙服务
}

// NewAdminService 创建管理后台服务
func NewAdminService(repos *repository.MySQLRepos, redisClient interface{}) *AdminService {
	return &AdminService{repos: repos, redis: redisClient}
}

// SetWishWallService 设置祝福墙服务（循环依赖，通过此方法注入）
func (s *AdminService) SetWishWallService(wishWallSvc *WishWallService) {
	s.wishWallSvc = wishWallSvc
}

// CheckAdminAccess 验证用户是否是活动管理员(admin/organizer)或创建者
func (s *AdminService) CheckAdminAccess(ctx context.Context, activityID, userID int64) error {
	if userID == 0 {
		return ErrNotAdmin
	}

	// 检查是否是创建者
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return err
	}

	if activity.CreatorID == userID {
		return nil
	}

	// 检查是否是 admin/host/organizer 角色
	role, err := s.repos.ActivityMember.GetRole(ctx, activityID, userID)
	if err != nil {
		return ErrNotAdmin
	}

	if role == model.RoleAdmin || role == model.RoleHost || role == model.RoleOrganizer {
		return nil
	}

	return ErrNotAdmin
}

// CheckHostAccess 验证用户是否是活动主持人(host)或管理员
func (s *AdminService) CheckHostAccess(ctx context.Context, activityID, userID int64) error {
	if userID == 0 {
		return ErrNotHost
	}

	// 检查是否是创建者
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return err
	}

	if activity.CreatorID == userID {
		return nil
	}

	// 检查是否是 admin/host/organizer 角色
	role, err := s.repos.ActivityMember.GetRole(ctx, activityID, userID)
	if err != nil {
		return ErrNotHost
	}

	if role == model.RoleAdmin || role == model.RoleHost || role == model.RoleOrganizer {
		return nil
	}

	return ErrNotHost
}

// --- 概览统计 ---

// Overview 活动概览统计
func (s *AdminService) Overview(ctx context.Context, activityID int64) (interface{}, error) {
	stats, err := s.repos.Activity.GetActivityStats(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("获取统计失败: %w", err)
	}
	return stats, nil
}

// OnlineCount 在线人数 (从 Redis 获取)
func (s *AdminService) OnlineCount(ctx context.Context, activityID int64) (interface{}, error) {
	// TODO: 从 Redis 获取 WebSocket 在线人数
	return map[string]interface{}{
		"activity_id":   activityID,
		"online_count": 0,
	}, nil
}

// --- 活动管理 ---

// UpdateActivity 更新活动信息
func (s *AdminService) UpdateActivity(ctx context.Context, activityID int64, params *repository.ActivityUpdateParams) error {
	return s.repos.Activity.Update(ctx, activityID, params)
}

// --- 签到管理 ---

// GetCheckinList 签到列表
func (s *AdminService) GetCheckinList(ctx context.Context, activityID int64, page, pageSize int) (interface{}, error) {
	list, total, err := s.repos.Guest.GetByActivity(ctx, activityID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"list":  list,
		"total": total,
	}, nil
}

// GetCheckinDetail 签到详情统计
func (s *AdminService) GetCheckinDetail(ctx context.Context, activityID int64) (interface{}, error) {
	stats, err := s.repos.Guest.GetCheckinStats(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// ManualCheckin 手动签到
func (s *AdminService) ManualCheckin(ctx context.Context, guestID int64) error {
	return s.repos.Guest.CheckIn(ctx, guestID)
}

// CancelCheckin 取消签到
func (s *AdminService) CancelCheckin(ctx context.Context, guestID int64) error {
	return s.repos.Guest.CancelCheckIn(ctx, guestID)
}

// --- 祝福管理 ---

// GetWishList 祝福管理列表
func (s *AdminService) GetWishList(ctx context.Context, activityID int64, status string, page, pageSize int) (interface{}, error) {
	list, total, err := s.repos.Wish.List(ctx, fmt.Sprintf("%d", activityID), status, page, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"list":  list,
		"total": total,
	}, nil
}

// ReviewWish 审核祝福
func (s *AdminService) ReviewWish(ctx context.Context, wishID int64, status string, adminID int64) error {
	if err := s.repos.Wish.UpdateStatus(ctx, wishID, status, adminID); err != nil {
		return err
	}

	// 审核通过时，推送到祝福墙 WebSocket
	if status == "approved" && s.wishWallSvc != nil {
		go func() {
			if err := s.wishWallSvc.PushApprovedWish(ctx, wishID); err != nil {
				fmt.Printf("[WARN] 推送祝福到WebSocket失败: %v\n", err)
			}
		}()
	}

	return nil
}

// DeleteWish 删除祝福
func (s *AdminService) DeleteWish(ctx context.Context, wishID int64) error {
	return s.repos.Wish.Delete(ctx, wishID)
}

// BatchReviewWishes 批量审核祝福
func (s *AdminService) BatchReviewWishes(ctx context.Context, ids []int64, status string, adminID int64) error {
	if err := s.repos.Wish.BatchUpdateStatus(ctx, ids, status, adminID); err != nil {
		return err
	}

	// 审核通过时，推送所有祝福到 WebSocket
	if status == "approved" && s.wishWallSvc != nil {
		go func() {
			for _, wishID := range ids {
				if err := s.wishWallSvc.PushApprovedWish(ctx, wishID); err != nil {
					fmt.Printf("[WARN] 批量推送祝福ID:%d到WebSocket失败: %v\n", wishID, err)
				}
			}
		}()
	}

	return nil
}

// --- 照片管理 ---

// GetPhotoList 照片管理列表
func (s *AdminService) GetPhotoList(ctx context.Context, activityID int64, status string, page, pageSize int) (interface{}, error) {
	list, total, err := s.repos.Photo.List(ctx, fmt.Sprintf("%d", activityID), status, false, page, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"list":  list,
		"total": total,
	}, nil
}

// ReviewPhoto 审核照片
func (s *AdminService) ReviewPhoto(ctx context.Context, photoID int64, status string, adminID int64) error {
	return s.repos.Photo.UpdateStatus(ctx, photoID, status, adminID)
}

// DeletePhoto 删除照片
func (s *AdminService) DeletePhoto(ctx context.Context, photoID int64) error {
	return s.repos.Photo.Delete(ctx, photoID)
}

// SetFeatured 设置精选
func (s *AdminService) SetFeatured(ctx context.Context, photoID int64) error {
	return s.repos.Photo.SetFeatured(ctx, photoID, 1)
}

// UnsetFeatured 取消精选
func (s *AdminService) UnsetFeatured(ctx context.Context, photoID int64) error {
	return s.repos.Photo.SetFeatured(ctx, photoID, 0)
}

// --- 摇一摇管理 ---

// GetShakeStatus 获取游戏状态
func (s *AdminService) GetShakeStatus(ctx context.Context, activityID int64) (interface{}, error) {
	game, err := s.repos.Shake.GetLatestGame(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return game, nil
}

// CreateGame 创建游戏
func (s *AdminService) CreateGame(ctx context.Context, activityID int64, duration, maxPlayers int) (interface{}, error) {
	id, err := s.repos.Shake.CreateGame(ctx, activityID, duration, maxPlayers)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"game_id": id}, nil
}

// StartCountdown 开始倒计时
func (s *AdminService) StartCountdown(ctx context.Context, gameID int64) error {
	return s.repos.Shake.UpdateGameStatus(ctx, gameID, "countdown")
}

// StartGame 开始游戏
func (s *AdminService) StartGame(ctx context.Context, gameID int64) error {
	return s.repos.Shake.UpdateGameStatus(ctx, gameID, "playing")
}

// EndGame 结束游戏
func (s *AdminService) EndGame(ctx context.Context, gameID int64) error {
	if err := s.repos.Shake.UpdateGameStatus(ctx, gameID, "ended"); err != nil {
		return err
	}
	return s.repos.Shake.UpdateRanks(ctx, gameID)
}

// GetGameRanking 游戏排行榜
func (s *AdminService) GetGameRanking(ctx context.Context, gameID int64) (interface{}, error) {
	ranking, err := s.repos.Shake.GetRanking(ctx, gameID, 100)
	if err != nil {
		return nil, err
	}
	return ranking, nil
}

// GetGameHistory 游戏历史
func (s *AdminService) GetGameHistory(ctx context.Context, activityID int64, page, pageSize int) (interface{}, error) {
	list, total, err := s.repos.Shake.GetGameHistory(ctx, activityID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"list":  list,
		"total": total,
	}, nil
}

// UpdateGameConfig 更新摇一摇配置
func (s *AdminService) UpdateGameConfig(ctx context.Context, activityID int64, config map[string]interface{}) error {
	// 将 config 序列化为 JSON 并更新活动的 shake_config 字段
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	configStr := string(configJSON)
	return s.repos.Activity.Update(ctx, activityID, &repository.ActivityUpdateParams{ShakeConfig: &configStr})
}

// --- 来宾管理 ---

// GetGuestList 来宾列表
func (s *AdminService) GetGuestList(ctx context.Context, activityID int64, page, pageSize int) (interface{}, error) {
	list, total, err := s.repos.Guest.GetByActivity(ctx, activityID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"list":  list,
		"total": total,
	}, nil
}

// GetGuestGroups 来宾分组
func (s *AdminService) GetGuestGroups(ctx context.Context, activityID int64) (interface{}, error) {
	groups, err := s.repos.Guest.GetGroups(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// AddGuest 添加来宾
func (s *AdminService) AddGuest(ctx context.Context, params *repository.GuestCreateParams) (interface{}, error) {
	id, err := s.repos.Guest.Create(ctx, params)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"guest_id": id}, nil
}

// EditGuest 编辑来宾
func (s *AdminService) EditGuest(ctx context.Context, guestID int64, params *repository.GuestUpdateParams) error {
	return s.repos.Guest.Update(ctx, guestID, params)
}

// DeleteGuest 删除来宾
func (s *AdminService) DeleteGuest(ctx context.Context, guestID int64) error {
	return s.repos.Guest.Delete(ctx, guestID)
}

// ImportGuests 批量导入来宾
func (s *AdminService) ImportGuests(ctx context.Context, activityID int64, guests []repository.GuestCreateParams) (interface{}, error) {
	for i := range guests {
		guests[i].ActivityID = activityID
	}
	ptrs := make([]*repository.GuestCreateParams, len(guests))
	for i := range guests {
		ptrs[i] = &guests[i]
	}
	count, err := s.repos.Guest.BatchCreate(ctx, ptrs)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"imported_count": count}, nil
}

// --- 主持人流程控制 ---

// GetHostStatus 获取流程状态
func (s *AdminService) GetHostStatus(ctx context.Context, activityID int64) (interface{}, error) {
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"activity_id":   activityID,
		"status":        activity.Status,
		"activity_type": activity.ActivityType,
		"title":         activity.Title,
		"organizers":    activity.Organizers,
	}, nil
}

// SwitchPhase 切换阶段
func (s *AdminService) SwitchPhase(ctx context.Context, activityID int64, phase string) error {
	return s.repos.Activity.Update(ctx, activityID, &repository.ActivityUpdateParams{Status: &phase})
}

// SetWishDisplay 设置祝福展示模式
func (s *AdminService) SetWishDisplay(ctx context.Context, activityID int64, mode string) error {
	// TODO: 存储到 Redis, 控制大屏祝福展示模式
	return nil
}

// PushPhoto 推送照片到大屏
func (s *AdminService) PushPhoto(ctx context.Context, activityID int64, photoID int64) error {
	// TODO: 通过 WebSocket 推送照片到活动大屏
	return nil
}

// LiveDashboard 实时看板数据
func (s *AdminService) LiveDashboard(ctx context.Context, activityID int64) (interface{}, error) {
	stats, err := s.repos.Activity.GetActivityStats(ctx, activityID)
	if err != nil {
		return nil, err
	}

	checkinStats, err := s.repos.Guest.GetCheckinStats(ctx, activityID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"activity_stats": stats,
		"checkin_stats":  checkinStats,
	}, nil
}
