package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"wedding-server/internal/middleware"
	"wedding-server/internal/pkg/response"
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
// 权限说明:
//   - 公开婚礼(is_public=1): 任何人可访问
//   - 非公开婚礼: 需验证成员身份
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

	// 获取当前用户ID（未登录为0）
	userID := middleware.GetUserID(c)

	// 验证访问权限
	_, err = h.svc.CheckAccess(c.Request.Context(), weddingID, userID)
	if err != nil {
		if err == service.ErrWeddingNotFound {
			response.ErrorNotFound(c, "婚礼不存在")
		} else {
			response.ErrorForbidden(c, "无权访问该婚礼")
		}
		return
	}

	info, err := h.svc.GetInfo(c.Request.Context(), weddingID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	// 未登录用户隐藏敏感信息
	if userID == 0 {
		info.InviteCode = ""
	}

	response.Success(c, info)
}

// GetStats 获取婚礼统计 GET /wedding/stats
// 权限说明:
//   - 公开婚礼: 任何人可访问（但某些统计可能受限）
//   - 非公开婚礼: 需验证成员身份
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

	// 获取当前用户ID（未登录为0）
	userID := middleware.GetUserID(c)

	// 验证访问权限 - 公开婚礼可查看统计
	level, err := h.svc.CheckAccess(c.Request.Context(), weddingID, userID)
	if err != nil {
		if err == service.ErrWeddingNotFound {
			response.ErrorNotFound(c, "婚礼不存在")
		} else {
			response.ErrorForbidden(c, "无权访问该婚礼")
		}
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), weddingID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	// 未登录用户只能看到公开统计信息
	if level == service.AccessPublic {
		// 可以限制返回的统计信息，但这里全部返回
	}

	response.Success(c, stats)
}
