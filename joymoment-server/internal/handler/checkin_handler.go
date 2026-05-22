package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// CheckinHandler 签到处理器
type CheckinHandler struct {
	svc *service.CheckinService
}

// NewCheckinHandler 创建签到处理器
func NewCheckinHandler(svc *service.CheckinService) *CheckinHandler {
	return &CheckinHandler{svc: svc}
}

// CheckinCreateRequest 签到请求
type CheckinCreateRequest struct {
	GuestID int64 `json:"guest_id" binding:"required"`
}

// CheckinListRequest 签到列表请求
type CheckinListRequest struct {
	ActivityID int64 `form:"activity_id" binding:"required"`
	response.PageParams
}

// Create 签到 POST /checkin
func (h *CheckinHandler) Create(c *gin.Context) {
	var req CheckinCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	if err := h.svc.CheckIn(c.Request.Context(), req.GuestID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetStats 获取签到统计 GET /checkin/stats
func (h *CheckinHandler) GetStats(c *gin.Context) {
	activityIDStr := c.Query("activity_id")
	if activityIDStr == "" {
		response.ErrorParam(c, "activity_id不能为空")
		return
	}

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), activityID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, stats)
}

// GetList 获取签到列表 GET /checkin/list
func (h *CheckinHandler) GetList(c *gin.Context) {
	var req CheckinListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.GetList(c.Request.Context(), req.ActivityID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}
