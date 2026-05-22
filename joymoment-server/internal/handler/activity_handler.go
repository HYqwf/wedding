package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/service"
)

// ActivityHandler 活动处理器
type ActivityHandler struct {
	svc *service.ActivityService
}

// NewActivityHandler 创建活动处理器
func NewActivityHandler(svc *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{svc: svc}
}

// GetInfo 获取活动详情 GET /activity/info
// 权限说明:
//   - 公开活动(is_public=1): 任何人可访问
//   - 非公开活动: 需验证成员身份
func (h *ActivityHandler) GetInfo(c *gin.Context) {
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

	// 获取当前用户ID（未登录为0）
	userID := middleware.GetUserID(c)

	// 验证访问权限
	_, err = h.svc.CheckAccess(c.Request.Context(), activityID, userID)
	if err != nil {
		if err == service.ErrActivityNotFound {
			response.ErrorNotFound(c, "活动不存在")
		} else {
			response.ErrorForbidden(c, "无权访问该活动")
		}
		return
	}

	info, err := h.svc.GetInfo(c.Request.Context(), activityID)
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

// GetStats 获取活动统计 GET /activity/stats
// 权限说明:
//   - 公开活动: 任何人可访问（但某些统计可能受限）
//   - 非公开活动: 需验证成员身份
func (h *ActivityHandler) GetStats(c *gin.Context) {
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

	// 获取当前用户ID（未登录为0）
	userID := middleware.GetUserID(c)

	// 验证访问权限 - 公开活动可查看统计
	level, err := h.svc.CheckAccess(c.Request.Context(), activityID, userID)
	if err != nil {
		if err == service.ErrActivityNotFound {
			response.ErrorNotFound(c, "活动不存在")
		} else {
			response.ErrorForbidden(c, "无权访问该活动")
		}
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), activityID)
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
