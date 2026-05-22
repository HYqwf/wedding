package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// ShakeHandler 摇一摇处理器
type ShakeHandler struct {
	svc *service.ShakeService
}

// NewShakeHandler 创建摇一摇处理器
func NewShakeHandler(svc *service.ShakeService) *ShakeHandler {
	return &ShakeHandler{svc: svc}
}

// ShakeJoinRequest 加入游戏请求
type ShakeJoinRequest struct {
	ActivityID int64 `json:"activity_id" binding:"required"`
}

// SubmitScoreRequest 提交成绩请求
type SubmitScoreRequest struct {
	ShakeCount int `json:"shake_count" binding:"required,min=0"`
	Duration   int `json:"duration" binding:"required,min=0"`
}

// Join 加入摇一摇 POST /shake/join
func (h *ShakeHandler) Join(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req ShakeJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	result, err := h.svc.Join(c.Request.Context(), req.ActivityID, userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, result)
}

// SubmitScore 提交成绩 POST /shake/:id/score
func (h *ShakeHandler) SubmitScore(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	gameIDStr := c.Param("id")
	gameID, err := strconv.ParseInt(gameIDStr, 10, 64)
	if err != nil || gameID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	var req SubmitScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	result, err := h.svc.SubmitScore(c.Request.Context(), userID, gameID, req.ShakeCount, req.Duration)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, result)
}

// GetRanking 获取排行榜 GET /shake/:id/ranking
func (h *ShakeHandler) GetRanking(c *gin.Context) {
	gameIDStr := c.Param("id")
	gameID, err := strconv.ParseInt(gameIDStr, 10, 64)
	if err != nil || gameID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	ranking, err := h.svc.GetRanking(c.Request.Context(), gameID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, ranking)
}

// GetStatus 获取摇一摇状态 GET /shake/status
func (h *ShakeHandler) GetStatus(c *gin.Context) {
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

	status, err := h.svc.GetStatus(c.Request.Context(), activityID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, status)
}

// GetMyBest 获取我的最佳成绩 GET /shake/my-best
func (h *ShakeHandler) GetMyBest(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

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

	best, err := h.svc.GetMyBest(c.Request.Context(), userID, activityID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, best)
}
