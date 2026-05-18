package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"wedding-server/internal/pkg/response"
	"wedding-server/internal/pkg/validator"
	"wedding-server/internal/service"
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
	WeddingID int64 `form:"wedding_id" binding:"required"`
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
	weddingIDStr := c.Query("wedding_id")
	if weddingIDStr == "" {
		response.ErrorParam(c, "wedding_id不能为空")
		return
	}

	weddingID, err := strconv.ParseInt(weddingIDStr, 10, 64)
	if err != nil || weddingID <= 0 {
		response.ErrorParam(c, "wedding_id格式不正确")
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), weddingID)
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

	list, total, err := h.svc.GetList(c.Request.Context(), req.WeddingID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}
