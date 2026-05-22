package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/service"
)

// WishWallHandler 祝福墙处理器
type WishWallHandler struct {
	svc *service.WishWallService
}

// NewWishWallHandler 创建祝福墙处理器
func NewWishWallHandler(svc *service.WishWallService) *WishWallHandler {
	return &WishWallHandler{svc: svc}
}

// GetRecentWishes 获取最近的祝福（用于大屏初始化） GET /v1/activity/:id/wishes/recent
func (h *WishWallHandler) GetRecentWishes(c *gin.Context) {
	idStr := c.Param("id")
	activityID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	// 可选登录
	_ = middleware.GetUserID(c)

	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	wishes, err := h.svc.GetRecentWishes(c.Request.Context(), activityID, limit)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, wishes)
}

// WishWallInfo 祝福墙连接信息
type WishWallInfo struct {
	WebSocketURL string `json:"websocket_url"`
	Channel      string `json:"channel"`
	SubscribeMsg string `json:"subscribe_msg"`
}

// GetConnectionInfo 获取 WebSocket 连接信息 GET /v1/activity/:id/wish-wall/info
func (h *WishWallHandler) GetConnectionInfo(c *gin.Context) {
	idStr := c.Param("id")
	activityID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	// 获取 WebSocket URL（从请求中推断）
	proto := "ws"
	if c.Request.TLS != nil {
		proto = "wss"
	}
	wsURL := proto + "://" + c.Request.Host + "/ws"

	response.Success(c, &WishWallInfo{
		WebSocketURL: wsURL,
		Channel:      "wish:" + idStr,
		SubscribeMsg: `{"action":"subscribe","channel":"wish:` + idStr + `"}`,
	})
}
