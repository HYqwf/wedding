package handler

import (
	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// UserHandler 用户处理器
type UserHandler struct {
	svc *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// UpdateNicknameRequest 更新昵称请求
type UpdateNicknameRequest struct {
	NickName string `json:"nick_name" binding:"required,min=1,max=32"`
}

// SyncAvatarRequest 同步头像请求
type SyncAvatarRequest struct {
	AvatarURL string `json:"avatar_url" binding:"required,url,max=512"`
}

// BindPhoneRequest 绑定手机号请求
type BindPhoneRequest struct {
	Phone string `json:"phone" binding:"required,mobile"`
}

// CollectionListRequest 收藏列表请求
type CollectionListRequest struct {
	TargetType string `form:"target_type" binding:"required,oneof=photo wish message"`
	response.PageParams
}

// RemoveCollectionRequest 取消收藏请求
type RemoveCollectionRequest struct {
	TargetID   int64  `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=photo wish message"`
}

// GetProfile 获取用户资料 GET /user/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	profile, err := h.svc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, profile)
}

// UpdateNickname 更新昵称 PUT /user/update-nickname
func (h *UserHandler) UpdateNickname(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req UpdateNicknameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	err := h.svc.UpdateNickname(c.Request.Context(), userID, req.NickName)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// SyncAvatar 同步头像 POST /user/sync-avatar
func (h *UserHandler) SyncAvatar(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req SyncAvatarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	err := h.svc.SyncAvatar(c.Request.Context(), userID, req.AvatarURL)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// BindPhone 绑定手机号 POST /user/bind-phone
func (h *UserHandler) BindPhone(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req BindPhoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	err := h.svc.BindPhone(c.Request.Context(), userID, req.Phone)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetMyStats 获取我的统计 GET /user/my-stats
func (h *UserHandler) GetMyStats(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	stats, err := h.svc.GetMyStats(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, stats)
}

// GetMyActivities 获取我的活动列表 GET /user/my-activities
func (h *UserHandler) GetMyActivities(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	activities, err := h.svc.GetMyActivities(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, activities)
}

// GetCollections 获取收藏列表 GET /user/collections
func (h *UserHandler) GetCollections(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req CollectionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.GetCollections(c.Request.Context(), userID, req.TargetType, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}

// RemoveCollection 取消收藏 POST /user/remove-collection
func (h *UserHandler) RemoveCollection(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req RemoveCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	err := h.svc.RemoveCollection(c.Request.Context(), userID, req.TargetID, req.TargetType)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetBrowseHistory 获取浏览记录 GET /user/browse-history
func (h *UserHandler) GetBrowseHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var pageReq response.PageParams
	if err := c.ShouldBindQuery(&pageReq); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	pageReq.Normalize()

	list, total, err := h.svc.GetBrowseHistory(c.Request.Context(), userID, pageReq.Page, pageReq.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, pageReq.Page, pageReq.PageSize)
}

// ClearBrowseHistory 清空浏览记录 POST /user/clear-browse-history
func (h *UserHandler) ClearBrowseHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	err := h.svc.ClearBrowseHistory(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}
