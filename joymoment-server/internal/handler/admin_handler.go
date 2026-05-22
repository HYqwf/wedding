package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/repository"
	"joymoment-server/internal/service"
)

// AdminHandler 管理后台处理器
type AdminHandler struct {
	svc *service.AdminService
}

// NewAdminHandler 创建管理后台处理器
func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

// --- 概览统计 ---

// Overview 活动概览 GET /admin/overview
func (h *AdminHandler) Overview(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.Overview(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// OnlineCount 在线人数 GET /admin/online-count
func (h *AdminHandler) OnlineCount(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.OnlineCount(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// --- 活动管理 ---

// UpdateActivity 更新活动 PUT /admin/activities/:id
func (h *AdminHandler) UpdateActivity(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	var body struct {
		Title       *string `json:"title"`
		Organizers  *string `json:"organizers"`
		ActivityType *string `json:"activity_type"`
		EventDate   *string `json:"event_date"`
		Venue       *string `json:"venue"`
		CoverURL    *string `json:"cover_url"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		IsPublic    *int8   `json:"is_public"`
		ShakeConfig *string `json:"shake_config"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}

	params := &repository.ActivityUpdateParams{
		Title:       body.Title,
		Organizers:  body.Organizers,
		ActivityType: body.ActivityType,
		ActivityDate: body.EventDate,
		Venue:       body.Venue,
		CoverURL:    body.CoverURL,
		Description: body.Description,
		Status:      body.Status,
		IsPublic:    body.IsPublic,
		ShakeConfig: body.ShakeConfig,
	}
	if svcErr := h.svc.UpdateActivity(c.Request.Context(), id, params); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// --- 签到管理 ---

// GetCheckinList 签到管理列表 GET /admin/checkin/list
func (h *AdminHandler) GetCheckinList(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	page, pageSize := h.getPage(c)

	data, svcErr := h.svc.GetCheckinList(c.Request.Context(), activityID, page, pageSize)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	if m, ok := data.(map[string]interface{}); ok {
		response.SuccessPage(c, m["list"], m["total"].(int64), page, pageSize)
		return
	}
	response.Success(c, data)
}

// GetCheckinDetail 签到详情统计 GET /admin/checkin/detail
func (h *AdminHandler) GetCheckinDetail(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.GetCheckinDetail(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// ManualCheckin 手动签到 POST /admin/checkin/manual
func (h *AdminHandler) ManualCheckin(c *gin.Context) {
	var body struct {
		GuestID int64 `json:"guest_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "guest_id不能为空")
		return
	}
	if svcErr := h.svc.ManualCheckin(c.Request.Context(), body.GuestID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// CancelCheckin 取消签到 POST /admin/checkin/cancel
func (h *AdminHandler) CancelCheckin(c *gin.Context) {
	var body struct {
		GuestID int64 `json:"guest_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "guest_id不能为空")
		return
	}
	if svcErr := h.svc.CancelCheckin(c.Request.Context(), body.GuestID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// --- 祝福管理 ---

// GetWishList 祝福管理列表 GET /admin/wishes/list
func (h *AdminHandler) GetWishList(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	status := c.DefaultQuery("status", "approved")
	page, pageSize := h.getPage(c)

	data, svcErr := h.svc.GetWishList(c.Request.Context(), activityID, status, page, pageSize)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	if m, ok := data.(map[string]interface{}); ok {
		response.SuccessPage(c, m["list"], m["total"].(int64), page, pageSize)
		return
	}
	response.Success(c, data)
}

// ReviewWish 审核祝福 POST /admin/wishes/:id/review
func (h *AdminHandler) ReviewWish(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	var body struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "status值不合法")
		return
	}
	adminID := middleware.GetUserID(c)
	if svcErr := h.svc.ReviewWish(c.Request.Context(), id, body.Status, adminID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// DeleteWish 删除祝福 DELETE /admin/wishes/:id
func (h *AdminHandler) DeleteWish(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	if svcErr := h.svc.DeleteWish(c.Request.Context(), id); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// BatchReviewWishes 批量审核祝福 POST /admin/wishes/batch-review
func (h *AdminHandler) BatchReviewWishes(c *gin.Context) {
	var body struct {
		IDs    []int64 `json:"ids" binding:"required,min=1"`
		Status string  `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	adminID := middleware.GetUserID(c)
	if svcErr := h.svc.BatchReviewWishes(c.Request.Context(), body.IDs, body.Status, adminID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// --- 照片管理 ---

// GetPhotoList 照片管理列表 GET /admin/photos/list
func (h *AdminHandler) GetPhotoList(c *gin.Context) {
	activityID, err := h.getActivityID(c)
	if err != nil {
		response.ErrorParam(c, err.Error())
		return
	}
	status := c.DefaultQuery("status", "approved")
	page, pageSize := h.getPage(c)

	data, svcErr := h.svc.GetPhotoList(c.Request.Context(), activityID, status, page, pageSize)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	if m, ok := data.(map[string]interface{}); ok {
		response.SuccessPage(c, m["list"], m["total"].(int64), page, pageSize)
		return
	}
	response.Success(c, data)
}

// ReviewPhoto 审核照片 POST /admin/photos/:id/review
func (h *AdminHandler) ReviewPhoto(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	var body struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "status值不合法")
		return
	}
	adminID := middleware.GetUserID(c)
	if svcErr := h.svc.ReviewPhoto(c.Request.Context(), id, body.Status, adminID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// DeletePhoto 删除照片 DELETE /admin/photos/:id
func (h *AdminHandler) DeletePhoto(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	if svcErr := h.svc.DeletePhoto(c.Request.Context(), id); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// SetFeatured 设置精选 POST /admin/photos/:id/featured
func (h *AdminHandler) SetFeatured(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	if svcErr := h.svc.SetFeatured(c.Request.Context(), id); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// UnsetFeatured 取消精选 POST /admin/photos/:id/unfeatured
func (h *AdminHandler) UnsetFeatured(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	if svcErr := h.svc.UnsetFeatured(c.Request.Context(), id); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// --- 摇一摇管理 ---

// GetShakeStatus 获取游戏状态 GET /admin/shake/status
func (h *AdminHandler) GetShakeStatus(c *gin.Context) {
	activityID, err := h.getActivityID(c)
	if err != nil {
		response.ErrorParam(c, err.Error())
		return
	}
	data, svcErr := h.svc.GetShakeStatus(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// CreateGame 创建游戏 POST /admin/shake/create
func (h *AdminHandler) CreateGame(c *gin.Context) {
	var body struct {
		ActivityID int64 `json:"activity_id" binding:"required"`
		Duration   int   `json:"duration" binding:"omitempty,min=5,max=60"`
		MaxPlayers int   `json:"max_players" binding:"omitempty,min=2,max=500"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	if body.Duration <= 0 {
		body.Duration = 10
	}
	if body.MaxPlayers <= 0 {
		body.MaxPlayers = 100
	}
	data, svcErr := h.svc.CreateGame(c.Request.Context(), body.ActivityID, body.Duration, body.MaxPlayers)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// StartCountdown 开始倒计时 POST /admin/shake/:id/countdown
func (h *AdminHandler) StartCountdown(c *gin.Context) {
	gameID := h.getPathID(c)
	if gameID <= 0 {
		return
	}
	if svcErr := h.svc.StartCountdown(c.Request.Context(), gameID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// StartGame 开始游戏 POST /admin/shake/:id/start
func (h *AdminHandler) StartGame(c *gin.Context) {
	gameID := h.getPathID(c)
	if gameID <= 0 {
		return
	}
	if svcErr := h.svc.StartGame(c.Request.Context(), gameID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// EndGame 结束游戏 POST /admin/shake/:id/end
func (h *AdminHandler) EndGame(c *gin.Context) {
	gameID := h.getPathID(c)
	if gameID <= 0 {
		return
	}
	if svcErr := h.svc.EndGame(c.Request.Context(), gameID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// GetGameRanking 游戏排行榜 GET /admin/shake/:id/ranking
func (h *AdminHandler) GetGameRanking(c *gin.Context) {
	gameID := h.getPathID(c)
	if gameID <= 0 {
		return
	}
	data, svcErr := h.svc.GetGameRanking(c.Request.Context(), gameID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// GetGameHistory 游戏历史 GET /admin/shake/history
func (h *AdminHandler) GetGameHistory(c *gin.Context) {
	activityID, err := h.getActivityID(c)
	if err != nil {
		response.ErrorParam(c, err.Error())
		return
	}
	page, pageSize := h.getPage(c)

	data, svcErr := h.svc.GetGameHistory(c.Request.Context(), activityID, page, pageSize)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	if m, ok := data.(map[string]interface{}); ok {
		response.SuccessPage(c, m["list"], m["total"].(int64), page, pageSize)
		return
	}
	response.Success(c, data)
}

// UpdateGameConfig 更新摇一摇配置 PUT /admin/shake/config
func (h *AdminHandler) UpdateGameConfig(c *gin.Context) {
	var body struct {
		ActivityID int64 `json:"activity_id" binding:"required"`
		Duration   int   `json:"duration"`
		MaxPlayers int   `json:"max_players"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	config := map[string]interface{}{
		"duration":     body.Duration,
		"max_players": body.MaxPlayers,
	}
	if svcErr := h.svc.UpdateGameConfig(c.Request.Context(), body.ActivityID, config); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// --- 来宾管理 ---

// GetGuestList 来宾列表 GET /admin/guests/list
func (h *AdminHandler) GetGuestList(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	page, pageSize := h.getPage(c)

	data, svcErr := h.svc.GetGuestList(c.Request.Context(), activityID, page, pageSize)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	if m, ok := data.(map[string]interface{}); ok {
		response.SuccessPage(c, m["list"], m["total"].(int64), page, pageSize)
		return
	}
	response.Success(c, data)
}

// GetGuestGroups 来宾分组 GET /admin/guests/groups
func (h *AdminHandler) GetGuestGroups(c *gin.Context) {
	activityID, err := h.requireAdmin(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.GetGuestGroups(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// AddGuest 添加来宾 POST /admin/guests/add
func (h *AdminHandler) AddGuest(c *gin.Context) {
	var body struct {
		ActivityID int64  `json:"activity_id" binding:"required"`
		Name       string `json:"name" binding:"required,min=1,max=32"`
		Phone      *string `json:"phone"`
		SeatName   string `json:"seat_name"`
		GroupName  string `json:"group_name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	params := &repository.GuestCreateParams{
		ActivityID: body.ActivityID,
		Name:       body.Name,
		Phone:      body.Phone,
		SeatName:   body.SeatName,
		GroupName:  body.GroupName,
	}
	data, svcErr := h.svc.AddGuest(c.Request.Context(), params)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// EditGuest 编辑来宾 PUT /admin/guests/:id
func (h *AdminHandler) EditGuest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	var body struct {
		Name      *string `json:"name"`
		Phone     *string `json:"phone"`
		SeatName  *string `json:"seat_name"`
		GroupName *string `json:"group_name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	params := &repository.GuestUpdateParams{
		Name:      body.Name,
		Phone:     body.Phone,
		SeatName:  body.SeatName,
		GroupName: body.GroupName,
	}
	if svcErr := h.svc.EditGuest(c.Request.Context(), id, params); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// DeleteGuest 删除来宾 DELETE /admin/guests/:id
func (h *AdminHandler) DeleteGuest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}
	if svcErr := h.svc.DeleteGuest(c.Request.Context(), id); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// ImportGuests 批量导入来宾 POST /admin/guests/import
func (h *AdminHandler) ImportGuests(c *gin.Context) {
	var body struct {
		ActivityID int64 `json:"activity_id" binding:"required"`
		Guests     []struct {
			Name      string  `json:"name" binding:"required"`
			Phone     *string `json:"phone"`
			SeatName  string  `json:"seat_name"`
			GroupName string  `json:"group_name"`
		} `json:"guests" binding:"required,min=1,max=200"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}
	guests := make([]repository.GuestCreateParams, len(body.Guests))
	for i, g := range body.Guests {
		guests[i] = repository.GuestCreateParams{
			ActivityID: body.ActivityID,
			Name:       g.Name,
			Phone:      g.Phone,
			SeatName:   g.SeatName,
			GroupName:  g.GroupName,
		}
	}
	data, svcErr := h.svc.ImportGuests(c.Request.Context(), body.ActivityID, guests)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// --- 主持人流程控制 ---

// GetHostStatus 流程状态 GET /admin/host/status
func (h *AdminHandler) GetHostStatus(c *gin.Context) {
	activityID, err := h.requireHost(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.GetHostStatus(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// SwitchPhase 切换阶段 POST /admin/host/switch-phase
func (h *AdminHandler) SwitchPhase(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var body struct {
		ActivityID int64  `json:"activity_id" binding:"required"`
		Phase      string `json:"phase" binding:"required,oneof=draft upcoming ongoing ended"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}

	// 验证主持人权限
	if err := h.svc.CheckHostAccess(c.Request.Context(), body.ActivityID, userID); err != nil {
		response.ErrorForbidden(c, "需要主持人或管理员权限")
		return
	}

	if svcErr := h.svc.SwitchPhase(c.Request.Context(), body.ActivityID, body.Phase); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// SetWishDisplay 祝福展示模式 POST /admin/host/wish-display
func (h *AdminHandler) SetWishDisplay(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var body struct {
		ActivityID int64  `json:"activity_id" binding:"required"`
		Mode       string `json:"mode" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}

	// 验证主持人权限
	if err := h.svc.CheckHostAccess(c.Request.Context(), body.ActivityID, userID); err != nil {
		response.ErrorForbidden(c, "需要主持人或管理员权限")
		return
	}

	if svcErr := h.svc.SetWishDisplay(c.Request.Context(), body.ActivityID, body.Mode); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// PushPhoto 推送照片 POST /admin/host/photo-push
func (h *AdminHandler) PushPhoto(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var body struct {
		ActivityID int64 `json:"activity_id" binding:"required"`
		PhotoID    int64 `json:"photo_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorParam(c, "参数格式不正确")
		return
	}

	// 验证主持人权限
	if err := h.svc.CheckHostAccess(c.Request.Context(), body.ActivityID, userID); err != nil {
		response.ErrorForbidden(c, "需要主持人或管理员权限")
		return
	}

	if svcErr := h.svc.PushPhoto(c.Request.Context(), body.ActivityID, body.PhotoID); svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, nil)
}

// LiveDashboard 实时看板 GET /admin/host/dashboard
func (h *AdminHandler) LiveDashboard(c *gin.Context) {
	activityID, err := h.requireHost(c)
	if err != nil {
		return
	}
	data, svcErr := h.svc.LiveDashboard(c.Request.Context(), activityID)
	if svcErr != nil {
		response.Error(c, 500, svcErr.Error())
		return
	}
	response.Success(c, data)
}

// --- 辅助方法 ---

// requireAdmin 验证用户是否是活动管理员
// 返回 activityID 和 error
func (h *AdminHandler) requireAdmin(c *gin.Context) (int64, error) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return 0, fmt.Errorf("未登录")
	}

	activityID, err := h.getActivityID(c)
	if err != nil {
		return 0, err
	}

	if err := h.svc.CheckAdminAccess(c.Request.Context(), activityID, userID); err != nil {
		response.ErrorForbidden(c, "需要管理员权限")
		return 0, fmt.Errorf("权限不足")
	}

	return activityID, nil
}

// requireHost 验证用户是否是活动主持人
func (h *AdminHandler) requireHost(c *gin.Context) (int64, error) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return 0, fmt.Errorf("未登录")
	}

	activityID, err := h.getActivityID(c)
	if err != nil {
		return 0, err
	}

	if err := h.svc.CheckHostAccess(c.Request.Context(), activityID, userID); err != nil {
		response.ErrorForbidden(c, "需要主持人或管理员权限")
		return 0, fmt.Errorf("权限不足")
	}

	return activityID, nil
}

func (h *AdminHandler) getActivityID(c *gin.Context) (int64, error) {
	s := c.Query("activity_id")
	if s == "" {
		return 0, fmt.Errorf("activity_id不能为空")
	}
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("activity_id格式不正确")
	}
	return id, nil
}

func (h *AdminHandler) getPathID(c *gin.Context) int64 {
	s := c.Param("id")
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return 0
	}
	return id
}

func (h *AdminHandler) getPage(c *gin.Context) (int, int) {
	var pp response.PageParams
	_ = c.ShouldBindQuery(&pp)
	pp.Normalize()
	return pp.Page, pp.PageSize
}
