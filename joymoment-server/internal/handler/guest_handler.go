package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// GuestHandler 来宾处理器
type GuestHandler struct {
	svc *service.GuestService
}

// NewGuestHandler 创建来宾处理器
func NewGuestHandler(svc *service.GuestService) *GuestHandler {
	return &GuestHandler{svc: svc}
}

// GuestSearchRequest 搜索来宾请求
type GuestSearchRequest struct {
	ActivityID int64  `form:"activity_id" binding:"required"`
	Keyword    string `form:"keyword"`
}

// GetInfo 获取来宾信息 GET /guest/info
func (h *GuestHandler) GetInfo(c *gin.Context) {
	guestIDStr := c.Query("guest_id")
	if guestIDStr == "" {
		response.ErrorParam(c, "guest_id不能为空")
		return
	}

	guestID, err := strconv.ParseInt(guestIDStr, 10, 64)
	if err != nil || guestID <= 0 {
		response.ErrorParam(c, "guest_id格式不正确")
		return
	}

	info, err := h.svc.GetInfo(c.Request.Context(), guestID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, info)
}

// Search 搜索来宾 GET /guest/search
func (h *GuestHandler) Search(c *gin.Context) {
	var req GuestSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	guests, err := h.svc.Search(c.Request.Context(), req.ActivityID, req.Keyword)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, guests)
}
