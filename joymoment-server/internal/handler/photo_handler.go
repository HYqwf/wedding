package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// PhotoHandler 照片处理器
type PhotoHandler struct {
	svc *service.PhotoService
}

// NewPhotoHandler 创建照片处理器
func NewPhotoHandler(svc *service.PhotoService) *PhotoHandler {
	return &PhotoHandler{svc: svc}
}

// PhotoListRequest 照片列表请求
type PhotoListRequest struct {
	ActivityID int64 `form:"activity_id" binding:"required"`
	response.PageParams
}

// Upload 上传图片 POST /upload/image
func (h *PhotoHandler) Upload(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	activityIDStr := c.PostForm("activity_id")
	if activityIDStr == "" {
		response.ErrorParam(c, "activity_id不能为空")
		return
	}

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	_, err = c.FormFile("file")
	if err != nil {
		response.ErrorParam(c, "请选择要上传的图片")
		return
	}

	photoID, url, err := h.svc.Upload(c.Request.Context(), userID, &service.UploadPhotoParams{
		ActivityID: activityID,
		URL:        "uploaded_placeholder",
	})
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, map[string]interface{}{"id": photoID, "url": url})
}

// List 照片列表 GET /photos
func (h *PhotoHandler) List(c *gin.Context) {
	var req PhotoListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.List(c.Request.Context(), req.ActivityID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}

// Like 点赞照片 POST /photos/:id/like
func (h *PhotoHandler) Like(c *gin.Context) {
	userID := middleware.GetUserID(c)

	photoIDStr := c.Param("id")
	photoID, err := strconv.ParseInt(photoIDStr, 10, 64)
	if err != nil || photoID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	result, err := h.svc.ToggleLike(c.Request.Context(), userID, photoID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, result)
}

// GetStats 获取照片统计 GET /photos/stats
func (h *PhotoHandler) GetStats(c *gin.Context) {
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
