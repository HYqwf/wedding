package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"wedding-server/internal/pkg/response"
	"wedding-server/internal/pkg/validator"
	"wedding-server/internal/service"
)

// WeddingHandler 婚礼处理器
type WeddingHandler struct {
	svc *service.WeddingService
}

// NewWeddingHandler 创建婚礼处理器
func NewWeddingHandler(svc *service.WeddingService) *WeddingHandler {
	return &WeddingHandler{svc: svc}
}

// GetInfo 获取婚礼详情 GET /wedding/info
func (h *WeddingHandler) GetInfo(c *gin.Context) {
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

	info, err := h.svc.GetInfo(c.Request.Context(), weddingID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, info)
}

// GetStats 获取婚礼统计 GET /wedding/stats
func (h *WeddingHandler) GetStats(c *gin.Context) {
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
